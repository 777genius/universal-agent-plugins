"""Claude cache retirement custody and bounded diagnostic contracts."""
from contextlib import closing
import json
import os
import runpy
import struct
import sys
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import ROOT, load_audit
else:
    from live_install_audit_env_support import ROOT, load_audit


@unittest.skipUnless(sys.platform in ("linux", "darwin"), "POSIX cache retirement custody contract")
class ClaudeCacheRetirementAuditContracts(unittest.TestCase):
    def fixture(self, root, audit):
        import shutil
        home, project = root / 'home', root / 'project'
        profile = home / '.claude'
        profile.mkdir(parents=True, exist_ok=True)
        foreign = profile / 'foreign-neighbor.txt'
        if not foreign.exists():
            foreign.write_text('unmanaged native neighbor must survive\n')
        before = audit.scoped_snapshot((profile,))
        name, physical, market = 'skill-owned', 'skill-owned-physical', 'agentplugins-' + 'a' * 12
        active = project / '.claude/skills' / physical
        bundle = active / '.agentplugins-plugin'
        payload = bundle / '.agentplugins-runtime/skills/owned-test/SKILL.md'
        payload.parent.mkdir(parents=True)
        payload.write_text('---\nname: owned-test\n---\n')
        cache = profile / 'plugins/cache' / market / name / '0.0.0'
        cache.parent.mkdir(parents=True)
        shutil.copytree(bundle, cache)
        revision = {'resolved_revision': 'a' * 40, 'tree_digest': 'sha256:' + 'b' * 64,
                    'manifest_digest': 'sha256:' + 'c' * 64}
        client = {'client_id': 'claude', 'scope': 'project', 'materialization': 'materialized',
                  'activation': 'active', 'authentication': 'not_required', 'policy': 'allowed',
                  'verification': 'installation_verified', 'package_revision': revision}
        public = {'installation_id': 'owned-install', 'name': name, 'source': 'example/skills/skills/owned-test',
                  'clients': [client]}
        receipt = {'kind': 'claude_project_plugin_cache', 'object_id': 'claude-project-cache:' + name + '@' + market,
                   'logical_name': name, 'path': str(bundle), 'source_relative': cache.relative_to(profile).as_posix(),
                   'managed_digest': 'sha256:' + 'd' * 64, 'protection_class': 'managed'}
        binding = dict(client, client_binding_id='owned-binding', target_locator=str(active),
                       physical_artifact_id=physical, native_objects=[receipt])
        record = {'installation_id': public['installation_id'], 'declared_name': name,
                  'source': {'repository': 'example/skills', 'package_subpath': 'skills/owned-test',
                             'resolved_revision': revision['resolved_revision'], 'tree_digest': revision['tree_digest']},
                  'package': {'declared_name': name, 'manifest_digest': revision['manifest_digest']},
                  'clients': {'owned-binding': binding}}
        state = project / '.uap/state-v2.json'
        state.parent.mkdir(parents=True)
        state.write_text(json.dumps({'schema_version': 5, 'installations': [record]}))
        key = name + '@' + market
        installed = profile / 'plugins/installed_plugins.json'
        installed.write_text(json.dumps({'version': 2, 'plugins': {key: [{'scope': 'project',
            'projectPath': str(project), 'installPath': str(cache)}]}, 'retained': 'same'}))
        markets = profile / 'plugins/known_marketplaces.json'
        markets.write_text(json.dumps({market: {'source': {'source': 'directory', 'path': str(active)},
                                               'installLocation': str(active)}, 'foreign': {'retained': True}}))
        cleanup = {'schema_version': 1, 'result': 'success', 'outcome': 'completed', 'scope': 'project',
                   'actions': [{'installation_id': public['installation_id'], 'binding_id': 'owned-binding',
                                'client_id': 'claude', 'action': 'remove'}]}
        added = {'readiness': 'ready', 'next_actions': [],
                 'items': [{'targetId': 'claude', 'alias': 'owned-test', 'destinationPath': str(active)}]}
        return dict(cleanup=cleanup, home=home, project=project, profile=profile, before=before, public=public, added=added,
                    active=active, cache=cache, state=state, installed=installed, markets=markets, market=market, key=key)

    def capture(self, audit, f):
        def document(path):
            text, error = audit.copilot_settings_read(path, f['home'].parent)
            self.assertIsNone(error)
            return json.loads(text, object_pairs_hook=audit._unique_json_object)
        return audit.CLAUDE_RETIREMENT_AUDIT['CacheRetirement'](
            f['home'].parent, f['home'], f['project'], f['public'], f['added'],
            {'repo': 'example/skills', 'folder': 'owned-test'}, document,
            audit.scoped_snapshot, f['before'],
            lambda observed: audit.native_identity_residuals(
                [f['profile']], 'owned-test', observed, 'claude'))

    def retire(self, f, marker=True):
        import shutil
        quarantine = f['cache'].parent / ('.agentplugins-cache-retire-' + '1' * 32)
        # CPython 3.12.4+ on Windows gives mode=0700 a protected OWNER RIGHTS
        # DACL rather than inheriting the explicitly private fixture parent.
        # Windows Go mkdir inherits that parent; retain POSIX 0700 elsewhere.
        if sys.platform == 'win32':
            quarantine.mkdir()
        else:
            quarantine.mkdir(mode=0o700)
        moved = quarantine / 'retired'
        f['cache'].rename(moved)
        if marker:
            (moved / '.orphaned_at').write_text('1794880808341')
        doc = json.loads(f['installed'].read_text()); del doc['plugins'][f['key']]
        f['installed'].write_text(json.dumps(doc))
        doc = json.loads(f['markets'].read_text()); del doc[f['market']]
        f['markets'].write_text(json.dumps(doc))
        shutil.rmtree(f['active'])
        return moved

    def residuals(self, audit, f):
        return audit.native_identity_residuals([f['profile']], 'owned-test',
                                               audit.snapshot((f['profile'],)), 'claude')

    def test_exact_receipt_inode_bytes_and_optional_marker_are_checkpoint_only(self):
        audit = load_audit()
        for marker in (False, True):
            with self.subTest(marker=marker), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                subject = self.capture(audit, f)
                original_inode = f['cache'].stat().st_ino
                self.retire(f, marker)
                residuals = self.residuals(audit, f)
                self.assertTrue(residuals)
                proof = subject.finish(residuals, f['cleanup'])
                self.assertEqual(proof['status'], 'verified-cache-retirement-at-checkpoint')
                self.assertEqual(proof['cache_inode'], original_inode)
                self.assertEqual(proof['orphaned_marker_present'], marker)
                self.assertFalse(proof['writer_closure_claimed'])
                self.assertEqual(subject.fds, [])
                self.assertEqual(residuals, self.residuals(audit, f))

    @unittest.skipUnless(sys.platform == 'darwin', 'actual Darwin held-FD provenance')
    def test_darwin_real_provenance_keeps_generic_guard_strict(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            f = self.fixture(Path(temporary).resolve(), audit)
            with closing(self.capture(audit, f)) as subject:
                fingerprint = subject.darwin_metadata.native.retirement_fingerprint(subject.cache_fd)
                if fingerprint is None:
                    self.skipTest('this filesystem has no native provenance counterfactual')
                self.assertIs(type(fingerprint), bytes)
                with self.assertRaises(ValueError):
                    audit.CLAUDE_RETIREMENT_AUDIT['metadata'](subject.cache_fd)
                self.retire(f)
                residuals = self.residuals(audit, f)
                proof = subject.finish(residuals, f['cleanup'])
                self.assertEqual(proof['status'], 'verified-cache-retirement-at-checkpoint')
                self.assertGreater(proof['darwin_metadata']['provenance_objects'], 0)
                self.assertFalse(proof['writer_closure_claimed'])
                self.assertEqual(residuals, self.residuals(audit, f))

    @unittest.skipUnless(sys.platform == 'darwin', 'Darwin tracker reader contract')
    def test_darwin_provenance_add_remove_change_reader_contract(self):
        audit = load_audit()
        native = audit.CLAUDE_RETIREMENT_AUDIT['metadata'].__globals__['_DARWIN']
        # macOS can silently ignore provenance writes. These are reader controls.
        for before, after in ((None, b'added'), (b'removed', None),
                              (b'baseline', b'modified'), (b'stable', b'stable')):
            with self.subTest(before=before, after=after), TemporaryDirectory() as temporary:
                path = Path(temporary) / 'file'; path.write_bytes(b'owned TEST bytes')
                fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
                tracker = native['RetirementMetadata']()
                try:
                    with patch.object(tracker.native, 'retirement_fingerprint', side_effect=[before, after]):
                        tracker.check(fd)
                        if before == after:
                            tracker.check(fd)
                        else:
                            with self.assertRaises(ValueError):
                                tracker.check(fd)
                finally:
                    tracker.close(); os.close(fd)

    @unittest.skipUnless(sys.platform == 'darwin', 'Darwin bounded xattr reader contract')
    def test_darwin_provenance_reader_bounds_and_midread_changes(self):
        import ctypes
        audit = load_audit()
        native = audit.CLAUDE_RETIREMENT_AUDIT['metadata'].__globals__['_DARWIN']
        names = native['PROVENANCE_NAME'] + b'\0'
        for mutation in ('oversize', 'empty', 'unknown', 'midread', 'stable'):
            with self.subTest(mutation=mutation):
                subject = native['Metadata'](); reads = []
                def listing(_fd, output, _size, _options):
                    body = b'org.example.badattr' if mutation == 'unknown' else names
                    if output is not None:
                        ctypes.memmove(output, body, len(body))
                    return len(body)
                def getting(_fd, _name, output, _size, _position, _options):
                    if output is None:
                        return 65 if mutation == 'oversize' else 0 if mutation == 'empty' else 11
                    reads.append(1)
                    body = (b'b' if mutation == 'midread' and len(reads) == 2 else b'a') * 11
                    ctypes.memmove(output, body, len(body))
                    return len(body)
                subject.list, subject.get = listing, getting
                if mutation == 'stable':
                    self.assertEqual(subject.provenance(123), b'a' * 11)
                else:
                    with self.assertRaises(ValueError):
                        subject.provenance(123)

    @unittest.skipUnless(sys.platform == 'darwin', 'actual Darwin ACL and xattrs')
    def test_darwin_foreign_metadata_stays_refused(self):
        import ctypes
        import pwd
        import subprocess
        lib = ctypes.CDLL('/usr/lib/libSystem.B.dylib', use_errno=True)
        put = lib.fsetxattr
        put.argtypes = [ctypes.c_int, ctypes.c_char_p, ctypes.c_void_p,
                        ctypes.c_size_t, ctypes.c_uint32, ctypes.c_int]
        for mutation in ('unknown', 'quarantine', 'resource-fork', 'acl'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                audit = load_audit(); f = self.fixture(Path(temporary).resolve(), audit)
                with closing(self.capture(audit, f)) as subject:
                    moved = self.retire(f)
                    path = moved / '.agentplugins-runtime/skills/owned-test/SKILL.md'
                    if mutation == 'acl':
                        rule = 'user:' + pwd.getpwuid(os.geteuid()).pw_name + ' allow read'
                        subprocess.run(['chmod', '+a', rule, str(path)], check=True,
                                       capture_output=True)
                    else:
                        name = {'unknown': b'org.example.TEST-foreign',
                                'quarantine': b'com.apple.quarantine',
                                'resource-fork': b'com.apple.ResourceFork',
                                }[mutation]
                        body = b'x'
                        fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
                        try:
                            self.assertEqual(put(fd, name, body, len(body), 0, 0), 0)
                        finally:
                            os.close(fd)
                    residuals = self.residuals(audit, f)
                    self.assertEqual(subject.finish(residuals, f['cleanup'])['status'],
                                     'unresolved-cache-retirement')
                    self.assertEqual(residuals, self.residuals(audit, f))

    def test_fresh_snapshot_rescans_late_identity_and_unsafe_paths(self):
        audit = load_audit()
        for mutation in ('unrelated', 'identity-path', 'identity-content', 'symlink'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                subject = self.capture(audit, f)
                self.retire(f)
                residuals = self.residuals(audit, f)
                self.assertTrue(residuals)
                original = subject.snapshotter
                def late_snapshot(roots):
                    if mutation == 'identity-path':
                        (f['profile'] / 'owned-test.json').write_text('{}')
                    elif mutation == 'identity-content':
                        (f['profile'] / 'late-config.json').write_text('{"name":"owned-test"}')
                    elif mutation == 'symlink':
                        (f['profile'] / 'late-link').symlink_to(f['state'])
                    else:
                        (f['profile'] / 'unrelated-new.txt').write_text('unrelated')
                    return original(roots)
                subject.snapshotter = late_snapshot
                proof = subject.finish(residuals, f['cleanup'])
                self.assertEqual(proof['status'],
                                 'verified-cache-retirement-at-checkpoint' if mutation == 'unrelated'
                                 else 'unresolved-cache-retirement')
                if mutation == 'unrelated':
                    self.assertFalse(proof['writer_closure_claimed'])
                self.assertEqual(subject.fds, [])
                self.assertTrue(all('late-' not in path and not path.endswith('/owned-test.json')
                                    for path in residuals))

    def test_wrong_or_missing_receipt_never_creates_an_empty_authority(self):
        audit = load_audit()
        for mutation in ('missing', 'duplicate', 'source', 'path', 'modified', 'logical-name', 'native-binding', 'preexisting'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                state = json.loads(f['state'].read_text()); record = state['installations'][0]
                objects = record['clients']['owned-binding']['native_objects']
                if mutation == 'missing': objects.clear()
                elif mutation == 'duplicate': objects.append(dict(objects[0]))
                elif mutation == 'source': record['source']['resolved_revision'] = 'e' * 40
                elif mutation == 'path': objects[0]['path'] = str(f['project'] / 'foreign')
                elif mutation == 'modified': objects[0]['user_modified'] = True
                elif mutation == 'logical-name': objects[0]['logical_name'] = 'foreign'
                elif mutation == 'native-binding':
                    doc = json.loads(f['installed'].read_text());doc['plugins'][f['key']][0]['scope'] = 'user'
                    f['installed'].write_text(json.dumps(doc))
                else:
                    f['before'] = audit.scoped_snapshot((f['profile'],))
                f['state'].write_text(json.dumps(state))
                with self.assertRaises((ValueError, KeyError)):
                    self.capture(audit, f)

    def test_ambiguous_unsafe_modified_or_extra_residue_keeps_negative(self):
        audit = load_audit()
        for mutation in ('ambiguous', 'private-mode', 'bytes', 'extra', 'symlink', 'marker',
                         'registry', 'foreign', 'external-residual', 'cleanup-binding', 'new-marker-race', 'late-residual-scan'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                subject = self.capture(audit, f); moved = self.retire(f)
                if mutation == 'ambiguous': (f['cache'].parent / ('.agentplugins-cache-retire-' + '2' * 32)).mkdir()
                elif mutation == 'private-mode': moved.parent.chmod(0o755)
                elif mutation == 'bytes': (moved / '.agentplugins-runtime/skills/owned-test/SKILL.md').write_text('changed')
                elif mutation == 'extra': (moved / 'extra').write_text('unowned')
                elif mutation == 'symlink': (moved / 'link').symlink_to(f['state'])
                elif mutation == 'marker': (moved / '.orphaned_at').write_text('0000000000000')
                elif mutation == 'registry': f['installed'].write_text('{"version":2,"plugins":{},"retained":"changed"}')
                elif mutation == 'cleanup-binding': f['cleanup']['actions'][0]['binding_id'] = 'foreign'
                elif mutation == 'foreign': (f['profile'] / 'foreign-neighbor.txt').write_text('changed')
                residuals = self.residuals(audit, f)
                if mutation == 'external-residual': residuals.append('.claude/other-owned-test.json')
                if mutation == 'late-residual-scan':
                    subject.residual_scanner = lambda observed: list(residuals) + ['.claude/other-owned-test.json']
                if mutation == 'new-marker-race':
                    # A post-read foreign mutation cannot be hidden by a matching inode.
                    original = subject.snapshotter
                    def mutate(roots):
                        result = original(roots)
                        (moved / 'late').write_text('unowned')
                        return result
                    subject.snapshotter = mutate
                proof = subject.finish(residuals, f['cleanup'])
                self.assertEqual(proof['status'], 'unresolved-cache-retirement')
                self.assertEqual(subject.fds, [])

    def test_retained_registry_boolean_to_integer_changes_are_not_preserved(self):
        audit = load_audit()
        for registry in ('installed', 'markets'):
            with self.subTest(registry=registry), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                if registry == 'installed':
                    document = json.loads(f['installed'].read_text())
                    document['plugins']['foreign@other'] = [{'enabled': True}]
                    f['installed'].write_text(json.dumps(document))
                subject = self.capture(audit, f)
                self.retire(f)
                path = f[registry]
                document = json.loads(path.read_text())
                if registry == 'installed': document['plugins']['foreign@other'][0]['enabled'] = 1
                else: document['foreign']['retained'] = 1
                path.write_text(json.dumps(document))
                proof = subject.finish(self.residuals(audit, f), f['cleanup'])
                self.assertEqual(proof['status'], 'unresolved-cache-retirement')
                self.assertEqual(subject.fds, [])

    def test_snapshot_limits_and_hardlinks_are_refused(self):
        audit = load_audit()
        for mutation in ('file', 'total', 'count', 'depth', 'hardlink', 'git', 'lock', 'empty'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve(), audit)
                globals_ = audit.CLAUDE_RETIREMENT_AUDIT['CacheRetirement'].__init__.__globals__
                changes = {'MAX_FILE_BYTES': 1} if mutation == 'file' else {'MAX_TREE_BYTES': 1} if mutation == 'total' else {'MAX_FILES': 1} if mutation == 'count' else {'MAX_DEPTH': 1} if mutation == 'depth' else {}
                if mutation == 'git': (f['cache'] / '.git').mkdir()
                elif mutation == 'lock': (f['cache'] / '.uap-integrations.lock').write_text('unowned')
                elif mutation == 'empty':
                    import shutil
                    shutil.rmtree(f['cache']);f['cache'].mkdir()
                    bundle = f['active'] / '.agentplugins-plugin'
                    shutil.rmtree(bundle);bundle.mkdir()
                if mutation == 'hardlink':
                    os.link(f['cache'] / '.agentplugins-runtime/skills/owned-test/SKILL.md',
                            f['cache'] / 'hardlink')
                with patch.dict(globals_, changes), self.assertRaises(ValueError):
                    self.capture(audit, f)

    def test_do_case_requires_every_old_gate_and_never_hides_raw_residuals(self):
        audit = load_audit()
        for mutation in (None, 'post-list', 'sentinel', 'outside',
                         'reminted-source', 'source-neighbor', 'other-target'):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve(); f = {}; operations = []
                def perform(argv, env, cwd, timeout=105, **kwargs):
                    self.assertEqual(argv[0], '/inert/uap')
                    operation = argv[2] if argv[1] == 'skills' else argv[1]
                    operations.append(operation)
                    if operation == 'add' and not f:
                        f.update(self.fixture(root / 'skill-00', audit))
                        (f['project'] / 'uap.toml').write_text('owned-test')
                        (f['project'] / 'uap.lock').write_text('owned-test')
                    elif operation == 'remove':
                        self.retire(f)
                        (f['project'] / 'uap.lock').unlink()
                        if mutation == 'sentinel': (f['project'] / 'foreign-untouched.txt').write_text('changed')
                        if mutation == 'outside': (f['profile'] / 'owned-test.json').write_text('owned-test')
                    removed = 'remove' in operations
                    retained = []
                    if removed and mutation in ('reminted-source', 'source-neighbor', 'other-target'):
                        entry = dict(f['public'], installation_id='reminted-id', name='renamed-generated-skill')
                        if mutation == 'source-neighbor':
                            entry['source'] += '-other'
                        elif mutation == 'other-target':
                            entry['clients'] = [dict(entry['clients'][0], client_id='codex')]
                        retained.append(entry)
                    return {'exit_code': 1 if removed and operation == 'list' and mutation == 'post-list' else 0,
                            'stdout_tail': '', 'stderr_tail': '', 'timeout': False,
                            '_json': f['added'] if operation == 'add' else f['cleanup'] if operation == 'remove' else
                                     {'data': {'installations': retained if removed else [f['public']]}}}
                with (patch.dict(audit.AGENT_BINARIES, {}, clear=True),
                      patch.object(audit, 'call', side_effect=perform),
                      patch.object(audit, 'matching_installations', side_effect=lambda *a: [f['public']]),
                      patch.object(audit, 'matches_pinned_skill_bytes', return_value=True),
                      patch.object(audit, 'locked_skill_is_pinned', side_effect=lambda *a: (f['project'] / 'uap.lock').exists())):
                    item = {'name': 'owned-test', 'repo': 'example/skills', 'folder': 'owned-test',
                            'source': 'unused', 'skill_md_git_blob_sha1': '0' * 40}
                    row = audit.do_case('/inert/uap', 'claude', 'skill', item, 0, root, {})
                self.assertEqual(operations, ['add', 'list', 'add', 'list', 'remove', 'list'])
                for phase in ("after-add", "repeat-add"):
                    self.assertEqual(row["public_target_states"][phase]["selected_installations"], 1)
                    self.assertEqual(row["public_target_states"][phase]["selected_bindings"], 1)
                self.assertEqual(row["public_target_states"]["after-remove"]["selected_bindings"],
                                 1 if mutation == 'reminted-source' else 0)
                self.assertTrue(row['native_residuals'])
                accepted = mutation in (None, 'source-neighbor', 'other-target')
                self.assertEqual(row['status'], 'passed' if accepted else 'cleanup-failed',
                                 {key: row.get(key) for key in (
                                     'claude_cache_retirement', 'removal_verified', 'sentinels_preserved',
                                     'repeat_verified', 'post_lock_pinned', 'native_residuals')})
                if accepted:
                    self.assertEqual(row['claude_cache_retirement']['status'],
                                     'verified-cache-retirement-at-checkpoint')
                else:
                    self.assertFalse(row['removal_verified'])
                    if mutation == 'reminted-source':
                        self.assertIsNone(row.get('claude_cache_retirement'))


class ClaudeRetirementDiagnosticContracts(unittest.TestCase):
    def test_darwin_presence_refusal_projects_only_authored_boolean_facts(self):
        darwin = runpy.run_path(str(ROOT / "scripts/claude_darwin_metadata.py"))
        projection = runpy.run_path(str(ROOT / "scripts/claude_cache_retirement_audit.py"))
        diagnose = projection["retirement_diagnostic"]
        metadata = projection["metadata"]
        diagnose.__globals__["_DARWIN"] = darwin
        cls = darwin["Metadata"]
        # All-absent extended security is now a legitimate no-ACL header.
        # This diagnostic must exercise only refused partial/ACL headers.
        for presence in ((True, False, False), (True, True, True)):
            with self.subTest(presence=presence):
                native = object.__new__(cls)
                released = []
                native.init = lambda: 1
                native.free = released.append
                native.stat = lambda *_args: 0
                def query(_section, key, output):
                    output._obj.value = dict(zip((3, 6, 5), presence))[key]
                    return 0
                native.query = query
                darwin["check"].__globals__["_METADATA"] = native
                with (patch.object(os, "fstat", return_value=object()),
                      patch("builtins.print") as printed):
                    try:
                        metadata(123)
                    except ValueError as error:
                        self.assertIs(type(error), darwin["PresenceRefusal"])
                        self.assertEqual(str(error), "Darwin cache metadata authority is unresolved")
                        facts = diagnose(error)
                    else:
                        self.fail("presence mismatch was admitted")
                self.assertEqual(released, [1])
                printed.assert_called_once()
                args, kwargs = printed.call_args
                self.assertEqual(kwargs, {"file": sys.stderr, "flush": True})
                self.assertEqual(len(args), 1)
                prefix = "DARWIN_CACHE_PRESENCE="
                self.assertTrue(args[0].startswith(prefix))
                self.assertEqual(json.loads(args[0][len(prefix):]),
                    dict(zip(("uuid_present", "group_uuid_present", "acl_present"), presence)))
                self.assertLess(len(args[0].encode("utf-8")), 128)
                for failure in (RuntimeError("private-print-failure"), KeyboardInterrupt()):
                    with (patch.object(os, "fstat", return_value=object()),
                          patch("builtins.print", side_effect=failure)):
                        if isinstance(failure, Exception):
                            with self.assertRaisesRegex(darwin["PresenceRefusal"],
                                    "^Darwin cache metadata authority is unresolved$"):
                                metadata(123)
                        else:
                            with self.assertRaises(KeyboardInterrupt):
                                metadata(123)
                self.assertEqual(released, [1, 1, 1])
                self.assertEqual({key: facts[key] for key in
                    ("uuid_present", "group_uuid_present", "acl_present")},
                    dict(zip(("uuid_present", "group_uuid_present", "acl_present"), presence)))
                self.assertEqual(facts["module"], "claude-cache-retirement")
                self.assertIs(type(facts["line"]), int)
                self.assertNotIn(str(ROOT), json.dumps(facts))
        # A same-class callback refusal must not inherit an ancestor check's authority.
        native = object.__new__(cls)
        released = []
        native.init = lambda: 1
        native.free = released.append
        native.stat = lambda *_args: 0
        def foreign_query(*_args):
            raise darwin["PresenceRefusal"]((False, False, False))
        native.query = foreign_query
        darwin["check"].__globals__["_METADATA"] = native
        with patch.object(os, "fstat", return_value=object()):
            try:
                metadata(123)
            except ValueError as error:
                self.assertIsNone(darwin["presence_diagnostic"](error))
                self.assertFalse(any(key in diagnose(error) for key in
                    ("uuid_present", "group_uuid_present", "acl_present")))
            else:
                self.fail("callback refusal was swallowed")
        self.assertEqual(released, [1])
        # Matching class/attributes outside the authored check cannot export facts.
        for error in (darwin["PresenceRefusal"]((False, False, False)),
                      ValueError("private-path-uuid-acl")):
            error.presence = (False, False, False)
            try:
                raise error
            except ValueError as caught:
                self.assertEqual(diagnose(caught), {"site": "unavailable"})
        with patch.dict(darwin, {"presence_diagnostic": lambda _error:
                                (_ for _ in ()).throw(RuntimeError("private"))}):
            self.assertEqual(diagnose(ValueError("private")), {"site": "unavailable"})
        with patch.dict(darwin, {"presence_diagnostic": lambda _error:
                                (_ for _ in ()).throw(KeyboardInterrupt())}):
            with self.assertRaises(KeyboardInterrupt):
                diagnose(ValueError("private"))

    def test_authored_site_is_bounded_private_and_unavailable_on_unknown(self):
        module = runpy.run_path(str(ROOT / "scripts/claude_cache_retirement_audit.py"))
        diagnose = module["retirement_diagnostic"]
        for leaf, label in (
                ("claude_cache_retirement_audit.py", "claude-cache-retirement"),
                ("claude_windows_cache_custody.py", "claude-windows-cache-custody"),
                ("gemini_windows_custody.py", "gemini-windows-custody")):
            with self.subTest(module=label):
                namespace = {}
                # Authored filenames are a diagnostic allowlist, not proof that
                # synthetic test execution is native custody evidence.
                exec(compile("def require():\n    raise ValueError('private-path-and-data')\n"
                             "def caller():\n    require()\n",
                             str(ROOT / "scripts" / leaf), "exec"), namespace)
                try:
                    namespace["caller"]()
                except ValueError as error:
                    diagnostic = diagnose(error)
                self.assertEqual(diagnostic, {"module": label, "line": 4})
                self.assertNotIn("private", json.dumps(diagnostic))
                self.assertNotIn(str(ROOT), json.dumps(diagnostic))
        try:
            raise ValueError("private-unknown")
        except ValueError as error:
            self.assertEqual(diagnose(error), {"site": "unavailable"})
        namespace = {}
        exec(compile("def recurse(n):\n    if n: return recurse(n - 1)\n"
                     "    raise ValueError('private-overflow')\n",
                     str(ROOT / "scripts/claude_cache_retirement_audit.py"), "exec"), namespace)
        try:
            namespace["recurse"](70)
        except ValueError as error:
            self.assertEqual(diagnose(error), {"site": "unavailable"})

        class Broken:
            @property
            def __traceback__(self):
                raise ValueError("private-diagnostic-failure")

        self.assertEqual(diagnose(Broken()), {"site": "unavailable"})

        class Interrupted:
            @property
            def __traceback__(self):
                raise KeyboardInterrupt

        # Manual cancellation is not a diagnostic formatting failure.
        with self.assertRaises(KeyboardInterrupt):
            diagnose(Interrupted())


class ClaudeWindowsStreamParserContracts(unittest.TestCase):
    def module(self):
        return runpy.run_path(str(ROOT / "scripts/claude_windows_cache_custody.py"))

    def test_documented_stream_layout_and_strict_record_bounds(self):
        module = self.module()
        def record(name="::$DATA", size=3, allocated=4096, following=0):
            name = name.encode("utf-16-le")
            return struct.pack("<IIqq", following, len(name), size, allocated) + name
        self.assertEqual(module["parse_streams"](record()), (("::$DATA", 3, 4096),))
        for body in (b"", record()[:25], record(following=25), record(size=-1),
                     record(allocated=-1), record(name="\x00")):
            with self.subTest(body=repr(body)), self.assertRaises((ValueError, UnicodeError)):
                module["parse_streams"](body)


class ClaudeWindowsCacheRetirementContracts(unittest.TestCase):
    __unittest_skip__ = sys.platform != "win32"
    __unittest_skip_why__ = "actual 64-bit Windows NTFS custody contract"

    def module(self):
        return runpy.run_path(str(ROOT / "scripts/claude_windows_cache_custody.py"))

    def fixture(self, root, audit):
        module = self.module()
        if not root.exists():
            module["fresh_case"](root)
        else:
            native = module["Native"](lambda: time.monotonic() + 5)
            try:
                native.hold(root)
                native.acl(native.parents[str(root)][0], True, True)
            finally:
                native.close()
        return ClaudeCacheRetirementAuditContracts.fixture(self, root, audit)

    capture = ClaudeCacheRetirementAuditContracts.capture
    retire = ClaudeCacheRetirementAuditContracts.retire
    residuals = ClaudeCacheRetirementAuditContracts.residuals

    def change_dacl(self, subject, path, broad):
        native, c = subject.windows.native, subject.windows.native.ctypes
        descriptor, dacl = c.c_void_p(), c.c_void_p()
        present, defaulted = c.c_int(), c.c_int()
        get = native.security.GetSecurityDescriptorDacl
        get.restype, get.argtypes = c.c_int, [c.c_void_p, c.POINTER(c.c_int),
                                             c.POINTER(c.c_void_p), c.POINTER(c.c_int)]
        change = native.security.SetNamedSecurityInfoW
        change.restype, change.argtypes = c.c_uint32, [c.c_wchar_p, c.c_int, c.c_uint32,
            c.c_void_p, c.c_void_p, c.c_void_p, c.c_void_p]
        # Only disposable fixture paths are passed here. Retain the private
        # principals for cleanup, but introduce a real forbidden trustee on
        # directory mutations. File mutation removes inherited principals.
        if broad:
            text = "D:P" + "".join("(A;OICI;FA;;;" + sid + ")" for sid in sorted(native.allowed))
            text += "(A;;FR;;;S-1-1-0)"
        else:
            text = "D:P(A;;FA;;;" + native.user + ")"
        self.assertTrue(native.security.ConvertStringSecurityDescriptorToSecurityDescriptorW(
            text, 1, c.byref(descriptor), None))
        handle = None
        try:
            self.assertTrue(get(descriptor, c.byref(present), c.byref(dacl), c.byref(defaulted)))
            self.assertTrue(present.value and dacl.value)
            handle = native._handle(native.kernel.CreateFileW(
                str(path), 0x20000, 7, None, 3, 0x02200000, None), "test ACL readback")
            subject.windows.deadline = time.monotonic() + 5
            before = native.acl(handle)
            self.assertEqual(change(str(path), 1, 0x80000004, None, None, dacl, None), 0)
            self.assertNotEqual(native.acl(handle), before, "DACL mutation must be observable")
        finally:
            if handle is not None:
                native._close_handle(handle)
            self.assertFalse(native.kernel.LocalFree(descriptor))

    def test_real_windows_exact_held_retirement_and_optional_marker(self):
        audit = load_audit()
        for marker in (False, True):
            with self.subTest(marker=marker), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "owned-case", audit)
                with closing(self.capture(audit, f)) as subject:
                    backend = subject.windows
                    original = backend.nodes[""][1]
                    handles = [handle for handle, _facts in backend.nodes.values()]
                    handles += [handle for handle, _facts in backend.native.parents.values()]
                    for handle in handles:
                        backend.native._noninherit(handle)
                    moved = self.retire(f, marker)
                    proof = subject.finish(self.residuals(audit, f), f["cleanup"])
                    self.assertEqual(proof["status"], "verified-cache-retirement-at-checkpoint",
                                     proof.get("diagnostic"))
                    self.assertEqual(proof["cache_volume_serial"], original.volume)
                    self.assertEqual(proof["cache_file_id_128"], original.file_id.hex())
                    self.assertEqual(proof["cache_ntfs_selector_64"], original.file_index)
                    self.assertEqual(proof["orphaned_marker_present"], marker)
                    self.assertFalse(proof["writer_closure_claimed"])
                    self.assertTrue(moved.exists())
                    self.assertEqual(backend.nodes, {})
                    self.assertEqual(backend.native.parents, {})
                    flags = backend.native.ctypes.c_uint32()
                    for handle in handles:
                        self.assertFalse(backend.native.kernel.GetHandleInformation(
                            handle, backend.native.ctypes.byref(flags)))

    def test_rename_old_then_create_new_reaches_share_delete_and_refuses_replacements(self):
        audit = load_audit()
        for replacement in ("file", "parent", "cache"):
            with self.subTest(replacement=replacement), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                f = self.fixture(root / "owned-case", audit)
                with closing(self.capture(audit, f)) as subject:
                    moved = self.retire(f)
                    target = (moved / ".agentplugins-runtime/skills/owned-test/SKILL.md"
                              if replacement == "file" else
                              f["cache"].parent if replacement == "parent" else moved)
                    # Rename succeeds with our original HANDLEs still held. A fresh
                    # pathname with equal bytes must never acquire their identity.
                    old = root / "owned-case" / ("displaced-" + replacement)
                    body = target.read_bytes() if replacement == "file" else None
                    target.rename(old)
                    if body is not None:
                        target.write_bytes(body)
                    else:
                        target.mkdir()
                    proof = subject.finish(self.residuals(audit, f), f["cleanup"])
                    self.assertEqual(proof["status"], "unresolved-cache-retirement")
                    self.assertEqual(subject.windows.nodes, {})
                    self.assertEqual(subject.windows.native.parents, {})

    def test_real_ads_and_acl_mutations_fail_closed_at_checkpoint(self):
        audit = load_audit()
        for mutation in ("file-stream", "directory-stream", "case-dacl", "parent-dacl",
                         "container-dacl", "cache-dacl", "file-dacl", "late-stream"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "owned-case", audit)
                with closing(self.capture(audit, f)) as subject:
                    moved = self.retire(f)
                    payload = moved / ".agentplugins-runtime/skills/owned-test/SKILL.md"
                    if mutation in ("file-stream", "directory-stream"):
                        target = payload if mutation == "file-stream" else moved
                        Path(str(target) + ":unowned").write_bytes(b"foreign stream")
                    elif mutation == "late-stream":
                        late_writes = []
                        original = subject.snapshotter
                        def change(roots):
                            result = original(roots)
                            late_writes.append(Path(str(payload) + ":late").write_bytes(b"late"))
                            return result
                        subject.snapshotter = change
                    else:
                        target = {"case-dacl": f["home"].parent, "parent-dacl": f["cache"].parent,
                                  "container-dacl": moved.parent, "cache-dacl": moved,
                                  "file-dacl": payload}[mutation]
                        self.change_dacl(subject, target, mutation != "file-dacl")
                    proof = subject.finish(self.residuals(audit, f), f["cleanup"])
                    if mutation == "late-stream":
                        self.assertEqual(late_writes, [4], "late stream write must complete")
                    self.assertEqual(proof["status"], "unresolved-cache-retirement")
                    self.assertEqual(subject.windows.nodes, {})
                    self.assertEqual(subject.windows.native.parents, {})

    def test_complete_volume_and_128_bit_identity_are_independent_authorities(self):
        audit = load_audit()
        for mutation in ("volume", "id-high-half", "directory-id"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "owned-case", audit)
                with closing(self.capture(audit, f)) as subject:
                    self.retire(f)
                    native = subject.windows.native
                    original = native._facts
                    target = subject.windows.nodes[""][1]
                    def changed(handle, directory):
                        facts = original(handle, directory)
                        if facts.file_id == target.file_id:
                            if mutation == "volume":
                                return facts._replace(volume=facts.volume ^ (1 << 40))
                            if mutation == "id-high-half":
                                body = bytearray(facts.file_id); body[15] ^= 1
                                return facts._replace(file_id=bytes(body))
                            return facts._replace(file_index=facts.file_index ^ (1 << 40))
                        return facts
                    with patch.object(native, "_facts", side_effect=changed):
                        proof = subject.finish(self.residuals(audit, f), f["cleanup"])
                    self.assertEqual(proof["status"], "unresolved-cache-retirement")
                    self.assertEqual(subject.windows.nodes, {})

    def test_windows_bounds_hardlinks_and_unknown_metadata_refuse(self):
        audit = load_audit()
        for mutation in ("file", "total", "count", "depth", "hardlink", "git", "lock"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "owned-case", audit)
                if mutation == "hardlink":
                    os.link(f["cache"] / ".agentplugins-runtime/skills/owned-test/SKILL.md",
                            f["cache"] / "linked")
                elif mutation == "git":
                    (f["cache"] / ".git").mkdir()
                elif mutation == "lock":
                    (f["cache"] / ".uap-integrations.lock").write_text("foreign")
                backend = audit.CLAUDE_RETIREMENT_AUDIT["_WINDOWS"]["Backend"]
                changes = ({"MAX_FILE_BYTES": 1} if mutation == "file" else
                           {"MAX_TREE_BYTES": 1} if mutation == "total" else
                           {"MAX_FILES": 1} if mutation == "count" else
                           {"MAX_DEPTH": 1} if mutation == "depth" else {})
                with patch.dict(backend.__init__.__globals__, changes), self.assertRaises(ValueError):
                    self.capture(audit, f)

    def test_existing_case_is_never_repermissioned(self):
        module = self.module()
        with TemporaryDirectory() as temporary:
            existing = Path(temporary).resolve() / "existing"
            existing.mkdir()
            native = module["Native"](lambda: time.monotonic() + 5)
            try:
                native.hold(existing)
                handle, _facts = native.parents[str(existing)]
                original = native.acl(handle)
                with self.assertRaises(ValueError):
                    module["fresh_case"](existing)
                self.assertEqual(native.acl(handle), original)
            finally:
                native.close()

    # The real Windows backend also runs the original common public/verdict gate
    # control. Its fake public command executor does not count as native E2E.
    test_do_case_requires_every_old_gate_and_never_hides_raw_residuals = (
        ClaudeCacheRetirementAuditContracts.test_do_case_requires_every_old_gate_and_never_hides_raw_residuals)
