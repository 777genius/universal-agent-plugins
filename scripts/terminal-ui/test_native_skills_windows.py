"""Inert controls for the real Windows mixed-state console transcript parser."""
import json
from pathlib import Path, PureWindowsPath
from tempfile import TemporaryDirectory
import unittest

import native_skills_windows as w


class WindowsNativeSkillsControls(unittest.TestCase):
    def test_decline_snapshot_binds_the_entire_claude_profile(self):
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            project, other, unrelated = root / "project", root / "project-B", root / "project-C"
            claude, codex = root / "claude", root / "codex"
            for directory in (project / ".claude", other, unrelated, claude, codex):
                directory.mkdir(parents=True)
            foreign_trust = {"hasTrustDialogAccepted": True}
            env = {"CLAUDE_CONFIG_DIR": str(claude), "CODEX_HOME": str(codex)}
            (root / "native-project-baseline.json").write_text(json.dumps({
                "other_project": str(other), "foreign_trust": foreign_trust, "codex_config": "fixture = true"
            }), encoding="utf-8")
            (codex / "config.toml").write_text("fixture = true", encoding="utf-8")
            (project / ".claude/settings.json").write_text(json.dumps({
                "enabledPlugins": {"foreign-project-fixture@skills-dir": False}
            }), encoding="utf-8")
            profile = claude / ".claude.json"
            initial = {"projects": {other.as_posix(): foreign_trust,
                                    project.as_posix(): {"hasTrustDialogAccepted": False}}}
            profile.write_text(json.dumps(initial), encoding="utf-8")
            before = w.unchanged_before_confirmation(root, project, env, {})
            self.assertRegex(before["claude_profile_sha256"], r"^[0-9a-f]{64}$")

            expanded = {"projects": {**initial["projects"],
                                     unrelated.as_posix(): {"hasTrustDialogAccepted": False}}}
            profile.write_text(json.dumps(expanded), encoding="utf-8")
            after_unrelated_project = w.unchanged_before_confirmation(root, project, env, {})
            self.assertNotEqual(before["claude_profile_sha256"],
                                after_unrelated_project["claude_profile_sha256"])

            global_change = {**initial, "globalPreference": {"telemetry": False}}
            profile.write_text(json.dumps(global_change), encoding="utf-8")
            after_global_change = w.unchanged_before_confirmation(root, project, env, {})
            self.assertNotEqual(before["claude_profile_sha256"],
                                after_global_change["claude_profile_sha256"])

            # Even a formatting-only rewrite is a mutation before consent.
            profile.write_text(json.dumps(initial, indent=2), encoding="utf-8")
            after_rewrite = w.unchanged_before_confirmation(root, project, env, {})
            self.assertNotEqual(before["claude_profile_sha256"],
                                after_rewrite["claude_profile_sha256"])
            profile.write_text(json.dumps(initial), encoding="utf-8")
            settings = project / ".claude/settings.json"
            w.require_unchanged_snapshot(before, w.unchanged_before_confirmation(root, project, env, {}))
            settings.write_text(json.dumps(json.loads(settings.read_text(encoding="utf-8")), indent=2), encoding="utf-8")
            after_settings = w.unchanged_before_confirmation(root, project, env, {})
            self.assertNotEqual(before["claude_project_settings_sha256"], after_settings["claude_project_settings_sha256"])
            with self.assertRaises(AssertionError):
                w.require_unchanged_snapshot(before, after_settings)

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
        docx = "skill-f593ff07a4b4c3733b89452d349834f5c6d4357e157f5-0123456789ab"
        frontend = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe4405-abcdef012345"
        quoted = json.dumps(str(project))
        warning = (f"Warning: Installation may trust the selected project {quoted} in Claude Code. "
                   "This preference remains after removal.")
        good = (rf"install docx → Claude Code (C:\fixture\project\.claude\skills\{docx})" "\n"
                rf"install frontend-design → Claude Code (C:\fixture\project\.claude\skills\{frontend})" "\n"
                + warning)
        expected = {
            "docx": (project / ".claude/skills" / docx).as_posix(),
            "frontend-design": (project / ".claude/skills" / frontend).as_posix(),
        }
        self.assertEqual(w.verify_review(good, project), expected)
        # Replay the observed ConPTY last-cell repaint inside a quoted escape.
        boundary = good.index(r"\\fixture", good.index("Warning:")) + 1
        wrapped = good[:boundary] + "\r\n\x1b[29;100H" + good[boundary-1:]
        self.assertEqual(w.verify_review(w.visible(wrapped.encode()), project), expected)
        for bad in (good.replace(docx, "docx"), good.replace(docx, frontend),
                    good.replace("0123456789ab", "0123456789abc"),
                    good.replace(r"project\.claude", r"project-other\.claude"),
                    good.replace("This preference remains after removal.", ""),
                    good.replace(docx, "unrelated"),
                    good.replace(r".claude\skills", r".claude\other"),
                    good.splitlines()[0] + "\n" + good,
                    good + "\n" + good.splitlines()[0].replace(r"project\.claude", r"project-other\.claude"),
                    good + "\n" + good.splitlines()[0].replace("docx", "unrelated"),
                    good.replace(r'project" in Claude Code.', r'project-other" in Claude Code.'),
                    good.replace("in Claude Code.", "in OpenAI Codex."),
                    good + r" install docx → OpenAI Codex (C:\fixture\project\.agents\skills\docx)",
                    good.replace(quoted, '"' + str(project) + '"'),
                    good.replace(quoted, json.dumps(str(project).replace("fixture", "fix ture"))),
                    good + "\n" + warning):
            with self.subTest(text=bad), self.assertRaises(AssertionError):
                w.verify_review(bad, project)

    def test_wrapped_target_prompt_preserves_content(self):
        raw = b"Choose one or more by number or id, comma-separated [Enter keeps defaults]: Use all/none, or q to ca\r\n\x1b[29;100Hancel.\r\n>\x1b[1C"
        self.assertRegex(w.clean(raw), w.TARGET_PROMPT)
        self.assertIn("Use all/none, or q to cancel.", w.visible(raw))
        self.assertEqual(w.visible(b"prefix-\r\n\x1b[29;100H-suffix"), "prefix-suffix")
        self.assertEqual(w.visible(b"prefix-\r\n-suffix"), "prefix-\r\n-suffix")
        self.assertNotRegex(w.clean(b"not a prompt >"), w.TARGET_PROMPT)

    def test_decline_rejects_progress_after_console_rendering(self):
        good = b"Installation canceled. No changes applied.\r\n"
        redraw = b"Previous review frame\r\x1b[13A\x1b[J\x1b[?25h"
        w.verified_decline(w.visible(redraw + good).encode())
        for raw in (b"Installing selected Skills\r\n" + good,
                    "Claude Code ● 0/2 preparing\r\n".encode() + good,
                    good + "OpenAI Codex ✓ 2/2 installed\r\n".encode()):
            with self.subTest(raw=raw), self.assertRaises(AssertionError):
                w.verified_decline(w.visible(raw).encode())

    def test_success_requires_post_consent_progress_and_final_native_result(self):
        # Actual Windows plain ConPTY output (run 46468536796) has activity
        # rows without the rich "Installing selected Skills" heading.
        first = "  Claude Code  ● 0/2 installing — docx\r\n".encode()
        second = "  Claude Code  ● 1/2 installing — frontend-design\r\n".encode()
        good = (b"Skills installation confirmed.\r\n"
                + "  Claude Code  · 0/2 queued\r\n".encode()
                + first + second
                + ("  Claude Code  ✓ 2/2 installed\r\n"
                   "Skills installation succeeded\r\nClaude Code\r\n"
                   "  ✓ docx — installed\r\n  ✓ frontend-design — installed\r\n"
                   "Skills installation verified.\r\n").encode())
        w.verify_success(good)
        for bad in (good.replace(first, b""), good.replace(second, b""),
                    first + good, good + first,
                    good.replace(first, first.replace(b"Claude Code", b"OpenAI Codex")),
                    b"Installing selected Skills\r\n" + good,
                    good.replace(first + second, b"Installing selected Skills\r\n"),
                    good.replace(b"Skills installation confirmed.\r\n", b""),
                    good.replace(b"Skills installation verified.\r\n", b""),
                    good.replace(first, first.replace(b"docx", b"other")),
                    good.replace(b"Claude Code", b"OpenAI Codex")):
            with self.subTest(raw=bad), self.assertRaises(AssertionError):
                w.verify_success(bad)


if __name__ == "__main__":
    unittest.main()
