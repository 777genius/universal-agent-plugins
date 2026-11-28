"""Guard the narrow source-authorized builtin residual exception."""
import copy
import json
from pathlib import Path
import unittest

import enterprise_full30_evidence as audit

NAME = "skill-creator/scripts/generate_openai_yaml.py"
PATH = ".codex/skills/.system/" + NAME
SHA = "816df12072d74faf924d802a6599a139997e1441e90bfe4869ec304f2e5e2851"
PINS = {"SYSTEM_SKILL_FILES": {NAME: (6669, SHA)}}


def retained_row():
    return {"native_residuals": [PATH], "post_removal_leftovers": [],
            "codex_system_skill_retention": {
                "status": "verified-unchanged-pinned-system-files-at-checkpoint",
                "native_version": "0.153.4", "residuals": {PATH: SHA},
                "atomic_snapshot_claimed": False, "writer_closure_claimed": False}}


class PinnedBuiltinResidualTests(unittest.TestCase):
    def test_exact_unchanged_pinned_builtin_is_recognized_without_rewriting_evidence(self):
        row = retained_row()
        before = copy.deepcopy(row)
        self.assertTrue(audit.codex_system_retention(row, PINS))
        self.assertEqual(row, before)

    def test_foreign_modified_or_unproven_residual_is_refused(self):
        cases = {
            "missing-proof": lambda row: row.pop("codex_system_skill_retention"),
            "foreign-path": lambda row: row["native_residuals"].append(".codex/plugins/foreign/file"),
            "traversal": lambda row: row["native_residuals"].append(".codex/skills/.system/../foreign"),
            "duplicate": lambda row: row["native_residuals"].append(PATH),
            "modified-hash": lambda row: row["codex_system_skill_retention"]["residuals"].update({PATH: "0" * 64}),
            "missing-hash": lambda row: row["codex_system_skill_retention"]["residuals"].clear(),
            "extra-proof-path": lambda row: row["codex_system_skill_retention"]["residuals"].update({"foreign": SHA}),
            "wrong-version": lambda row: row["codex_system_skill_retention"].update(native_version="0.162.0"),
            "unverified": lambda row: row["codex_system_skill_retention"].update(status="observed"),
            "atomic-claim": lambda row: row["codex_system_skill_retention"].update(atomic_snapshot_claimed=True),
            "writer-claim": lambda row: row["codex_system_skill_retention"].update(writer_closure_claimed=True),
            "plugin-leftover": lambda row: row["post_removal_leftovers"].append("owned-plugin"),
        }
        for name, change in cases.items():
            with self.subTest(name=name):
                row = retained_row()
                change(row)
                self.assertFalse(audit.codex_system_retention(row, PINS))


class CompleteObservationTests(unittest.TestCase):
    def test_custody_reference_requires_both_observations(self):
        fixture = json.loads((Path(__file__).parent / "testdata/enterprise-evidence/windsurf-custody-reference.json").read_text())
        source, identity, index = fixture["source"], fixture["identity"], fixture["index"]
        row = fixture["row"]
        constants = {"ACTIVE_SLOTS": {index: identity},
                     "CASES": {source: row["windsurf_global_native_proof"]["independent_source_pin"]}}
        self.assertEqual(audit.native_reference(row, source, identity, index, constants)["installation_id"],
                         row["matched_installation_ids"][0])
        # Convert one valid cache-change observation into an unchanged frame.
        # Remove its joined cache event so this exercises the unchanged branch.
        row = copy.deepcopy(row)
        proof = row["windsurf_global_native_proof"]
        stable = proof["observations"][0]
        stable["custody"].update(unchanged=True, native_cache_only=False,
                                 after=copy.deepcopy(stable["custody"]["before"]))
        proof["native_cache_evidence"] = [event for event in proof["native_cache_evidence"]
                                          if event["phase"] != stable["phase"]]
        proof["cache_exception_granted"] = bool(proof["native_cache_evidence"])
        audit.native_reference(row, source, identity, index, constants)
        for missing in (("before",), ("after",), ("before", "after")):
            with self.subTest(missing=missing):
                changed = copy.deepcopy(row)
                observation = next(o for o in changed["windsurf_global_native_proof"]["observations"]
                                   if o["custody"]["unchanged"] is True)
                for key in missing:
                    observation["custody"].pop(key)
                with self.assertRaises(ValueError):
                    audit.native_reference(changed, source, identity, index, constants)

    def test_owned_plugin_leftover_is_refused_even_with_no_native_residual(self):
        command = {"exit_code": 0, "timeout": False, "stdout_tail": "", "stderr_tail": ""}
        row = {"status": "passed", "source": "fixture", "native_residuals": [],
               "post_removal_leftovers": [], "matched_installation_ids": ["owned"],
               "repeat_installation_ids": ["owned"], "native_uninstall": {
                   "completed": True, "native_plugin_absent": True, "native_marketplace_absent": True,
                   "plugin_remove": command, "marketplace_remove": command},
               "codex_plugin_sqlite_proof": {"native_version": "0.153.4",
                   "runtime_root": "home/.local/state/codex-sqlite", "runtime_semantics_unchanged": True,
                   "runtime_baseline": {}, "observations": [
                       {"phase": phase, "runtime_files_fully_read": {}} for phase in
                       ["before-install"] + ["after-public-command"] * 4
                       + ["after-native-uninstall"] + ["after-public-command"] * 2]}}
        row.update({key: True for key in ("listed_identity", "repeat_verified", "repeat_lock_unchanged",
                                         "removal_verified", "post_list_schema_valid", "repeat_native_unchanged")})
        row.update({key: command for key in ("install", "list", "repeat_add", "repeat_list", "cleanup", "post_remove_list")})
        report = {"client_version": {"status": "reported", "value": "codex-cli 0.153.4", "exit_code": 0},
                  "passed": 30, "verified_negative_coverage": 0,
                  "results": [copy.deepcopy(row) for _ in range(30)]}
        self.assertEqual(audit.codex_report(report, {"signed_release_pins": {}}, "plugin")["native_pass"], 30)
        report["results"][0]["post_removal_leftovers"] = ["owned-plugin"]
        with self.assertRaises(ValueError):
            audit.codex_report(report, {"signed_release_pins": {}}, "plugin")


if __name__ == "__main__":
    unittest.main()
