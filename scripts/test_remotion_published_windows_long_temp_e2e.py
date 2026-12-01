"""Inert published-wrapper ownership/routing tests; never native qualification."""

import hashlib
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import subprocess
import tempfile
import unittest
from types import SimpleNamespace
from unittest.mock import Mock, patch


ROOT = Path(__file__).resolve().parents[1]


class PublishedRemotionTempRootTest(unittest.TestCase):
    def setUp(self):
        self.child_patch = patch.object(subprocess, "Popen", side_effect=AssertionError(
            "native/vendor child forbidden in this inert wrapper regression"))
        self.children = self.child_patch.start()
        self.addCleanup(self.child_patch.stop)
        self.temporary = tempfile.TemporaryDirectory(prefix="remotion-published-inert-")
        self.addCleanup(self.temporary.cleanup)
        self.base = Path(self.temporary.name).resolve(strict=True)
        self.runner = self.base / "runner"
        self.default = self.base / "default-windows-profile-with-a-longer-physical-spelling"
        self.runner.mkdir()
        self.default.mkdir()
        self.cli = self.base / "inert-published-cli.exe"
        self.cli.write_bytes(b"inert fixture, never executed\n")
        self.script = run_path(str(ROOT / "scripts/remotion_published_windows_long_temp_e2e.py"))
        self.audit = run_path(str(ROOT / "scripts/live-install-audit.py"))
        self.codex = run_path(str(ROOT / "scripts/codex_runtime_audit.py"))
        self.fixture_bytes = (ROOT / "tests/live-install/fixtures.json").read_bytes()
        self.created, self.calls, self.moved = [], [], []

    def tearDown(self):
        self.children.assert_not_called()

    def replace(self, path):
        original = path.with_name(path.name + "-original")
        path.rename(original)
        self.moved.append(original)
        path.mkdir()
        (path / "foreign.txt").write_bytes(b"foreign replacement must survive\n")

    def run_main(self, *, aliases=False, fault=None, outcome=None, version="agentplugins 0.1.116\n",
                 close=None, executable_version=None):
        """Run actual main and real authority helpers, replacing child transports only."""
        original_resolve, original_lstat = Path.resolve, Path.lstat
        foreign = self.base / "foreign-resolution"
        foreign.mkdir(exist_ok=True)
        (foreign / "foreign.txt").write_bytes(b"unrelated object must survive\n")
        injected = False

        def create(**options):
            parent = Path(options.get("dir", self.default))
            physical = Path(tempfile.mkdtemp(prefix=options["prefix"], dir=parent))
            (physical / "owned.txt").write_bytes(b"original owned bytes\n")
            lexical = physical
            if aliases:
                spelling = parent / "spelling"
                spelling.mkdir(exist_ok=True)
                lexical = spelling / ".." / physical.name
            self.created.append((lexical, physical, physical.lstat()))
            return str(lexical)

        def resolve(path, *args, **kwargs):
            nonlocal injected
            if (not injected and len(self.created) == 2 and path == self.created[1][0]
                    and fault in ("foreign-resolution", "replace-during-handoff")):
                injected = True
                if fault == "foreign-resolution":
                    return foreign
                self.replace(self.created[1][1])
            return original_resolve(path, *args, **kwargs)

        def lstat(path, *args, **kwargs):
            info = original_lstat(path, *args, **kwargs)
            if fault == "reparse" and len(self.created) == 2 and path == self.created[1][0]:
                return SimpleNamespace(st_mode=info.st_mode, st_file_attributes=0x400,
                                       st_reparse_tag=0)
            return info

        def native_case(*args):
            self.attempted_roots = [*getattr(self, "attempted_roots", []), args[5]]
            self.assertEqual(len(self.created), 2, "both handoffs must precede the first case")
            cli, target, kind, item, index, selected, names, pins = args
            self.assertEqual((cli, target, kind, index), (str(self.cli), "codex", "skill", 24))
            fixtures = json.loads(self.fixture_bytes)
            self.assertEqual(item, fixtures["skills"][24])
            self.assertEqual(names, fixtures["plugin_declared_names"])
            self.assertEqual(pins, fixtures["signed_release_pins"])
            lexical, physical, previous = next(row for row in self.created if row[1] == selected)
            observed = self.codex["_real_directory"](selected)
            self.assertEqual(selected, physical)
            self.assertEqual(selected, selected.resolve(strict=True))
            self.assertTrue(os.path.samestat(previous, observed))
            if aliases:
                self.assertNotEqual(lexical, selected)
                with self.assertRaisesRegex(ValueError, "directory is redirected"):
                    self.codex["_real_directory"](lexical)
            self.calls.append(args)
            if fault == "replace-after-case" and len(self.calls) == 1:
                self.replace(physical)
            if outcome is not None:
                return outcome(len(self.calls))
            # This synthetic row tests wrapper routing only, not the native verifier.
            return {"status": "passed", "unit_transport_only": True, "codex_runtime_proof": {"unit_only": True}}

        native = SimpleNamespace(validate_fixtures=self.audit["validate_fixtures"],
                                 bounded_error_traceback=self.audit["bounded_error_traceback"],
                                 do_case=native_case)
        loader = SimpleNamespace(exec_module=lambda _: None)
        imports = SimpleNamespace(util=SimpleNamespace(
            spec_from_file_location=lambda *args: SimpleNamespace(loader=loader),
            module_from_spec=lambda _: native))
        versions = []

        def version_call(argv, **kwargs):
            self.assertEqual(argv, [str(self.cli), "version"])
            self.assertEqual(kwargs["timeout"], 30)
            versions.append(argv)
            observed = executable_version if len(versions) == 2 and executable_version is not None else version
            return SimpleNamespace(returncode=0, stdout=observed)

        commands = SimpleNamespace(run=version_call, check_output=lambda *args, **kwargs:
                                  "inert-wrapper-source" if kwargs.get("text") else self.fixture_bytes)
        environment = SimpleNamespace(name="nt", environ={"RUNNER_TEMP": str(self.runner)})
        lease = SimpleNamespace(guard=lambda: None, close=close or (lambda: None))
        def acquire():
            self.assertEqual(self.created, [], "published acquisition must precede custody profiles")
            return self.cli, {"package_name": "universal-agent-plugins", "package_version": "0.1.116",
                              "sha256_verified": True, "acquisition_scope": "runner-before-isolated-cases"}, lease

        main = self.script["main"]
        handoff_name = ("physical_temp_root_with_authority" if "physical_temp_root_with_authority" in main.__globals__
                        else "physical_temp_root")
        handoff = main.__globals__[handoff_name]
        def checked_handoff(*args):
            result = handoff(*args)
            if fault == "replace-after-handoff" and len(self.created) == 1:
                self.replace(self.created[0][1])
            return result
        error = None
        with patch.dict(main.__globals__, {
                "os": environment, "subprocess": commands, "importlib": imports,
                "acquire_published_cli": acquire,
                handoff_name: checked_handoff,
                "tempfile": SimpleNamespace(mkdtemp=create)}), \
                patch.object(shutil, "which", return_value=str(self.cli)), \
                patch.object(Path, "resolve", resolve), patch.object(Path, "lstat", lstat), \
                patch.object(shutil, "rmtree") as delete, patch("builtins.print"):
            try:
                main()
            except SystemExit as caught:
                error = str(caught)
                self.caught_notes = getattr(caught, "__notes__", [])
            except Exception as caught:
                error = type(caught).__name__ + ": " + str(caught)
            delete.assert_not_called()
        self.assertEqual(len(versions), 2 if version.strip() == "agentplugins 0.1.116" else 1)
        report = self.runner / "remotion-windows-published-0.1.116.json"
        return error, json.loads(report.read_text()) if report.exists() else None

    def test_replacement_after_verified_handoff_never_reaches_case(self):
        error, report = self.run_main(fault="replace-after-handoff")
        self.assertIsNotNone(error)
        self.assertNotIn(self.created[0][1], getattr(self, "attempted_roots", []))
        self.assertEqual(report["results"]["runner-temp"]["error_type"], "RuntimeError")
        self.assertEqual((self.created[0][1] / "foreign.txt").read_bytes(), b"foreign replacement must survive\n")
        self.assertEqual((self.moved[0] / "owned.txt").read_bytes(), b"original owned bytes\n")

    def test_source_native_path_wrapper_keeps_existing_return_contract(self):
        from remotion_windows_long_temp_e2e import physical_temp_root, temp_root_authority
        authority = temp_root_authority(self.runner)
        self.assertEqual(physical_temp_root(self.runner, authority), self.runner)
        self.assertEqual(temp_root_authority(self.runner), authority)

    def test_close_refusal_preserves_completed_cases_and_fails(self):
        close = Mock(side_effect=ValueError("inert close refusal"))
        error, report = self.run_main(close=close)
        self.assertIsNotNone(error)
        self.assertEqual(len(self.calls), 2)
        self.assertEqual(len(report["results"]), 2)
        self.assertEqual(report["cleanup_error_type"], "ValueError")
        close.assert_called_once()

    def test_same_object_alias_reaches_actual_main_as_physical_root_before_cases(self):
        error, report = self.run_main(aliases=True)
        self.assertIsNone(error)
        self.assertEqual(len(self.calls), 2)
        self.assertEqual(report["published_version"], "agentplugins 0.1.116")
        self.assertEqual(report["published_tag"], "agentplugins-v0.1.116")
        self.assertEqual(report["cli_path_kind"], "published-npm-acquired-windows-executable")
        for label, (lexical, physical, previous) in zip(
                ("runner-temp", "default-windows-temp"), self.created):
            retained = report["temp_roots"][label]
            self.assertNotIn("created_path", retained)
            self.assertEqual(retained["created_root_chars"], len(str(lexical / "skill-24")))
            self.assertEqual(retained["root_chars"], len(str(physical / "skill-24")))
            self.assertEqual(retained["cleanup"], "retained-for-evidence")
            self.assertEqual(report["results"][label]["root_chars"], retained["root_chars"])
            self.assertTrue(os.path.samestat(previous, physical.lstat()))
            self.assertEqual((physical / "owned.txt").read_bytes(), b"original owned bytes\n")

    def test_handoff_rejects_changed_foreign_or_reparse_roots_before_any_case(self):
        # Fresh fixture per subcase: a failed first main must not become a new baseline.
        for fault in ("foreign-resolution", "replace-during-handoff", "reparse"):
            with self.subTest(fault=fault):
                separate = PublishedRemotionTempRootTest(methodName="test_same_object_alias_reaches_actual_main_as_physical_root_before_cases")
                separate.setUp()
                try:
                    error, report = separate.run_main(fault=fault)
                    self.assertIn("TEMP setup: ValueError", error)
                    self.assertEqual(separate.calls, [])
                    self.assertEqual(report["results"], {})
                    self.assertEqual(report["setup_error"]["error_type"], "ValueError")
                    self.assertNotIn("error_traceback", report["setup_error"])
                    expected = "retained-for-evidence" if fault == "foreign-resolution" else "retained-unverified"
                    self.assertEqual(report["temp_roots"]["default-windows-temp"]["cleanup"], expected)
                    self.assertTrue(all(physical.is_dir() for _, physical, _ in separate.created))
                    self.assertEqual((separate.base / "foreign-resolution/foreign.txt").read_bytes(),
                                     b"unrelated object must survive\n")
                    if fault == "replace-during-handoff":
                        self.assertEqual((separate.created[1][1] / "foreign.txt").read_bytes(),
                                         b"foreign replacement must survive\n")
                        self.assertEqual((separate.moved[0] / "owned.txt").read_bytes(), b"original owned bytes\n")
                finally:
                    separate.tearDown()
                    separate.doCleanups()

    def test_final_ownership_failure_retains_original_and_replacement_and_fails(self):
        error, report = self.run_main(fault="replace-after-case")
        self.assertEqual(len(self.calls), 2)
        self.assertIn("runner-temp: TEMP ownership ValueError", error)
        self.assertEqual(report["temp_roots"]["runner-temp"]["cleanup"], "retained-unverified")
        self.assertEqual(report["temp_roots"]["default-windows-temp"]["cleanup"], "retained-for-evidence")
        self.assertEqual((self.created[0][1] / "foreign.txt").read_bytes(), b"foreign replacement must survive\n")
        self.assertEqual((self.moved[0] / "owned.txt").read_bytes(), b"original owned bytes\n")

    def test_original_exception_classes_remain_nonzero_with_bounded_traceback(self):
        def failure(index):
            kind = AssertionError if index == 1 else ValueError
            raise kind("inert failure marker " + "x" * 12000)
        error, report = self.run_main(outcome=failure)
        self.assertIn("runner-temp: AssertionError", error)
        self.assertIn("default-windows-temp: ValueError", error)
        for label, kind in (("runner-temp", "AssertionError"), ("default-windows-temp", "ValueError")):
            row = report["results"][label]
            self.assertEqual(row["error_type"], kind)
            self.assertNotIn("error_traceback", row)
            self.assertNotIn("inert failure marker", json.dumps(row))
            self.assertNotIn("case", row)
            self.assertEqual(report["temp_roots"][label]["cleanup"], "retained-for-evidence")

    def test_nonpassed_row_and_wrong_published_version_still_fail(self):
        error, report = self.run_main(outcome=lambda _: {"status": "incomplete-native-proof"})
        self.assertIn("runner-temp: RuntimeError at remotion_published_windows_long_temp_e2e.py:", error)
        self.assertEqual({r["case"]["status"] for r in report["results"].values()}, {"incomplete-native-proof"})
        # A separate case asserts version refusal before any TEMP/profile is authored.
        separate = PublishedRemotionTempRootTest(methodName="test_same_object_alias_reaches_actual_main_as_physical_root_before_cases")
        separate.setUp()
        try:
            error, report = separate.run_main(version="agentplugins 0.1.103\n")
            self.assertIn("does not match 0.1.116", error)
            self.assertEqual(separate.created, [])
            self.assertEqual(separate.calls, [])
            self.assertIsNone(report)
        finally:
            separate.tearDown()
            separate.doCleanups()



    def test_version_refusal_stays_primary_when_execution_close_refuses(self):
        close = Mock(side_effect=ValueError("inert close refusal"))
        error, report = self.run_main(executable_version="agentplugins 0.1.103\n", close=close)
        self.assertEqual(error, "published executable version does not match 0.1.116")
        self.assertEqual(self.caught_notes, ["custody close also failed: ValueError"])
        close.assert_called_once()
        self.assertEqual(self.created, [])
        self.assertEqual(self.calls, [])
        self.assertEqual(report, {"stage": "acquisition", "status": "incomplete"})

    def acquisition(self, *, digest=None, mutation=None, extra=b""):
        """Exercise actual acquisition, replacing only subprocess and NTFS transport."""
        acquire = self.script["acquire_published_cli"]
        original = self.cli.read_bytes()
        payload = {"binary_path": str(self.cli), "version": "0.1.116",
                   "package_name": "universal-agent-plugins", "package_version": "0.1.116",
                   "asset": {"file": "agentplugins_0.1.116_windows_amd64.exe",
                             "size": len(original),
                             "sha256": digest or hashlib.sha256(original).hexdigest()}}
        self.cli.write_bytes(original + extra)
        calls, held = [], []
        class InertCustody:
            def __init__(backend, deadline, *, protect_execution=False):
                self.assertTrue(protect_execution)
                backend.fd, backend.guards, backend.closed = None, 0, False
                backend.parent = None
                held.append(backend)
            def hold(backend, parent):
                backend.parent = parent
            def open_file(backend, path, limit):
                if backend.parent != path.parent or limit != len(original):
                    raise AssertionError("exact parent and size bound required")
                backend.fd = os.open(path, os.O_RDONLY)
                # Oversized transport case deliberately challenges the caller.
                return backend.fd, len(original)
            def guard(backend):
                backend.guards += 1
                if mutation and backend.guards == 4:
                    raise ValueError(mutation)
            def close(backend):
                if backend.fd is not None:
                    os.close(backend.fd)
                backend.closed = True
        def transport(argv, **options):
            calls.append(argv)
            return SimpleNamespace(returncode=0, stderr="",
                stdout=str(self.base) if len(calls) == 1 else json.dumps(payload))
        try:
            with patch.dict(acquire.__globals__, {
                    "subprocess": SimpleNamespace(run=transport),
                    "_WINDOWS_CUSTODY": {"Custody": InertCustody}}), \
                    patch.object(shutil, "which", side_effect=lambda name: name):
                result = acquire()
                self.assertFalse(held[0].closed)
                result[2].guard()
                result[2].close()
                return result
        finally:
            self.assertEqual(len(calls), 2)
            self.assertEqual(len(held), 1)
            self.assertTrue(held[0].closed)
            self.assertEqual(held[0].parent, self.cli.parent)
            self.assertEqual(self.created, [])
            self.assertEqual(self.calls, [])

    def test_acquisition_rejects_wrong_asset_bytes_before_any_lifecycle(self):
        with self.assertRaisesRegex(SystemExit, "digest or custody mismatch"):
            self.acquisition(digest="0" * 64)

    def test_acquisition_binds_digest_and_preserves_held_parent_refusal(self):
        cli, receipt, lease = self.acquisition()
        self.assertEqual(cli, self.cli)
        self.assertTrue(receipt["sha256_verified"])
        self.assertEqual(receipt["binary_verification"], "held-ntfs-parents-and-file")
        self.assertFalse(receipt["verification_custody_closed_before_lifecycle"])
        with self.assertRaisesRegex(ValueError, "held parent changed"):
            self.acquisition(mutation="held parent changed")

    def test_acquisition_rejects_extra_byte_with_exact_pinned_read_bound(self):
        with self.assertRaisesRegex(SystemExit, "digest or custody mismatch"):
            self.acquisition(extra=b"x")

    def test_unreadable_native_snapshot_is_still_rejected_with_bounded_path(self):
        entry = "runner/.codex/state_5.sqlite-wal"
        observed = {entry: "unreadable", "runner/.codex/config.toml": "retained-hash"}
        with self.assertRaisesRegex(
                AssertionError, r"protected scope snapshot unreadable: native entry$"):
            self.audit["scoped_snapshot"]([self.runner], snapshotter=lambda _roots: observed)
        self.assertEqual(observed[entry], "unreadable")


