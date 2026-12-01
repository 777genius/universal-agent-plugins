"""Filesystem and SQLite controls for the Marketing Kit Codex profile owner."""

from contextlib import closing, contextmanager
import hashlib
import json
import os
import sys
from pathlib import Path
import runpy
import shutil
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

from marketing_kit_codex_profile import CodexProfile
if __package__:
    from .marketing_kit_test_fixtures import private_codex_executable
else:
    from marketing_kit_test_fixtures import private_codex_executable

ROOT = Path(__file__).resolve().parents[1]


class MarketingCodexProfileContracts(unittest.TestCase):
    @contextmanager
    def fixture(self, *, system=False, bootstrap_mutation=None):
        audit = runpy.run_path(str(ROOT / "scripts/live-install-audit.py"))
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            case = root / "A"
            home, project, data = (case / name for name in ("home", "project", "data"))
            for path in (home, project, data):
                path.mkdir(parents=True)
            for name in audit["NATIVE_ROOTS"]["codex"]:
                (home / name).mkdir(parents=True, exist_ok=True)
            foreign = home / ".codex/foreign.txt"
            foreign.write_bytes(b"unmanaged original\n")
            env = audit["isolated_client_env"](home, case, data)
            runtime = home / ".local/state/codex-sqlite"
            database = runtime / "state_5.sqlite"
            body = b'ACRONYMS = {\n    "playwright": "Playwright",\n}\n'
            relative = "control/SKILL.md"
            globals_ = audit["CODEX_RUNTIME_AUDIT"]["CodexPluginSQLiteAudit"].__init__.__globals__

            async def exchange(binary, cwd, profile, environment, *, sqlite_baseline=False):
                self.assertTrue(sqlite_baseline)
                self.assertEqual(cwd, project)
                self.assertEqual(environment["CODEX_HOME"], str(home / ".codex"))
                with closing(sqlite3.connect(database)) as connection:
                    connection.execute("CREATE TABLE owned_state(value TEXT)")
                    connection.execute("INSERT INTO owned_state VALUES ('unchanged')")
                    connection.commit()
                if system:
                    system_root = profile / "skills/.system"
                    (system_root / "control").mkdir(parents=True)
                    (system_root / relative).write_bytes(body)
                    (system_root / ".codex-system-skills.marker").write_bytes(globals_["SYSTEM_SKILL_MARKER"])
                if bootstrap_mutation is not None:
                    bootstrap_mutation(home, project, data)
                return {"data": [{"cwd": str(project), "errors": [], "skills": []}]}

            replacements = {"_exchange": exchange}
            if system:
                replacements.update(SYSTEM_SKILL_FILES={relative: (len(body), hashlib.sha256(body).hexdigest())},
                                    SYSTEM_SKILL_DIRECTORIES=frozenset(("control",)))
            with (patch.dict(audit["AGENT_BINARIES"], {"codex": "/inert/codex"}, clear=True),
                  patch.dict(globals_, replacements)):
                observer = CodexProfile(audit, root, env, project)
                yield audit, root, home, project, data, database, observer

    def test_real_orchestrator_prepares_each_profile_once_and_preserves_sticky_failures(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        audit = runner["audit"]
        runtime_globals = audit["CODEX_RUNTIME_AUDIT"]["CodexPluginSQLiteAudit"].__init__.__globals__
        async def exchange(binary, project, profile, environment, **kwargs):
            database = Path(environment["HOME"]) / ".local/state/codex-sqlite/state_5.sqlite"
            with closing(sqlite3.connect(database)) as connection:
                connection.execute("CREATE TABLE owned_state(value TEXT)")
                connection.execute("INSERT INTO owned_state VALUES ('unchanged')")
                connection.commit()
            return {"data": [{"cwd": str(project), "errors": [], "skills": []}]}
        import sys
        with tempfile.TemporaryDirectory() as temporary, \
                patch.dict(audit["AGENT_BINARIES"], {"codex": private_codex_executable(Path(temporary))}), \
                patch.dict(runtime_globals, {"_exchange": exchange}), \
                patch.dict(runner["prepare_codex_sqlite"].__globals__, {
                    "invoke": lambda *a, **k: {"exit_code": 0, "stdout_full": "codex-cli 0.153.4"}}):
            root = Path(temporary).resolve()
            profiles = runner["MarketingCodexSQLiteProfiles"]("codex")
            for name in ("A", "B", "C"):
                env, project, *_ = runner["run_case"]("unused", "codex", root, name)
                proof = profiles.prepare(name, env, project)
                self.assertIsInstance(proof, runner["CodexProfile"])
                self.assertIs(proof, profiles.profiles[name])
                self.assertEqual(list((Path(env["HOME"]) / ".codex/tmp/arg0").iterdir()), [])
            profiles.checkpoint("final-qualification")
            for proof in profiles.profiles.values():
                proof.checkpoint("final-lifecycle")
            self.assertTrue(all(p["runtime_semantics_unchanged"] for p in profiles.evidence().values()))
            proof = profiles.profiles["A"]
            with patch.object(proof.runtime, "checkpoint", side_effect=ValueError("late failure")):
                with self.assertRaisesRegex(ValueError, "late failure"):
                    proof.checkpoint("late-outer-check")
            record = profiles.evidence()["A"]
            self.assertFalse(record["runtime_semantics_unchanged"])
            self.assertEqual(record["final_checkpoint"], "failed")
            self.assertEqual(record["failed_phase"], "late-outer-check")
            proof = profiles.profiles["B"]
            with patch.object(proof.runtime, "checkpoint", side_effect=KeyboardInterrupt("late orchestrator failure")):
                with self.assertRaisesRegex(KeyboardInterrupt, "late orchestrator failure"):
                    profiles.checkpoint("late-orchestrator-check")
            record = profiles.evidence()["B"]
            self.assertFalse(record["runtime_semantics_unchanged"])
            self.assertEqual(record["final_checkpoint"], "failed")
            self.assertEqual(record["failed_phase"], "late-orchestrator-check")

    @unittest.skipUnless(sys.platform == "linux", "strict Linux image fixture custody")
    def test_marketing_fixtures_do_not_borrow_external_interpreter_authority(self):
        if __package__:
            from .test_live_install_audit_env import IsolatedClientEnvironmentTest, MarketingKitCodexSQLiteTest
        else:
            from test_live_install_audit_env import IsolatedClientEnvironmentTest, MarketingKitCodexSQLiteTest
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        cases = ((MarketingKitCodexSQLiteTest, "test_marketing_kit_version_probe_uses_removed_separate_native_profile"),
                 (IsolatedClientEnvironmentTest, "test_marketing_kit_real_codex_main_captures_evidence_before_cleanup"))
        for mutation in ("group-write", "hardlink"):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                external = root / "external-python"
                external.write_bytes(b"inert externally managed interpreter surrogate")
                external.chmod(0o775 if mutation == "group-write" else 0o755)
                if mutation == "hardlink":
                    os.link(external, root / "external-python-alias")
                original = external.lstat()
                with self.assertRaisesRegex(ValueError, "not a stable image"):
                    runner["codex_arg0_image_pin"](external)
                # Preserve every existing stage, version and custody assertion
                # while the ambient interpreter demonstrably fails admission.
                failures = []
                with patch.object(sys, "executable", str(external)):
                    for case_type, name in cases:
                        result = unittest.TestResult()
                        case_type(name).run(result)
                        if not result.wasSuccessful():
                            failures.append((name, result.errors + result.failures))
                self.assertEqual(failures, [])
                current = external.lstat()
                self.assertEqual((original.st_mode, original.st_nlink, original.st_ino),
                                 (current.st_mode, current.st_nlink, current.st_ino))
                self.assertEqual(external.read_bytes(), b"inert externally managed interpreter surrogate")

    def test_shared_bootstrap_protects_foreign_bytes_and_records_exact_runtime(self):
        with self.fixture() as (_, _, home, _, _, database, observer):
            self.assertEqual((home / ".codex/foreign.txt").read_bytes(), b"unmanaged original\n")
            self.assertTrue(database.is_file())
            self.assertFalse((home / ".codex/state_5.sqlite").exists())
            self.assertEqual(list((home / ".codex/tmp/arg0").iterdir()), [])
            observer.checkpoint("after-public-add")
            proof = observer.evidence()
            self.assertEqual(proof["native_version"], "0.153.4")
            self.assertFalse(proof["runtime_semantics_unchanged"])
            self.assertEqual(proof["final_checkpoint"], "not_run")
            self.assertIsNone(proof["failed_phase"])
            self.assertEqual([row["phase"] for row in proof["observations"]],
                             ["before-install", "profile-initialized", "after-public-add"])

    def test_evidence_requires_actual_final_lifecycle_checkpoint(self):
        with self.fixture() as (_, _, _, _, _, _, observer):
            self.assertFalse(observer.evidence()["runtime_semantics_unchanged"])
            observer.checkpoint("final-lifecycle")
            proof = observer.evidence()
            self.assertTrue(proof["runtime_semantics_unchanged"])
            self.assertEqual(proof["final_checkpoint"], "passed")
            self.assertIsNone(proof["failed_phase"])
            self.assertEqual(proof["observations"][-1]["phase"], "final-lifecycle")

    def test_real_sqlite_failure_remains_sticky_after_restoration_and_final(self):
        with self.fixture() as (_, _, _, _, _, database, observer):
            with closing(sqlite3.connect(database)) as connection:
                connection.execute("UPDATE owned_state SET value='changed'")
                connection.commit()
            with self.assertRaisesRegex(ValueError, "table contents changed"):
                observer.checkpoint("after-public-mutation")
            proof = observer.evidence()
            self.assertFalse(proof["runtime_semantics_unchanged"])
            self.assertEqual(proof["final_checkpoint"], "failed")
            self.assertEqual(proof["failed_phase"], "after-public-mutation")
            with closing(sqlite3.connect(database)) as connection:
                connection.execute("UPDATE owned_state SET value='unchanged'")
                connection.commit()
            observer.checkpoint("final-lifecycle")
            self.assertTrue(observer.runtime.evidence()["runtime_semantics_unchanged"])
            self.assertEqual(observer.evidence()["failed_phase"], "after-public-mutation")
            self.assertFalse(observer.evidence()["runtime_semantics_unchanged"])

    def test_checkpoint_interruption_is_reraised_and_never_positive_evidence(self):
        with self.fixture() as (_, _, _, _, _, _, observer):
            observer.checkpoint("final-lifecycle")
            self.assertTrue(observer.evidence()["runtime_semantics_unchanged"])
            with patch.object(observer.runtime, "checkpoint", side_effect=KeyboardInterrupt("inert interruption")):
                with self.assertRaisesRegex(KeyboardInterrupt, "inert interruption"):
                    observer.checkpoint("interrupted-after-final")
            proof = observer.evidence()
            self.assertFalse(proof["runtime_semantics_unchanged"])
            self.assertEqual(proof["final_checkpoint"], "failed")
            self.assertEqual(proof["failed_phase"], "interrupted-after-final")

    def test_successful_runtime_observation_cannot_mask_outer_postguard_failure(self):
        with self.fixture() as (_, _, _, _, _, _, observer):
            original, calls = observer.guard, []
            def fail_postguard():
                original()
                calls.append(True)
                if len(calls) == 2:
                    raise ValueError("inert outer postguard failure")
            with patch.object(observer, "guard", side_effect=fail_postguard):
                with self.assertRaisesRegex(ValueError, "inert outer postguard failure"):
                    observer.checkpoint("postguard-failed")
            proof = observer.evidence()
            self.assertEqual(proof["observations"][-1]["phase"], "postguard-failed")
            self.assertFalse(proof["runtime_semantics_unchanged"])
            self.assertEqual(proof["final_checkpoint"], "failed")
            self.assertEqual(proof["failed_phase"], "postguard-failed")

    def test_bootstrap_cannot_rebaseline_foreign_home_project_or_data_changes(self):
        for name in ("home", "project", "data"):
            with self.subTest(root=name):
                def mutate(home, project, data):
                    {"home": home, "project": project, "data": data}[name].joinpath("unexpected").write_text("changed")
                with self.assertRaisesRegex(ValueError, "protected fixture authority"):
                    with self.fixture(bootstrap_mutation=mutate):
                        self.fail("an unowned bootstrap effect was accepted")

    def test_sqlite_wal_representation_is_checked_by_unchanged_semantics(self):
        with self.fixture() as (_, _, _, _, _, database, observer):
            with closing(sqlite3.connect(database)) as connection:
                connection.execute("PRAGMA journal_mode=WAL")
                connection.execute("PRAGMA wal_autocheckpoint=0")
                for _ in range(300):
                    connection.execute("UPDATE owned_state SET value='temporary'")
                    connection.execute("UPDATE owned_state SET value='unchanged'")
                    connection.commit()
                self.assertGreater(Path(str(database) + "-wal").stat().st_size, 1 << 20)
                observer.checkpoint("same-logical-state")
                connection.execute("UPDATE owned_state SET value='changed'")
                connection.commit()
                with self.assertRaisesRegex(ValueError, "table contents changed"):
                    observer.checkpoint("changed-logical-state")

    def test_directory_replacement_and_config_retargeting_refuse(self):
        for mutation in ("project", "data", "profile", "config", "primary"):
            with self.subTest(mutation=mutation), self.fixture() as (_, _, home, project, data, database, observer):
                if mutation == "config":
                    (home / ".codex/config.toml").write_text('sqlite_home = "/foreign"\n')
                elif mutation == "primary":
                    saved = database.read_bytes()
                    database.rename(database.with_name("old-primary"))
                    database.write_bytes(saved)
                else:
                    path = {"project": project, "data": data, "profile": home / ".codex"}[mutation]
                    held = path.with_name(path.name + "-original")
                    path.rename(held)
                    shutil.copytree(held, path)
                with self.assertRaises(ValueError):
                    observer.checkpoint("retargeted")

    def test_cleanup_proof_accepts_only_complete_unchanged_system_files(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with self.fixture(system=True) as (_, root, home, _, _, _, observer):
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("codex", home, root, "without-proof")
            proof = check("codex", home, root, "with-proof", codex_profile=observer)
            self.assertEqual(proof["status"], "verified-unchanged-pinned-system-files-at-checkpoint")
            self.assertEqual(set(proof["residuals"]), {".codex/skills/.system/control/SKILL.md"})
            self.assertFalse(proof["writer_closure_claimed"])
            (home / ".codex/state_5.sqlite-wal").write_bytes(b"x" * ((1 << 20) + 1))
            with self.assertRaisesRegex(AssertionError, "unscanned-too-large"):
                check("codex", home, root, "unproved-runtime-path", codex_profile=observer)

    def test_cleanup_rescans_for_non_system_state_created_during_proof(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        for has_system in (False, True):
            with self.subTest(system=has_system), self.fixture(system=has_system) as (_, root, home, _, _, _, observer):
                original = observer.system_files

                def inject():
                    result = original()
                    (home / ".codex/mcp.json").write_text('{"mcpServers":{"playwright":{}}}')
                    return result

                with patch.object(observer, "system_files", side_effect=inject):
                    with self.assertRaisesRegex(AssertionError, "residuals changed"):
                        check("codex", home, root, "late-registration", codex_profile=observer)

    @contextmanager
    def dispatch_fixture(self, *, system=False):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        with self.fixture(system=system) as (_, root, home, _, _, _, observer):
            image = root / "native-codex"
            image.write_bytes(b"inert original native image")
            image.chmod(0o755)
            observer.arg0_image_pin = runner["codex_arg0_image_pin"](image)
            session = home / ".codex/tmp/arg0/codex-arg0ROr33B"
            session.mkdir(mode=0o700)
            (session / ".lock").write_bytes(b"")
            for name in ("apply_patch", "applypatch", "codex-execve-wrapper", "codex-linux-sandbox"):
                (session / name).symlink_to(image)
            yield runner, root, home, observer, image, session

    @unittest.skipUnless(sys.platform == "linux", "pinned Linux arg0 dispatch artifacts")
    def test_cleanup_requires_image_proof_and_preserves_raw_dispatch_residuals(self):
        for system in (False, True):
            with self.subTest(system=system), self.dispatch_fixture(system=system) as (
                    runner, root, home, observer, image, session):
                raw = runner["native_component_residuals"]("codex", home, root, "raw")
                self.assertTrue({".codex/tmp/arg0/" + session.name + "/" + name + ": symlink"
                                 for name in ("apply_patch", "applypatch", "codex-execve-wrapper", "codex-linux-sandbox")} <= raw)
                pin = observer.arg0_image_pin
                observer.arg0_image_pin = None
                with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                    runner["check_removed_native_components"]("codex", home, root, "unproved", codex_profile=observer)
                observer.arg0_image_pin = pin
                proof = runner["check_removed_native_components"]("codex", home, root, "proved", codex_profile=observer)
                self.assertEqual(proof["status"], "verified-pinned-native-artifacts-at-checkpoint")
                self.assertEqual(set(proof["residuals"]), raw)
                self.assertFalse(proof["writer_closure_claimed"])
                self.assertEqual(raw, runner["native_component_residuals"]("codex", home, root, "still-raw"))
                self.assertEqual(hashlib.sha256(image.read_bytes()).hexdigest(),
                                 next(row["native_image_sha256"] for row in proof["residuals"].values()
                                      if isinstance(row, dict) and row.get("kind") == "vendor-arg0-dispatch-symlink"))

    @unittest.skipUnless(sys.platform == "linux", "pinned Linux arg0 dispatch artifacts")
    def test_dispatch_proof_refuses_forged_members_targets_and_changed_image(self):
        mutations = ("target", "relative", "regular", "missing", "extra", "name", "mode", "lock", "lock-link",
                     "lock-hardlink", "session-link", "root-link", "image-bytes", "image-inode", "unknown-session")
        for mutation in mutations:
            with self.subTest(mutation=mutation), self.dispatch_fixture() as (
                    runner, root, home, observer, image, session):
                alias = session / "apply_patch"
                if mutation in ("target", "relative", "regular", "missing"):
                    alias.unlink()
                    if mutation == "target":
                        other = root / "other-image"
                        other.write_bytes(image.read_bytes())
                        alias.symlink_to(other)
                    elif mutation == "relative":
                        alias.symlink_to(os.path.relpath(image, session))
                    elif mutation == "regular":
                        alias.write_bytes(image.read_bytes())
                elif mutation == "extra": (session / "foreign").write_bytes(b"unowned")
                elif mutation == "name": session.rename(session.with_name("marketing-kit"))
                elif mutation == "mode": session.chmod(0o755)
                elif mutation == "lock": (session / ".lock").write_bytes(b"nonempty")
                elif mutation in ("lock-link", "lock-hardlink"):
                    lock = session / ".lock"
                    lock.unlink()
                    other = root / "other-lock"
                    other.write_bytes(b"")
                    if mutation == "lock-link": lock.symlink_to(other)
                    else: os.link(other, lock)
                elif mutation in ("session-link", "root-link"):
                    directory = session if mutation == "session-link" else session.parent
                    moved = root / "moved"
                    directory.rename(moved)
                    directory.symlink_to(moved, target_is_directory=True)
                elif mutation == "image-bytes": image.write_bytes(b"changed original native image")
                elif mutation == "image-inode":
                    image.rename(image.with_name("old-image"))
                    image.write_bytes(b"inert original native image")
                    image.chmod(0o755)
                else: (session.parent / "unrelated").mkdir()
                with self.assertRaises((ValueError, AssertionError, OSError)):
                    runner["check_removed_native_components"]("codex", home, root, "mutated", codex_profile=observer)

    @unittest.skipUnless(sys.platform == "linux", "pinned Linux arg0 dispatch artifacts")
    def test_dispatch_proof_never_covers_foreign_registration_or_outside_alias(self):
        for mutation in ("registration", "outside-alias"):
            with self.subTest(mutation=mutation), self.dispatch_fixture() as (
                    runner, root, home, observer, image, _):
                if mutation == "registration":
                    (home / ".codex/mcp.json").write_text('{"mcpServers":{"playwright":{}}}')
                else:
                    (home / ".codex/apply_patch").symlink_to(image)
                with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                    runner["check_removed_native_components"]("codex", home, root, "foreign", codex_profile=observer)

    @unittest.skipUnless(sys.platform == "linux", "pinned Linux arg0 dispatch artifacts")
    def test_dispatch_image_refusal_retains_only_bounded_authored_facts(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        for variant in ("mode", "reader", "unknown-digest"):
            with self.subTest(variant=variant), tempfile.TemporaryDirectory() as temporary:
                image = Path(temporary).resolve() / "PRIVATE-IMAGE-PATH"
                image.write_bytes(b"PRIVATE-IMAGE-BYTES")
                image.chmod(0o775 if variant == "mode" else 0o755)
                original = runner["audit"]["native_file_digest"]
                def capture(path, *, max_bytes, failure_facts):
                    self.assertEqual(path, image)
                    self.assertEqual(max_bytes, 512 << 20)
                    if variant == "reader":
                        failure_facts.update(operation="open", reason="os-error", errno=13, winerror=None)
                        return "unreadable"
                    if variant == "unknown-digest":
                        return "PRIVATE-DIGEST-VALUE"
                    return original(path, max_bytes=max_bytes, failure_facts=failure_facts)
                with patch.dict(runner["audit"], {"native_file_digest": capture}):
                    with self.assertRaisesRegex(ValueError, "not a stable image;") as refused:
                        runner["codex_arg0_image_pin"](image)
                message = str(refused.exception)
                self.assertNotIn("PRIVATE", message)
                facts = json.loads(message.split("; ", 1)[1])
                expected = {"role": "native-image", "mode": 0o775 if variant == "mode" else 0o755,
                            "links": 1, "bytes": len(b"PRIVATE-IMAGE-BYTES"), "regular": True,
                            "identity_stable": True,
                            "digest_status": {"mode": "sha256", "reader": "unreadable",
                                              "unknown-digest": "unexpected"}[variant]}
                if variant == "reader":
                    expected["read_failure"] = {"operation": "open", "reason": "os-error",
                                                "errno": 13, "winerror": None}
                self.assertEqual(facts, expected)

    @unittest.skipUnless(sys.platform == "linux", "pinned Linux arg0 dispatch artifacts")
    def test_dispatch_image_pin_uses_selected_npm_package_not_profile_links(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            package = root / "@openai/codex"
            binary = package / "bin/codex.js"
            binary.parent.mkdir(parents=True)
            binary.write_bytes(b"inert selected npm entrypoint")
            metadata = package / "package.json"
            metadata.write_text(json.dumps({"name": "@openai/codex", "version": "0.153.4",
                                            "bin": {"codex": "bin/codex.js"}}))
            image = package / "node_modules/@openai/codex-linux-x64/vendor/x86_64-unknown-linux-musl/bin/codex"
            image.parent.mkdir(parents=True)
            image.write_bytes(b"inert original native image")
            image.chmod(0o755)
            with patch.object(runner["audit"]["platform"], "machine", return_value="x86_64"):
                pin = runner["codex_arg0_image_pin"](binary)
                self.assertEqual(pin["native"], image)
                self.assertEqual(set(pin["files"]), {binary, metadata, image})
                metadata.write_text(json.dumps({"name": "@openai/codex", "version": "future"}))
                with self.assertRaisesRegex(ValueError, "pinned version"):
                    runner["codex_arg0_image_pin"](binary)

    def test_every_independent_guard_runs_after_a_failure(self):
        runner = runpy.run_path(str(ROOT / "scripts/marketing-kit-project-release-e2e.py"))
        seen = []

        def guard(name, fail=False):
            seen.append(name)
            if fail:
                raise ValueError(name)

        with self.assertRaisesRegex(ValueError, "first"):
            runner["check_all_guards"]((lambda: guard("first", True), lambda: guard("peer"),
                                        lambda: guard("second", True), lambda: guard("foreign")))
        self.assertEqual(seen, ["first", "peer", "second", "foreign"])


if __name__ == "__main__":
    unittest.main()
