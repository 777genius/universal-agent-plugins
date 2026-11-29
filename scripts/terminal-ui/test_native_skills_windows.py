"""Inert controls for the real Windows mixed-state console transcript parser."""
from pathlib import PureWindowsPath
import unittest

import native_skills_windows as w


class WindowsNativeSkillsControls(unittest.TestCase):
    def test_catalog_selection_requires_unique_exact_path_and_marker(self):
        good = "  3. [ ] docx (skills/docx)\r\n"
        self.assertEqual(w.skill_number(good, "docx", False), "3")
        self.assertEqual(w.skill_number(good.replace("[ ]", "[x]"), "docx", True), "3")
        for bad in ("", good + good, good.replace("skills/docx", "other/docx"),
                    good.replace("[ ]", "[x]")):
            with self.subTest(text=bad), self.assertRaises(AssertionError):
                w.skill_number(bad, "docx", False)

    def test_agent_selection_requires_both_defaults_and_no_other_target(self):
        good = ("  1. [*] Claude Code (claude) (project) - C:/fixture/.claude/skills\r\n"
                "  2. [*] OpenAI Codex (codex) (project) - C:/fixture/.agents/skills\r\n")
        self.assertEqual(w.target_numbers(good), {"claude": "1", "codex": "2"})
        for bad in (good + "  3. [*] Cursor (cursor) (project)\n",
                    good + "  3. [*] Malformed target\n", good.splitlines()[0],
                    good.replace("2.", "1."), good.replace("[*]", "[ ]")):
            with self.subTest(text=bad), self.assertRaises(AssertionError):
                w.target_numbers(bad)

    def test_review_requires_exact_selected_project_and_persistent_trust(self):
        project = PureWindowsPath(r"C:\fixture\project")
        good = (r"install docx → Claude Code (C:\fixture\project\.claude\skills\docx)" "\n"
                r"install frontend-design → Claude Code (C:\fixture\project\.claude\skills\frontend-design)" "\n"
                r'Warning: Installation may trust the selected project "C:\fixture\project" in Claude Code. '
                "This preference remains after removal.")
        w.verify_review(good, project)
        for bad in (good.replace(r"project\.claude", r"project-other\.claude"),
                    good.replace("This preference remains after removal.", ""),
                    good + r" install docx → OpenAI Codex (C:\fixture\project\.agents\skills\docx)"):
            with self.subTest(text=bad), self.assertRaises(AssertionError):
                w.verify_review(bad, project)

    def test_success_requires_post_consent_progress_and_final_native_result(self):
        good = ("Skills installation confirmed.\r\nInstalling selected Skills…\r\n"
                "Skills installation succeeded\r\nClaude Code\r\n"
                "  ✓ docx — installed\r\n  ✓ frontend-design — installed\r\n"
                "Skills installation verified.\r\n").encode()
        w.verify_success(good)
        for bad in (good.replace(b"Installing selected Skills", b"Missing activity"),
                    b"Installing selected Skills\r\n" + good,
                    good.replace(b"Skills installation confirmed.\r\n", b""),
                    good.replace(b"Claude Code", b"OpenAI Codex")):
            with self.subTest(raw=bad), self.assertRaises(AssertionError):
                w.verify_success(bad)


if __name__ == "__main__":
    unittest.main()
