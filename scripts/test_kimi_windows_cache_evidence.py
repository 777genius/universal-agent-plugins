import copy
import hashlib
import json
import os
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

import kimi_windows_cache_evidence as proof
from live_install_audit_env_support import load_audit


class KimiWindowsCacheEvidenceTest(unittest.TestCase):
    def setUp(self):
        self.digest = "a" * 64
        self.report = dict(github_sha="head", pr_head_sha="pr", github_run_id="run",
                           fixture_sha256="fixture", platform="win32", architecture="AMD64", target="kimi",
                           kind="skill", client_version={"status": "reported", "value": "2.3.2", "exit_code": 0})
        self.source = {**self.report, "client_version_pin": "2.3.2", "kimi_windows_provenance": {
            "version": "@moonshot-ai/kimi-code@2.3.2", "archive": "kimi-code-win32-x64.zip",
            "archive_integrity": "sha256:" + self.digest, "binary_sha256": self.digest}}
        self.files = [{"path": path, "size_bytes": 2 << 20, "sha256": self.digest} for path in proof.PATHS]
        self.command = Mock(return_value={"exit_code": 0, "timeout": False, "_json": {"files": self.files}})
        self.hash_binary = Mock(return_value=self.digest)

    def capture(self):
        with tempfile.TemporaryDirectory() as directory:
            return proof.capture("kimi.exe", Path(directory), {}, self.command, self.hash_binary,
                                 self.source, self.report)

    def test_reference_uses_owned_capture_and_checks_binary_twice(self):
        self.assertEqual(self.capture()["files"], self.files)
        self.assertEqual(self.hash_binary.call_count, 2)
        self.assertEqual(self.command.call_args.args[0][:2], ["kimi.exe", "__plugin_run_node"])
        self.assertTrue(self.command.call_args.kwargs["capture_full"])
        self.assertEqual(self.command.call_args.kwargs["timeout"], 25)

    def test_only_exact_windows_vendor_route(self):
        self.report["platform"] = "linux"
        self.assertEqual(self.capture()["status"], "reference-unavailable")
        self.report["platform"] = "win32"
        self.report["client_version"]["exit_code"] = False
        self.assertEqual(self.capture()["status"], "reference-unavailable")
        self.command.assert_not_called()

    def test_wrong_source_or_binary_refused_before_command(self):
        self.source["github_run_id"] = "stale"
        self.assertEqual(self.capture()["status"], "reference-unavailable")
        self.source["github_run_id"] = "run"
        self.hash_binary.return_value = "b" * 64
        self.assertEqual(self.capture()["status"], "reference-unavailable")
        self.command.assert_not_called()

    def test_changed_binary_after_command_refused(self):
        self.hash_binary.side_effect = [self.digest, "b" * 64]
        self.assertEqual(self.capture()["status"], "reference-unavailable")

    def test_custody_failure_is_not_swallowed(self):
        self.command.side_effect = RuntimeError("custody unclosed")
        with self.assertRaisesRegex(RuntimeError, "custody unclosed"):
            self.capture()

    def test_reference_strict_shape(self):
        for field, bad in (("path", proof.PATHS[1]), ("size_bytes", True),
                           ("size_bytes", proof.MAX_ASSET_BYTES + 1), ("sha256", "unknown")):
            files = copy.deepcopy(self.files)
            files[0][field] = bad
            with self.subTest(field=field, bad=bad):
                self.assertIsNone(proof.validated_reference({"files": files}))
        self.assertIsNone(proof.validated_reference({"files": self.files[:2]}))

    def test_only_exact_path_digest_and_ambiguous_names_refused(self):
        path = proof.PATHS[0]
        native = path.replace("/", "\\")
        snapshot = {native: self.digest, proof.PATHS[1]: "unreadable", "other": self.digest}
        self.assertEqual([row["sha256"] for row in proof.observe(snapshot)], [self.digest, None, None])
        snapshot[path] = self.digest
        self.assertIsNone(proof.observe(snapshot)[0]["sha256"])


class KimiCacheQualificationTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name).resolve()
        self.home = self.root / "home"
        self.binary = self.root / "kimi.exe"
        self.binary.write_bytes(b"inert pinned executable fixture")
        self.audit = load_audit()
        self.files = []
        for index, name in enumerate(proof.PATHS):
            path = self.home / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(b"\xffvendor fixture\x00" + bytes([65 + index]) * (1 << 20))
            self.files.append({"path": name, "size_bytes": path.stat().st_size,
                               "sha256": self.audit.native_file_digest(path)})
        self.reference = {"status": "embedded-reference-observed", "files": self.files,
                          "binary_sha256": self.audit.native_file_digest(self.binary)}
        self.residuals = [".kimi-code/" + str(Path(name).relative_to(".kimi-code"))
                          + ": unscanned-too-large" for name in proof.PATHS]
        self.selected_paths = [".kimi-code/skills/fixture/SKILL.md", r"C:\case\project\.uap\managed\owned"]
        self.read = self.audit.copilot_settings_read

    def qualify(self):
        return proof.qualify(self.reference, self.residuals, self.home, self.root,
            self.binary, self.audit.native_file_digest, self.read,
            lambda text: self.audit.native_content_has_identity(text, ("fixture",)), self.selected_paths)

    def rewrite_reference(self, index, body):
        path = self.home / proof.PATHS[index]
        path.write_bytes(body)
        self.files[index].update(size_bytes=len(body), sha256=hashlib.sha256(body).hexdigest())

    def test_reads_pinned_binary_assets_without_weakening_generic_residual_scan(self):
        roots = [self.home / ".kimi-code"]
        scanned = self.audit.native_identity_residuals(
            roots, "fixture", self.audit.snapshot(roots), "kimi")
        self.assertEqual(sorted(scanned), sorted(self.residuals))
        observed = self.qualify()
        self.assertEqual(observed["status"], "verified-pinned-vendor-cache-at-checkpoint")
        self.assertTrue(observed["selected_identity_and_paths_absent"])
        self.assertEqual(observed["files"], self.files)
        self.assertEqual(self.audit.native_identity_residuals(
            roots, "fixture", self.audit.snapshot(roots), "kimi"), scanned)

    def test_fourth_large_file_and_missing_duplicate_or_other_residue_refuse(self):
        unknown = self.home / ".kimi-code/cache/unknown"
        unknown.write_bytes(b"x" * ((1 << 20) + 1))
        roots = [self.home / ".kimi-code"]
        actual = self.audit.native_identity_residuals(roots, "fixture", self.audit.snapshot(roots), "kimi")
        original = list(self.residuals)
        for residuals in (actual, original[:2], [original[0]] * 3,
                          [original[0].replace("unscanned-too-large", "unreadable"), *original[1:]],
                          [".kimi-code/skills/fixture/SKILL.md", *original[1:]]):
            with self.subTest(residuals=residuals):
                self.residuals = residuals
                self.assertIsNone(self.qualify())

    def test_vendor_hash_size_reference_and_executable_are_mandatory(self):
        original = copy.deepcopy(self.reference)
        for field, value in (("status", "unqualified"), ("binary_sha256", "0" * 64),
                             ("files", self.files[:2])):
            with self.subTest(field=field):
                self.reference = {**original, field: value}
                self.assertIsNone(self.qualify())
        self.reference = original
        path = self.home / proof.PATHS[0]
        path.write_bytes(b"z" * path.stat().st_size)
        self.assertIsNone(self.qualify())
        self.reference["files"][0]["sha256"] = self.audit.native_file_digest(path)
        self.reference["files"][0]["size_bytes"] += 1
        self.assertIsNone(self.qualify())

    def test_exact_vendor_bytes_still_scan_selected_identity_and_managed_paths(self):
        path = self.home / proof.PATHS[0]
        original = path.read_bytes()
        markers = [b"\nname: fixture\n", b"\nfixture@agentplugins-123456abcdef\n"]
        markers += [path.encode() for path in self.selected_paths]
        markers.append(self.selected_paths[1].replace("\\", "\\\\").encode())
        for marker in markers:
            with self.subTest(marker=marker):
                self.rewrite_reference(0, original + marker)
                self.assertIsNone(self.qualify())

    def test_binary_mode_keeps_default_text_read_contract_and_bound(self):
        path = self.root / "sample"
        path.write_bytes(b"ordinary text\r\n")
        self.assertEqual(self.read(path, self.root), ("ordinary text\r\n", None))
        self.assertEqual(self.read(path, self.root, as_bytes=True), (b"ordinary text\r\n", None))
        path.write_bytes(b"\xffbinary")
        self.assertEqual(self.read(path, self.root, as_bytes=True), (b"\xffbinary", None))
        self.assertEqual(self.read(path, self.root), (None, "unsafe-path"))
        self.assertEqual(self.read(path, self.root, max_bytes=2, as_bytes=True),
                         (None, "not-regular-or-too-large"))

    def test_links_read_refusals_and_mutation_during_read_remain_refused(self):
        path = self.home / proof.PATHS[0]
        link = self.root / "foreign-link"
        os.link(path, link)
        self.assertIsNone(self.qualify())
        link.unlink()
        read = self.read
        self.read = Mock(return_value=(None, "unsafe-path"))
        self.assertIsNone(self.qualify())
        def changed(path, *args, **kwargs):
            value = read(path, *args, **kwargs)
            self.binary.write_bytes(b"changed executable")
            return value
        self.read = changed
        self.assertIsNone(self.qualify())

    def test_earlier_asset_mutation_during_later_read_refuses_final_checkpoint(self):
        first, second = [self.home / path for path in proof.PATHS[:2]]
        read, changed = self.read, []
        def mutate_earlier(path, *args, **kwargs):
            value = read(path, *args, **kwargs)
            if path == second:
                info = first.stat()
                os.utime(first, ns=(info.st_atime_ns, info.st_mtime_ns + 1_000_000_000))
                changed.append(True)
            return value
        self.read = mutate_earlier
        self.assertIsNone(self.qualify())
        self.assertEqual(changed, [True])

    def test_real_cache_proof_cannot_override_public_cleanup_skill_lock_or_source_gates(self):
        body = b"---\nname: fixture\ndescription: inert fixture\n---\n"
        item = {"name": "fixture", "folder": "fixture", "repo": "example/skills", "ref": "a" * 40,
                "source": "https://github.com/example/skills/tree/" + "a" * 40 + "/skills/fixture",
                "skill_md_git_blob_sha1": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()}
        matched = [{"name": "fixture", "installation_id": "owned", "clients": [{
            "client_id": "kimi", "scope": "project", "materialization": "materialized", "activation": "active",
            "authentication": "not_required", "policy": "allowed", "verification": "installation_verified"}]}]
        for mutation in (None, "cleanup-failed", "skill-retained", "lock-retained", "registration-retained", "wrong-source"):
            with self.subTest(mutation=mutation):
                runroot = self.root / str(mutation)
                present, initialized = False, False
                def simulate(argv, env, cwd, *_args, **_kwargs):
                    nonlocal present, initialized
                    project = Path(cwd)
                    skill = project / ".kimi-code/skills/fixture/SKILL.md"
                    if argv[1] == "skills":
                        if not initialized:
                            home = project.parent / "home"
                            for name in proof.PATHS:
                                destination = home / name
                                destination.parent.mkdir(parents=True, exist_ok=True)
                                shutil.copyfile(self.home / name, destination)
                            skill.parent.mkdir(parents=True, exist_ok=True)
                            skill.write_bytes(body)
                            (project / "uap.toml").write_text("# fixture\n")
                            (project / "uap.lock").write_text(json.dumps({"packages": [{
                                "alias": "fixture", "targets": ["kimi"], "tree_digest": "sha256:" + "a" * 64,
                                "manifest_digest": "sha256:" + "b" * 64, "source": {"git": {
                                    "kind": "skill", "skill": "fixture", "repository": item["repo"],
                                    "commit": "b" * 40 if mutation == "wrong-source" else item["ref"],
                                    "path": "skills/fixture"}}}]}))
                            initialized = present = True
                        document = {"schema_version": 1, "command": "skills add", "result": "success",
                                    "status": "succeeded", "scope": "project", "readiness": "ready",
                                    "items": [{"targetId": "kimi", "status": "succeeded", "destinationPath": str(skill.parent)}]}
                    else:
                        if argv[1] == "remove" and mutation != "cleanup-failed":
                            if mutation != "skill-retained":
                                shutil.rmtree(skill.parent)
                            if mutation != "lock-retained":
                                (project / "uap.lock").unlink()
                            present = mutation == "registration-retained"
                        document = {"data": {"installations": matched if present else []}}
                    return {"exit_code": int(argv[1] == "remove" and mutation == "cleanup-failed"),
                            "stdout_tail": "", "stderr_tail": "", "timeout": False, "_json": document}
                with (patch.object(self.audit, "call", side_effect=simulate),
                      patch.object(self.audit, "initialize_project_skill_git_root"),
                      patch.object(self.audit, "matching_installations", return_value=matched),
                      patch.dict(self.audit.KIMI_WINDOWS_CACHE_EVIDENCE, eligible=lambda *_args: True)):
                    row = self.audit.do_case("/inert/agentplugins", "kimi", "skill", item, 0, runroot, {},
                                             client_binary=str(self.binary), kimi_cache_reference=self.reference)
                self.assertEqual(row["status"] == "passed", mutation is None,
                    {key: row.get(key) for key in ("status", "repeat_verified", "removal_verified",
                     "post_removal_leftovers", "post_skill_tree_delta", "native_residuals",
                     "repeat_lock_unchanged", "repeat_native_unchanged")})
                self.assertEqual(row["removal_verified"], mutation is None)
                self.assertTrue(row["sentinels_preserved"])
                if mutation in (None, "skill-retained", "lock-retained", "registration-retained"):
                    self.assertEqual(row["kimi_windows_cache_proof"]["status"],
                                     "verified-pinned-vendor-cache-at-checkpoint")


if __name__ == "__main__":
    unittest.main()
