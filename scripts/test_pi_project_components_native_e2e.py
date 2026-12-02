"""Inert Pi raw-Skills fixture contracts; never starts a native or Go child."""
import copy
import json
import os
import tempfile
from pathlib import Path
import unittest
from unittest import mock

import pi_project_components_native_e2e as fixture
import pi_project_native_e2e as trust


class PiReleasePinContracts(unittest.TestCase):
    def test_unknown_version_or_platform_never_downloads(self):
        with mock.patch.object(trust, "run") as download:
            for version, target in (("latest", "linux-amd64"), ("v1.5.0", "linux-arm64")):
                with self.assertRaisesRegex(ValueError, "unsupported pinned Pi"):
                    trust.checked_release(Path("."), target, {}, version)
            download.assert_not_called()

    def test_each_pin_binds_download_tag_and_rejects_wrong_archive(self):
        self.assertEqual(set(trust.PINS_BY_VERSION), {"v1.4.0", "v1.5.0"})
        for version, pins in trust.PINS_BY_VERSION.items():
            self.assertEqual(set(pins), set(trust.PINS))
            for target, (archive, digest, executable) in pins.items():
                with self.subTest(version=version, target=target), tempfile.TemporaryDirectory() as tmp:
                    root = Path(tmp)
                    (root / archive).write_bytes(b"not the pinned archive")
                    with mock.patch.object(trust, "run") as download:
                        with self.assertRaisesRegex(RuntimeError, "SHA-256 mismatch"):
                            if version == trust.VERSION:
                                fixture.checked_release(root, target, {})
                            else:
                                trust.checked_release(root, target, {}, version)
                        self.assertEqual(download.call_args.args[0][3], version)
                        self.assertIn(archive, download.call_args.args[0])
                    self.assertFalse((root / executable).exists())


