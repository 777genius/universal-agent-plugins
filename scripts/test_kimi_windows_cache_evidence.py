import copy
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock

import kimi_windows_cache_evidence as proof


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


if __name__ == "__main__":
    unittest.main()
