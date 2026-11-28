"""Guard the narrow source-authorized builtin residual exception."""
import copy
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


if __name__ == "__main__":
    unittest.main()