class PiRawSkillsContracts(unittest.TestCase):
    def ready(self):
        return {"schema_version": 1, "command": "skills add", "result": "success", "readiness": "ready",
                "next_actions": []}

    def inventory(self, scope="project"):
        base = Path("/owned/project/.pi") if scope == "project" else Path("/owned/home/.pi/agent")
        skill = base / "skills" / fixture.PI_RAW_SKILL / "SKILL.md"
        row = {"name": "skill:" + fixture.PI_RAW_SKILL, "description": fixture.PI_RAW_DESCRIPTION, "source": "skill",
               "sourceInfo": {"path": str(skill), "source": "auto", "scope": scope, "origin": "top-level",
                              "baseDir": str(base)}}
        receipt = {"passed": True, "closure_proved": True,
                   "response": {"type": "response", "command": "get_commands", "success": True,
                                "data": {"commands": [row]}}}
        return receipt, skill, base

    @mock.patch.object(fixture.subprocess, "run", side_effect=AssertionError("inert contract started subprocess"))
    def test_scripted_provider_keeps_native_call_proof_without_model_claim(self, _run):
        state = {"status": "passed", "sha": "inert", "target": "inert",
                 "stages": ["scripted_native_mcp_call"],
                 "real_model_qualified": False, "mcp_tools_call_qualified": True}
        before = copy.deepcopy(state)
        with tempfile.TemporaryDirectory() as root:
            destination = Path(root)
            fixture.write_components_evidence(destination, state)
            receipt = json.loads((destination / "pi-project-components-evidence.json").read_text())
        self.assertIs(receipt["real_model_qualified"], False)
        self.assertIs(receipt["mcp_tools_call_qualified"], True)
        self.assertEqual(receipt, before)
        self.assertEqual(state, before)

    def test_receipt_refuses_scripted_provider_real_model_overclaim(self):
        with tempfile.TemporaryDirectory() as root:
            destination = Path(root)
            receipt = destination / "pi-project-components-evidence.json"
            for value in (True, None, 0, 1, "false", [], {}):
                with self.subTest(value=value), self.assertRaises(RuntimeError):
                    fixture.write_components_evidence(destination, {"real_model_qualified": value})
                self.assertFalse(receipt.exists())
            with self.assertRaises(RuntimeError):
                fixture.write_components_evidence(destination, {})
            self.assertFalse(receipt.exists())

    @mock.patch.object(fixture.subprocess, "run", side_effect=AssertionError("inert contract started subprocess"))
    def test_ready_requires_actual_public_raw_success(self, _run):
        fixture.pi_raw_ready(self.ready())
        for key, value in (("command", "add"), ("readiness", "needs_action"), ("result", "failure"),
                           ("next_actions", [{"code": "verify_native"}]), ("schema_version", 2), ("schema_version", True)):
            with self.subTest(key=key):
                response = self.ready()
                response[key] = value
                with self.assertRaises(RuntimeError):
                    fixture.pi_raw_ready(response)

    @mock.patch.object(fixture.subprocess, "run", side_effect=AssertionError("inert contract started subprocess"))
    def test_exact_auto_project_and_user_origins(self, _run):
        for scope in ("project", "user"):
            with self.subTest(scope=scope):
                receipt, skill, base = self.inventory(scope)
                self.assertEqual(len(fixture.pi_raw_inventory(receipt, skill, scope, base)), 1)
                for field, wrong in (("path", "/foreign/SKILL.md"), ("scope", "temporary"), ("source", "cli"),
                                     ("origin", "package"), ("baseDir", "/foreign")):
                    altered = copy.deepcopy(receipt)
                    altered["response"]["data"]["commands"][0]["sourceInfo"][field] = wrong
                    with self.subTest(field=field), self.assertRaises(RuntimeError):
                        fixture.pi_raw_inventory(altered, skill, scope, base)

    def test_native_closure_and_absence_are_required(self):
        receipt, skill, base = self.inventory()
        for field in ("passed", "closure_proved"):
            altered = copy.deepcopy(receipt)
            altered[field] = False
            with self.subTest(field=field), self.assertRaises(RuntimeError):
                fixture.pi_raw_inventory(altered, skill, "project", base)
        with self.assertRaises(RuntimeError):
            fixture.pi_raw_inventory(receipt, None, "project", base)
        receipt["response"]["data"]["commands"] = []
        fixture.pi_raw_inventory(receipt, None, "project", base)
        with self.assertRaises(RuntimeError):
            fixture.pi_raw_inventory(receipt, skill, "project", base)

    def test_duplicate_selected_rows_are_not_native_proof(self):
        receipt, skill, base = self.inventory()
        rows = receipt["response"]["data"]["commands"]
        rows.append(copy.deepcopy(rows[0]))
        with self.assertRaises(RuntimeError):
            fixture.pi_raw_inventory(receipt, skill, "project", base)

    def test_preservation_snapshot_records_empty_directories_and_modes(self):
        with tempfile.TemporaryDirectory() as root:
            base = Path(root)
            empty = base / "empty"
            empty.mkdir(mode=0o700)
            before = fixture.pi_raw_tree(base)
            self.assertEqual(before["empty"], ("directory", empty.stat().st_mode & 0o7777))
            if os.name != "nt":
                empty.chmod(0o500)
                self.assertNotEqual(before, fixture.pi_raw_tree(base))
                empty.chmod(0o700)
            empty.rmdir()
            self.assertNotEqual(before, fixture.pi_raw_tree(base))

    def test_raw_source_uses_supported_immutable_git_fixture(self):
        self.assertIn(fixture.PI_RAW_COMMIT, fixture.PI_RAW_SOURCE)
        self.assertTrue(fixture.PI_RAW_SOURCE.startswith("https://github.com/"))
        self.assertIn("benchmark-note", fixture.PI_RAW_BODY)
        self.assertIn("references/fixture.txt", fixture.PI_RAW_BODY)

    def test_existing_native_case_and_public_raw_cases_remain_required(self):
        import ast
        source = Path(fixture.__file__).read_text()
        tree = ast.parse(source)
        main = next(node for node in tree.body if isinstance(node, ast.FunctionDef) and node.name == "main")
        calls = [node for node in ast.walk(main) if isinstance(node, ast.Call)]
        self.assertTrue(any(isinstance(node.func, ast.Name) and node.func.id == "pi_raw_skills_case" for node in calls))
        self.assertIn('state["mcp_tools_call_qualified"] = True', source)
        self.assertIn('for scope in ("project", "user")', source)
        self.assertIn('inventories("repeat", True)', source)
        self.assertIn('if repeated != first:', source)
        # The helper cannot silently replace ordinary native startup with an approval override.
        raw = next(node for node in tree.body if isinstance(node, ast.FunctionDef) and node.name == "pi_raw_skills_case")
        literals = [node.value for node in ast.walk(raw) if isinstance(node, ast.Constant) and isinstance(node.value, str)]
        self.assertNotIn("--approve", literals)
        self.assertNotIn("--no-approve", literals)


if __name__ == "__main__":
    unittest.main()

