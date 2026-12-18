#!/usr/bin/env python3
"""Bounded real-keyboard selection matrix; native Unix only, stdlib only."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
import tempfile
import time

from harness import Fixture, Session, Screen, SELECT, CONFIRM, LIFECYCLE, EMPTY_SELECTION, check, clean, hashes

TARGETS = ('codex', 'cursor')
SETS = {'codex': ('codex',), 'cursor': ('cursor',), 'both': TARGETS}
CASES = tuple(f'{s}-{answer}' for s in SETS for answer in ('no', 'yes')) + (
    'neither', 'selection-escape', 'selection-ctrl-c',
    'confirmation-escape', 'confirmation-ctrl-c', 'queued-enters', 'queued-yes', 'queued-space',
    'native-ownership', 'selection-eof', 'confirmation-eof', 'confirmation-partial-eof')


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def source_digest(repo):
    """Hash tracked working-tree bytes, including local changes and deletions."""
    paths = subprocess.check_output(['git', 'ls-files', '-z'], cwd=repo).split(b'\0')
    state = hashlib.sha256()
    for raw in sorted(set(paths) - {b''}):
        path = repo / os.fsdecode(raw)
        state.update(raw + b'\0')
        state.update((digest(path) if path.is_file() else 'missing').encode() + b'\0')
    return state.hexdigest()


def choices(text):
    return re.findall(r'\[([• ])\][^\n]*?\(([^()]+)\)', text)


def plan_ids(text):
    ids = []
    for line in text.splitlines():
        match = re.match(r'^[ \t]*│?[ \t]*Target:[ \t]+([a-z0-9-]+)\b', line)
        if match:
            ids.append(match.group(1))
    return ids


class Keyboard(Session):
    def frame(self, label):
        super().frame(label)
        state = self.fixture.mutations()
        self.events[-1]['protected_state_sha256'] = hashlib.sha256(
            json.dumps(state, sort_keys=True).encode()).hexdigest()
        self.events[-1]['unchanged'] = state == self.fixture.before

    def pump(self, timeout=0.1):
        received = super().pump(timeout)
        # This lane exercises reverse-index away from the top margin. Normalize
        # only the evidence renderer; PTY input/output bytes stay untouched.
        screen = Screen(self.screen.rows, self.screen.cols)
        screen.feed(bytes(self.raw).replace(b'\x1bM', b'\x1b[1A'))
        self.screen = screen
        return received

    def send(self, keys):
        self.events.append({'event': 'raw-key', 'hex': keys.hex(),
                            'offset': len(self.raw),
                            'elapsed': round(time.monotonic() - self.start, 3)})
        super().send(keys)

    def key(self, keys, label):
        offset = len(self.raw)
        self.send(keys)
        deadline = time.monotonic() + self.timeout
        while len(self.raw) == offset and time.monotonic() < deadline:
            self.pump()
        check(len(self.raw) > offset, f'no keyboard repaint: {label}')
        self.pump(0.1)
        self.frame(label)


def selected_frame(session, available, expected):
    rows = choices(session.screen.snapshot())
    check([row[1] for row in rows] == list(available),
          f'choice order/identities: {rows}')
    check([row[1] for row in rows if row[0] == '•'] == list(expected),
          f'displayed selection differs from identities {expected}: {rows}')


def set_selection(session, available, selected):
    for index, target in enumerate(available):
        if target not in selected:
            session.key(b' ', f'{target}-off')
        if index + 1 < len(available):
            session.key(b'\x1b[B', f'focus-{available[index + 1]}')


def installed(fixture, selected):
    # Keep shared installation checks here: Fixture.installed assumes no active
    # clients, while this lane verifies synthetic Codex native activation.
    state = fixture.data / 'state-v2.json'
    check(state.is_file(), 'no persisted installation state after Yes')
    body = json.loads(state.read_text())
    found = set()
    def walk(value):
        if isinstance(value, dict):
            if 'client_id' in value: found.add(value['client_id'])
            for child in value.values(): walk(child)
        elif isinstance(value, list):
            for child in value: walk(child)
    walk(body)
    check(found == set(selected), f'persisted clients {found}, expected {set(selected)}')
    installations = body.get('installations', [])
    check(len(installations) == 1, 'expected exactly one fresh installation')
    bindings = installations[0]['clients']
    check(sorted(b['client_id'] for b in bindings.values()) == sorted(selected),
          'binding identities differ from selection')
    locators = []
    for binding_id, binding in bindings.items():
        client = binding['client_id']
        check(binding['materialization'] == 'materialized', 'binding not materialized')
        check(any(r.get('phase') == 'committed' for r in binding['receipts']), 'missing commit')
        check(binding.get('authentication') not in ('authenticated', 'not_required'), 'false auth')
        check(binding.get('activation') == 'active' if client == 'codex' else binding.get('activation') != 'active', 'wrong activation')
        check(binding['client_binding_id'] == binding_id, 'binding key mismatch')
        for receipt in binding['receipts']:
            check(receipt['client_binding_id'] == binding_id, 'receipt identity mismatch')
            check(receipt['active_path'] == binding['target_locator'], 'receipt path mismatch')
        target = Path(binding['target_locator']).resolve()
        check(target.is_relative_to(fixture.root.resolve()), 'target escaped fixture')
        manifest = target / 'plugin.json'
        check(manifest.is_file(), 'native package manifest missing')
        check(json.loads(manifest.read_text())['name'] == 'pty-synthetic',
              'wrong package materialized')
        check(manifest.read_bytes() == (fixture.package / 'plugin.json').read_bytes(),
              'package manifest bytes differ from source')
        expected_root = fixture.data / 'managed/clients/codex' if client == 'codex' else fixture.home / '.cursor'
        check(target.is_relative_to(expected_root.resolve()),
              f'identity/path mismatch: {client}: {target}')
        if client == 'codex':
            native = target / '.codex-plugin/plugin.json'
            check(native.is_file(), 'Codex native identity missing after Yes')
            check(json.loads(native.read_text())['name'] == 'pty-synthetic', 'wrong Codex identity')
            # The standard adapter renders native metadata from plugin.json.
            expected_native = (b'{\n  "description": "Synthetic terminal fixture",\n'
                               b'  "name": "pty-synthetic",\n  "version": "1.0.0"\n}\n')
            check(native.read_bytes() == expected_native,
                  'Codex native manifest bytes differ from expected projection')
            registry = json.loads((fixture.data / 'synthetic-codex-registry.json').read_text())
            check(len(registry['installed']) == 1 and registry['installed'][0]['enabled'], 'native registry mismatch')
        locators.append(str(target))
    for client in set(TARGETS) - set(selected):
        check(hashes(fixture.home / ('.' + client)) == {}, f'unselected {client} mutated')
    check(fixture.mutations() != fixture.before, 'Yes produced no mutation')
    return {'bindings': bindings, 'package_paths': locators}


def prepare_codex_registry(fixture, refuse_list=False):
    """Synthetic controlled native registry protocol, not a real Codex executable."""
    stub = fixture.bin / 'codex'
    # Bind fixture paths into the generated executable: production native calls
    # intentionally strip arbitrary environment variables (including STUB_LOG).
    stub.write_text('#!' + sys.executable + '\n'
                    + 'FIXTURE_DATA = ' + repr(str(fixture.data)) + '\n'
                    + 'FIXTURE_LOG = ' + repr(str(fixture.root / 'stub.log')) + '\n'
                    + 'FIXTURE_REFUSE_LIST = ' + repr(refuse_list) + '\n'
                    + r'''import json, sys
from pathlib import Path
args = sys.argv[1:]
root = Path(FIXTURE_DATA)
registry = root / 'synthetic-codex-registry.json'
with open(FIXTURE_LOG, 'a') as log:
    log.write(sys.argv[0] + ' ' + ' '.join(args) + '\n')
state = json.loads(registry.read_text()) if registry.exists() else {}
if args == ['--version']:
    print('synthetic 99.0.0')
elif len(args) == 5 and args[:3] == ['plugin', 'list', '--marketplace'] and args[4] == '--json':
    if FIXTURE_REFUSE_LIST:
        print('synthetic Codex registry refusal', file=sys.stderr)
        sys.exit(97)
    print(json.dumps({'installed': [item for item in state.get('installed', [])
                                    if item.get('marketplaceName') == args[3]]}))
elif len(args) == 5 and args[:3] == ['plugin', 'marketplace', 'add'] and args[4] == '--json':
    path = Path(args[3]).resolve()
    if not path.is_relative_to((root / 'managed/clients/codex').resolve()): sys.exit(97)
    manifest = path / '.agents/plugins/marketplace.json'
    body = json.loads(manifest.read_text())
    state['marketplace'] = body['name']
    registry.write_text(json.dumps(state))
    print('{}')
elif len(args) == 4 and args[:2] == ['plugin', 'add'] and args[3] == '--json':
    market = state.get('marketplace')
    if not market or args[2] != 'pty-synthetic@' + market: sys.exit(97)
    state['installed'] = [dict(pluginId=args[2], name='pty-synthetic', marketplaceName=market,
                               installed=True, enabled=True)]
    registry.write_text(json.dumps(state))
    print('{}')
elif len(args) == 4 and args[:2] == ['plugin', 'remove'] and args[3] == '--json':
    if not any(item.get('pluginId') == args[2] for item in state.get('installed', [])):
        sys.exit(97)
    state['installed'] = []
    registry.write_text(json.dumps(state))
    print('{}')
elif len(args) == 5 and args[:3] == ['plugin', 'marketplace', 'remove'] and args[4] == '--json':
    if state.get('marketplace') != args[3]: sys.exit(97)
    state.pop('marketplace', None)
    registry.write_text(json.dumps(state))
    print('{}')
else:
    sys.exit(97)
''')


def run_case(name, binary, evidence, timeout):
    evidence.mkdir()
    with tempfile.TemporaryDirectory(prefix='selection-matrix-') as tmp:
        fixture = Fixture(tmp)
        native = fixture.package / '.codex-plugin/plugin.json'
        native.parent.mkdir()
        native.write_text(json.dumps({'name': 'pty-synthetic', 'version': '1.0.0'}))
        prepare_codex_registry(fixture, refuse_list=name == 'native-ownership')
        eof = name.endswith('eof')
        argv = [str(binary), 'add', str(fixture.package)] + (['--plain'] if eof else [])
        session = Keyboard(argv, fixture, evidence, timeout)
        outcome = {'case': name, 'status': 'failed'}
        try:
            session.wait(SELECT, 'selection')
            if eof:
                fixture.unchanged()
                if name != 'selection-eof':
                    session.send(b'\n')
                    session.wait(CONFIRM, 'confirmation')
                    fixture.unchanged()
                session.send(b'y\x04\x04' if name == 'confirmation-partial-eof' else b'\x04')
                session.finish(1)
                fixture.unchanged()
                outcome['status'] = 'passed'
                return outcome
            session.wait(r'enter submit', 'selection-ready')
            available = tuple(row[1] for row in choices(session.screen.snapshot()))
            check(all(target in available for target in TARGETS),
                  f'required synthetic choices missing: {available}')
            selected_frame(session, available, available)
            fixture.unchanged()
            if name.startswith('selection-'):
                session.send(b'\x1b' if name.endswith('escape') else b'\x03')
                session.finish(1)
                fixture.unchanged()
            else:
                selected = SETS.get(name.split('-')[0], TARGETS)
                if name == 'neither': selected = ()
                if name == 'native-ownership': selected = ('codex',)
                set_selection(session, available, selected)
                selected_frame(session, available, selected)
                outcome['selected_ids'] = list(selected)
                fixture.unchanged()
                offset = len(session.raw)
                session.send(b'\r\r' if name == 'queued-enters' else
                             b'\ry\r' if name == 'queued-yes' else
                             b'\r \r' if name == 'queued-space' else b'\r')
                if name == 'neither':
                    session.wait(EMPTY_SELECTION,
                                 'empty-validation')
                    selected_frame(session, available, ())
                    fixture.unchanged()
                    session.send(b'\x1b'); session.finish(1)
                    check(not re.search(CONFIRM, clean(session.raw[offset:])), 'empty reached confirmation')
                    fixture.unchanged()
                else:
                    session.wait(CONFIRM, 'confirmation', after=offset)
                    if name not in ('queued-enters', 'queued-yes', 'queued-space'):
                        session.wait(r'(?s)Yes.*?No.*?enter submit', 'confirmation-ready', after=offset)
                    fixture.unchanged()
                    plan = plan_ids(clean(session.raw[offset:]))
                    check(plan == list(selected), f'plan targets {plan}, expected {list(selected)}')
                    check('Install plan' in clean(session.raw[offset:]) and
                          'pty-synthetic 1.0.0' in clean(session.raw[offset:]),
                          'plan identity missing')
                    session.frame('plan-verified')
                    if name.startswith('confirmation-'):
                        session.send(b'\x1b' if name.endswith('escape') else b'\x03')
                        session.finish(1); fixture.unchanged()
                    elif name == 'native-ownership':
                        offset = len(session.raw)
                        session.send(b'\r')
                        session.finish(1)
                        check(not re.search(r'Retry [^\r\n]*\?', clean(session.raw[offset:])),
                              'native ownership preflight offered an immediate retry')
                        check('observe native identity for codex' in clean(session.raw),
                              'native ownership failure diagnostic missing')
                        log = fixture.root / 'stub.log'
                        query = str(fixture.bin / 'codex') + ' plugin list --marketplace '
                        check(log.exists() and any(line.startswith(query) and line.endswith(' --json')
                                                   for line in log.read_text().splitlines()),
                              'synthetic Codex registry refusal was not executed; native process prerequisites may be unavailable')
                        diagnostic = clean(session.raw[offset:])
                        check('Codex plugin registry command failed with exit code 97' in diagnostic and
                              'synthetic Codex registry refusal' in diagnostic,
                              'synthetic Codex registry refusal did not return its qualified result')
                        fixture.unchanged()
                    elif name.endswith('-yes') and name != 'queued-yes':
                        session.send(b'\r')
                        for index, client in enumerate(selected if len(selected) == 1 else ()):
                            marker = r'Have you completed required authentication[^\r\n]*\[y/N\]' if client == 'codex' else LIFECYCLE
                            offset = session.wait(marker, f'lifecycle-{index}', after=offset)
                            import termios
                            check(termios.tcgetattr(session.slave) == session.before, 'raw mode at activation')
                            session.send(b'n\n')
                        session.finish(0)
                        check(clean(session.raw).count('Have you completed required authentication') == int(selected == ('codex',)),
                              'unexpected authentication prompt')
                        outcome['installation'] = installed(fixture, selected)
                    else:
                        if name not in ('queued-enters', 'queued-yes', 'queued-space'): session.send(b' \r')
                        session.finish(0); fixture.unchanged()
            outcome['status'] = 'passed'
        except Exception as exc:
            outcome['error'] = str(exc)
            # Preserve actual status and restoration even when a semantic assertion fails.
            if session.process.poll() is not None and session.restoration is None:
                try: session.restore_probe()
                except Exception as restore: outcome['restoration_error'] = str(restore)
        finally:
            outcome['unchanged'] = fixture.mutations() == fixture.before
            (evidence / 'mutations.json').write_text(json.dumps({
                'before': fixture.before, 'after': fixture.mutations()}, indent=2))
            session.close()
            try:
                if (fixture.root / 'stub.log').exists():
                    log = (fixture.root / 'stub.log').read_text().splitlines()
                    check(log and all(line.endswith(' --version') or (' plugin list --marketplace ' in line and line.endswith(' --json'))
                                      or (name in ('codex-yes', 'both-yes') and ('/codex plugin marketplace add ' in line or '/codex plugin add pty-synthetic@' in line) and line.endswith(' --json'))
                                      for line in log), 'unexpected native subprocess')
                else:
                    fixture.validate_stubs()
            except Exception as exc:
                outcome['stub_error'] = str(exc)
                outcome['status'] = 'failed'
            log = fixture.root / 'stub.log'
            if log.exists(): (evidence / 'stub.log').write_bytes(log.read_bytes())
        return outcome


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path)
    parser.add_argument('--build-go', type=Path, help='build exact current source with this Go executable')
    parser.add_argument('--binary-sha256')
    parser.add_argument('--artifacts', required=True, type=Path)
    parser.add_argument('--timeout', type=float, default=8)
    parser.add_argument('--case', action='append', choices=CASES)
    args = parser.parse_args()
    if os.name != 'posix': parser.error('Windows selection matrix NOT COVERED; Unix PTY required')
    if not 0 < args.timeout <= 30: parser.error('timeout must be in (0, 30]')
    repo = Path(__file__).resolve().parents[2]
    source_before = source_digest(repo)
    if args.build_go:
        check(args.binary is None and args.binary_sha256 is None, '--build-go excludes supplied binary')
        args.artifacts.mkdir(parents=True, exist_ok=False)
        args.binary = args.artifacts.resolve() / 'source-agentplugins'
        with (args.artifacts / 'build.log').open('wb') as log:
            subprocess.run([str(args.build_go.resolve()), 'build', '-o', str(args.binary), './cmd/agentplugins'],
                           cwd=repo / 'cli', stdout=log, stderr=subprocess.STDOUT, check=True, timeout=180)
        check(source_digest(repo) == source_before, 'tracked source changed during build')
        args.binary_sha256 = digest(args.binary)
    else:
        check(args.binary is not None and args.binary_sha256, 'supply --build-go or binary and hash')
        args.artifacts.mkdir(parents=True, exist_ok=False)
    check(digest(args.binary) == args.binary_sha256, 'binary hash mismatch; build needed if no verified binary')
    binary = args.artifacts.resolve() / 'frozen-agentplugins'
    shutil.copyfile(args.binary, binary); binary.chmod(0o700)
    check(digest(binary) == args.binary_sha256, 'frozen copy hash mismatch')
    repo = Path(__file__).resolve().parents[2]
    provenance = {'tracked_worktree_sha256': source_before, 'source_commit': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip(),
                  'source_files_sha256': {p.name: digest(p) for p in (
                      Path(__file__), Path(__file__).with_name('harness.py'),
                      Path(__file__).with_name('pty_owner.py'))},
                  'binary_sha256': digest(binary), 'platform': platform.platform(),
                  'binary_source_equivalence': 'built from current source in this run' if args.build_go else 'not established; supplied binary',
                  'client_registry': 'synthetic Codex registry and install protocol; version-only Cursor; no real client qualification',
                  'scanner': 'synthetic protocol stub; UI evidence only',
                  'windows': 'not covered', 'macos': 'not run' if platform.system() != 'Darwin' else 'native'}
    results = []
    for name in args.case or CASES:
        result = run_case(name, binary, args.artifacts / name, args.timeout)
        result.update(provenance)
        (args.artifacts / name / 'outcome.json').write_text(json.dumps(result, indent=2))
        results.append(result)
        print(json.dumps({k: result[k] for k in ('case', 'status', 'error') if k in result}), flush=True)
        (args.artifacts / 'results.json').write_text(json.dumps(results, indent=2))
    check(source_digest(repo) == source_before, 'tracked source changed during matrix')
    return int(any(r['status'] != 'passed' for r in results))


if __name__ == '__main__':
    raise SystemExit(main())