class PublishedExecutableNamedParentLeaseTest(unittest.TestCase):
    def setUp(self):
        helper = run_path(str(ROOT / "scripts/gemini_windows_custody.py"))
        self.refusal = helper["Refusal"]
        self.facts = helper["Facts"](1, b"a" * 16, 1, 2, 3, 4, 5, 0, 1, 16, True)
        self.path = Path("/")
        self.lease = helper["Custody"].__new__(helper["Custody"])
        self.lease.parents = {str(self.path): (10, self.facts)}
        self.lease.leaves, self.lease.named_parents = {}, {}
        self.lease._named_handle = Mock(return_value=20)
        self.lease._name = Mock(return_value=str(self.path))
        self.lease._facts = Mock(return_value=self.facts)
        self.lease._close_handle = Mock()

    def test_named_parent_is_verified_retained_and_closed_with_by_id_parent(self):
        self.lease._hold_named_parent(self.path, self.facts)
        self.lease._named_handle.assert_called_once_with(self.path, True)
        self.lease._facts.assert_called_once_with(20, True)
        self.lease._close_handle.assert_not_called()
        self.assertEqual(self.lease.named_parents, {str(self.path): 20})
        self.lease.close()
        self.assertEqual(self.lease._close_handle.call_args_list,
                         [unittest.mock.call(20), unittest.mock.call(10)])
        self.assertEqual((self.lease.parents, self.lease.named_parents), ({}, {}))
        self.lease.close()
        self.assertEqual(self.lease._close_handle.call_count, 2)

    def test_only_execution_hold_retains_named_pin_without_duplicate_handles(self):
        for protected in (False, True):
            with self.subTest(protect_execution=protected):
                self.lease.parents, self.lease.named_parents = {}, {}
                self.lease.protect_execution = protected
                self.lease._path = Mock(return_value=self.path)
                self.lease._named_handle = Mock(side_effect=[10, 20])
                self.lease._volume, self.lease._named, self.lease.guard = Mock(), Mock(), Mock()
                self.lease.hold(self.path)
                self.lease.hold(self.path)
                self.assertEqual(self.lease.parents, {str(self.path): (10, self.facts)})
                self.assertEqual(self.lease.named_parents, {str(self.path): 20} if protected else {})
                self.assertEqual(self.lease._named_handle.call_count, 2 if protected else 1)
                self.assertEqual(self.lease._sharing(True), 3 if protected else 7)
                self.assertEqual(self.lease._sharing(False), 1 if protected else 7)
                self.lease.close()

    def test_changed_name_identity_or_probe_failure_closes_unadmitted_handle(self):
        for mutation in ("name", "identity", "probe"):
            with self.subTest(mutation=mutation):
                self.lease._close_handle.reset_mock()
                self.lease._name.return_value = "different" if mutation == "name" else str(self.path)
                self.lease._facts.return_value = (self.facts._replace(file_id=b"b" * 16)
                                                   if mutation == "identity" else self.facts)
                self.lease._facts.side_effect = OSError("probe failed") if mutation == "probe" else None
                with self.assertRaises((self.refusal, OSError)):
                    self.lease._hold_named_parent(self.path, self.facts)
                self.assertEqual(self.lease.named_parents, {})
                self.lease._close_handle.assert_called_once_with(20)

    def test_guard_rejects_changed_retained_named_parent(self):
        self.lease._hold_named_parent(self.path, self.facts)
        self.lease._tick, self.lease._named = Mock(), Mock()
        self.lease._entries = Mock(return_value={})
        self.lease.guard()
        self.lease._facts.side_effect = lambda handle, _directory: (
            self.facts._replace(file_id=b"b" * 16) if handle == 20 else self.facts)
        with self.assertRaisesRegex(self.refusal, "held execution parent changed"):
            self.lease.guard()

    def test_hold_failure_closes_all_previously_retained_handles(self):
        self.lease._hold_named_parent(self.path, self.facts)
        self.lease._hold = Mock(side_effect=self.refusal("later parent failed"))
        with self.assertRaisesRegex(self.refusal, "later parent failed"):
            self.lease.hold(self.path)
        self.assertEqual(self.lease._close_handle.call_args_list,
                         [unittest.mock.call(20), unittest.mock.call(10)])
        self.assertEqual((self.lease.parents, self.lease.named_parents), ({}, {}))

    def test_acquisition_refusal_stays_primary_when_all_handle_cleanup_is_attempted(self):
        primary = self.refusal("later parent failed")
        self.lease.named_parents = {str(self.path): 20}
        self.lease._hold = Mock(side_effect=primary)
        self.lease._close_handle = Mock(side_effect=self.refusal("close refused"))
        with self.assertRaises(self.refusal) as caught:
            self.lease.hold(self.path)
        self.assertIs(caught.exception, primary)
        self.assertTrue(any("cleanup" in note for note in primary.__notes__))
        self.assertEqual(self.lease._close_handle.call_args_list,
                         [unittest.mock.call(20), unittest.mock.call(10)])

    def test_named_parent_refusal_stays_primary_when_local_close_refuses(self):
        self.lease._name.return_value = "foreign"
        self.lease._close_handle = Mock(side_effect=self.refusal("close refused"))
        with self.assertRaisesRegex(self.refusal, "execution parent name identity") as caught:
            self.lease._hold_named_parent(self.path, self.facts)
        self.assertTrue(any("cleanup" in note for note in caught.exception.__notes__))
        self.lease._close_handle.assert_called_once_with(20)

    def test_close_attempts_every_handle_after_one_close_refuses(self):
        self.lease.named_parents = {str(self.path): 20, "child": 21}
        def close(handle):
            if handle == 21:
                raise self.refusal("close refused")
        self.lease._close_handle.side_effect = close
        with self.assertRaisesRegex(self.refusal, "close refused"):
            self.lease.close()
        self.assertEqual(self.lease._close_handle.call_args_list,
                         [unittest.mock.call(21), unittest.mock.call(20), unittest.mock.call(10)])
        self.assertEqual((self.lease.parents, self.lease.named_parents), ({}, {}))


