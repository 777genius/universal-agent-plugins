"""Parser/renderer regression tests, not native CLI qualification."""
import unittest
import copy
import json
import shutil
import tempfile
import subprocess
import os
from unittest.mock import patch
from harness import Fixture
from harness import Screen
from harness import Session
from selection_matrix import CASES, SETS, Keyboard, choices, plan_ids, selected_frame, prepare_codex_registry, installed
from types import SimpleNamespace


class InstallationTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.fixture = Fixture(self.tmp.name)
        native = self.fixture.package / '.codex-plugin/plugin.json'
        native.parent.mkdir()
        native.write_text('{\n  "description": "Synthetic terminal fixture",\n'
                          '  "name": "pty-synthetic",\n  "version": "1.0.0"\n}\n')

    def materialize(self, selected):
        fixture = self.fixture
        self.targets = {}
        bindings = {}
        for client in selected:
            root = (fixture.data / 'managed/clients/codex' if client == 'codex'
                    else fixture.home / '.cursor')
            target = root / 'pty-synthetic'
            shutil.copytree(fixture.package, target)
            self.targets[client] = target
            binding_id = client + '-binding'
            bindings[binding_id] = {
                'client_id': client, 'client_binding_id': binding_id,
                'materialization': 'materialized',
                'activation': 'active' if client == 'codex' else 'unknown',
                'authentication': 'unknown', 'target_locator': str(target),
                'receipts': [{'phase': 'committed', 'client_binding_id': binding_id,
                              'active_path': str(target)}],
            }
        self.body = {'installations': [{'clients': bindings}]}
        self.save_state()
        (fixture.data / 'synthetic-codex-registry.json').write_text(
            json.dumps({'installed': [{'enabled': True}]}))
        installed(fixture, selected)

    def save_state(self):
        (self.fixture.data / 'state-v2.json').write_text(json.dumps(self.body))

    def test_each_selected_set_accepts_valid_packages(self):
        # Separate fixture per selection avoids residue from earlier selections.
        for selected in SETS.values():
            with self.subTest(selected=selected):
                with tempfile.TemporaryDirectory() as root:
                    original = self.fixture
                    try:
                        self.fixture = Fixture(root)
                        shutil.copytree(original.package / '.codex-plugin',
                                        self.fixture.package / '.codex-plugin')
                        self.materialize(selected)
                    finally:
                        self.fixture = original

    def test_both_rejects_missing_wrong_and_changed_cursor_manifest(self):
        self.materialize(SETS['both'])
        manifest = self.targets['cursor'] / 'plugin.json'
        source = manifest.read_bytes()
        for corruption, message in (
                (None, 'native package manifest missing'),
                (b'{"name": "wrong"}', 'wrong package materialized'),
                (source + b'\n', 'package manifest bytes differ from source')):
            with self.subTest(corruption=corruption):
                if corruption is None:
                    manifest.unlink()
                else:
                    manifest.write_bytes(corruption)
                with self.assertRaisesRegex(AssertionError, message):
                    installed(self.fixture, SETS['both'])
                manifest.write_bytes(source)

    def test_both_rejects_changed_codex_native_bytes(self):
        self.materialize(SETS['both'])
        native = self.targets['codex'] / '.codex-plugin/plugin.json'
        native.write_bytes(native.read_bytes() + b'\n')
        with self.assertRaisesRegex(AssertionError, 'Codex native manifest bytes'):
            installed(self.fixture, SETS['both'])

    def test_both_rejects_extra_installation(self):
        self.materialize(SETS['both'])
        self.body['installations'].append(copy.deepcopy(self.body['installations'][0]))
        self.save_state()
        with self.assertRaisesRegex(AssertionError, 'exactly one fresh installation'):
            installed(self.fixture, SETS['both'])

    def test_both_rejects_extra_binding(self):
        self.materialize(SETS['both'])
        bindings = self.body['installations'][0]['clients']
        bindings['extra'] = copy.deepcopy(bindings['cursor-binding'])
        self.save_state()
        with self.assertRaisesRegex(AssertionError, 'binding identities differ'):
            installed(self.fixture, SETS['both'])