@unittest.skipUnless(os.name == "nt", "requires real Windows loader and NTFS sharing")
class PublishedExecutableLeaseWindowsTest(unittest.TestCase):
    def test_loader_runs_while_writes_replacement_and_parent_rename_are_denied(self):
        import time
        helper = run_path(str(ROOT / "scripts/gemini_windows_custody.py"))
        with tempfile.TemporaryDirectory(prefix="uap-execution-lease-") as temporary:
            root = Path(temporary).resolve(strict=True)
            parent = root / "image"
            parent.mkdir()
            executable = parent / "inert-cmd.exe"
            shutil.copyfile(Path(os.environ["SYSTEMROOT"]) / "System32/cmd.exe", executable)
            expected = hashlib.sha256(executable.read_bytes()).hexdigest()
            def execute():
                result = subprocess.run([str(executable), "/d", "/c", "exit", "37"],
                                        capture_output=True, timeout=10)
                self.assertEqual(result.returncode, 37)
            execute()
            deadline = time.monotonic() + 30
            lease = helper["Custody"](lambda: deadline, protect_execution=True)
            try:
                lease.hold(parent)
                descriptor, size = lease.open_file(executable, executable.stat().st_size)
                self.assertEqual(hashlib.sha256(os.read(descriptor, size + 1)).hexdigest(), expected)
                lease.guard()
                execute()
                with self.assertRaises(PermissionError):
                    with executable.open("wb"):
                        pass
                replacement = root / "replacement.exe"
                shutil.copyfile(executable, replacement)
                with self.assertRaises(PermissionError):
                    replacement.replace(executable)
                with self.assertRaises(PermissionError):
                    parent.rename(root / "renamed-image")
                lease.guard()
            finally:
                lease.close()
            execute()
            self.assertEqual(hashlib.sha256(executable.read_bytes()).hexdigest(), expected)


if __name__ == "__main__":
    unittest.main()