class EvidenceTests(unittest.TestCase):
    @unittest.skipUnless(os.name == 'posix', 'pipe capture is Unix only')
    def test_drain_consumes_all_pending_output(self):
        master, writer = os.pipe()
        self.addCleanup(os.close, master)
        self.addCleanup(os.close, writer)
        session = Keyboard.__new__(Keyboard)
        session.master = master
        session.read_chunk = 3
        session.timeout = 2
        session.raw = bytearray()
        session.screen = Screen()
        output = b'first\r\nlast\x1b[?25h'
        os.write(writer, output)
        session.drain()
        self.assertEqual(bytes(session.raw), output)
        self.assertIn('last', session.screen.snapshot())
        self.assertFalse(session.pump(0))


    def test_inherited_drain_reads_every_ready_chunk_until_empty(self):
        for chunks in ((b'line_probe\r\n', b'RESTORE_OK_probe\r\n'), ()):
            with self.subTest(chunks=chunks):
                session = object.__new__(Keyboard)
                session.timeout = 1
                session.raw = bytearray()
                session.screen = Screen()
                pending = iter(chunks)

                def base_pump(owner, timeout):
                    self.assertEqual(timeout, 0)
                    data = next(pending, b'')
                    owner.raw.extend(data)
                    owner.screen.feed(data)
                    return bool(data)

                with patch.object(Session, 'pump', autospec=True, side_effect=base_pump) as pump:
                    session.drain()
                self.assertEqual(bytes(session.raw), b''.join(chunks))
                self.assertEqual(pump.call_count, len(chunks) + 1)
                self.assertEqual('RESTORE_OK_probe' in session.screen.snapshot(), bool(chunks))

    def test_matrix_covers_each_nonempty_set_both_decisions(self):
        self.assertEqual(set(SETS.values()), {('codex',), ('cursor',), ('codex', 'cursor')})
        for name in SETS:
            for decision in ('no', 'yes'):
                self.assertIn(name + '-' + decision, CASES)
        self.assertIn('neither', CASES)

    @unittest.skipUnless(os.name == 'posix', 'shell client fixture is Unix only')
    def test_registry_protocol_is_strict_and_read_only(self):
        with tempfile.TemporaryDirectory(prefix="registry é's ") as root:
            fixture = Fixture(root)
            prepare_codex_registry(fixture)
            for argv, code, output in [(['plugin', 'list', '--marketplace', 'any', '--json'], 0, '{"installed": []}'),
                                       (['plugin', 'install', 'anything'], 97, ''),
                                       (['plugin', 'list', '--marketplace', 'any', '--json', 'extra'], 97, ''),
                                       (['plugin', 'list', '--json'], 97, '')]:
                result = subprocess.run([str(fixture.bin / 'codex'), *argv],
                                        env={}, capture_output=True, text=True, timeout=10)
                self.assertEqual(result.returncode, code)
                self.assertEqual(result.stdout.strip(), output)
                fixture.unchanged()

    @unittest.skipUnless(os.name == 'posix', 'shell client fixture is Unix only')
    def test_registry_activation_with_isolated_environment(self):
        with tempfile.TemporaryDirectory(prefix="registry é's ") as root:
            fixture = Fixture(root)
            prepare_codex_registry(fixture)
            market = fixture.data / 'managed/clients/codex/test-market'
            manifest = market / '.agents/plugins/marketplace.json'
            manifest.parent.mkdir(parents=True)
            manifest.write_text(json.dumps({'name': 'test-market'}))
            commands = [(['plugin', 'marketplace', 'add', str(fixture.package), '--json'], 97),
                        (['plugin', 'marketplace', 'add', str(market), '--json'], 0),
                        (['plugin', 'add', 'pty-synthetic@test-market', '--json'], 0),
                        (['plugin', 'list', '--marketplace', 'test-market', '--json'], 0)]
            for argv, code in commands:
                result = subprocess.run([str(fixture.bin / 'codex'), *argv], env={},
                                        capture_output=True, text=True, timeout=10)
                self.assertEqual(result.returncode, code, result.stderr)
            installed_plugins = json.loads(result.stdout)['installed']
            self.assertEqual(installed_plugins[0]['pluginId'], 'pty-synthetic@test-market')
            self.assertTrue(installed_plugins[0]['enabled'])
            self.assertEqual(len((fixture.root / 'stub.log').read_text().splitlines()), 4)

    def test_eof_covers_both_prompts_and_partial_confirmation(self):
        for name in ('selection-eof', 'confirmation-eof', 'confirmation-partial-eof'):
            self.assertIn(name, CASES)

    def test_plan_ignores_labels_but_retains_wrong_and_duplicate_ids(self):
        self.assertEqual(plan_ids('OpenAI Codex (codex)\nTarget: cursor\nTarget: codex\n'),
                         ['cursor', 'codex'])
        self.assertEqual(plan_ids('│ Target: cursor  │\r\n│ Target: codex   │\r\n'),
                         ['cursor', 'codex'])
        self.assertEqual(plan_ids('Target: cursor\nTarget: cursor\n'), ['cursor', 'cursor'])

    def test_display_order_and_selection_are_independent_assertions(self):
        screen = Screen()
        screen.feed(b'[ ] OpenAI Codex (codex)\r\n')
        screen.feed('[•] Cursor (cursor)'.encode())
        session = SimpleNamespace(screen=screen)
        selected_frame(session, ('codex', 'cursor'), ('cursor',))
        with self.assertRaises(AssertionError): selected_frame(session, ('codex', 'cursor'), ('codex',))
        screen = Screen()
        screen.feed('[•] Cursor (cursor)\r\n[ ] OpenAI Codex (codex)'.encode())
        with self.assertRaises(AssertionError):
            selected_frame(SimpleNamespace(screen=screen), ('codex', 'cursor'), ('cursor',))

    def test_reverse_index_redraw_preserves_identity(self):
        raw = '[•] Codex (codex)\r\n[•] Cursor (cursor)\r\x1bM[ ]'.encode()
        screen = Screen()
        screen.feed(raw.replace(b'\x1bM', b'\x1b[1A'))
        self.assertEqual(choices(screen.snapshot()), [(' ', 'codex'), ('•', 'cursor')])


if __name__ == '__main__':
    unittest.main()
