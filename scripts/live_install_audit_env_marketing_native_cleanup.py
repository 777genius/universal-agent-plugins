"""Marketing Kit native cleanup, receipt isolation and foreign-profile contracts."""
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch


class MarketingNativeCleanupContracts:
    """Mixin collected only through the historical environment TestCase."""

    def test_marketing_kit_user_remove_rejects_active_native_residuals(self):
        # An empty CLI list alone cannot prove native client removal.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            home = case / "home"
            native = home / ".copilot"
            native.mkdir(parents=True)
            settings = native / "settings.json"
            check = runner["check_removed_native_components"]
            for identity in ("marketing-kit", "notion", "hubspot-crm",
                             "playwright-bridge", "playwright"):
                settings.write_text(
                    '{"enabledPlugins":{"' + identity +
                    '@agentplugins-aaaaaaaaaaaa":true}}', encoding="utf-8")
                with self.subTest(identity=identity), self.assertRaisesRegex(
                        AssertionError, "native Marketing Kit remnants"):
                    check("copilot", home, case, "User remove")
            settings.write_text('{"enabledPlugins":{"other@foreign":true}}',
                                encoding="utf-8")
            check("copilot", home, case, "User remove")
            # Project cleanup must cover native configuration under both
            # Project and HOME, without conflating their separate roots.
            project = case / "project"
            native_project = project / ".copilot"
            native_project.mkdir(parents=True)
            project_settings = native_project / "settings.json"
            project_settings.write_text(
                '{"enabledPlugins":{"marketing-kit@agentplugins-aaaaaaaaaaaa":true}}',
                encoding="utf-8")
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", project, case, "Project remove")
            project_settings.write_text('{"enabledPlugins":{"other@foreign":true}}',
                                        encoding="utf-8")
            check("copilot", project, case, "Project remove")
            # Checking Project does not silently cover HOME; caller must do both.
            settings.write_text(
                '{"enabledPlugins":{"marketing-kit@agentplugins-aaaaaaaaaaaa":true}}',
                encoding="utf-8")
            check("copilot", project, case, "Project remove")
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", home, case, "Project native HOME remove")
            settings.unlink()
            native.rmdir()
            try:
                native.symlink_to(case / "untrusted", target_is_directory=True)
            except (OSError, NotImplementedError):
                return
            with self.assertRaisesRegex(AssertionError, "unsafe native client root"):
                check("copilot", home, case, "User remove")

    def test_marketing_kit_removed_native_root_rejects_file_ancestors(self):
        # A non-directory native root or intermediate path cannot prove removal.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            home = case / "home"
            home.mkdir()
            for unsafe in (home / ".copilot", home / ".config",
                           home / ".config" / "copilot"):
                unsafe.parent.mkdir(parents=True, exist_ok=True)
                unsafe.write_text("occupied", encoding="utf-8")
                with self.subTest(unsafe=unsafe), self.assertRaisesRegex(
                        AssertionError, "invalid native client root"):
                    check("copilot", home, case, "remove")
                unsafe.unlink()
            check("copilot", home, case, "remove")

    def test_marketing_kit_native_cleanup_refuses_in_sandbox_profile_aliases(self):
        # Reuse the shared path_inside_case guard: it must reject symlinks
        # even when they resolve to another profile *inside* the sandbox.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            a = case / "A"
            a.mkdir()
            (a / "home").mkdir()
            b = case / "B"
            b.mkdir()
            alias = b / "home"
            try:
                alias.symlink_to(a / "home", target_is_directory=True)
            except (OSError, NotImplementedError) as error:
                self.skipTest(f"host cannot create directory symlinks: {error}")
            self.assertTrue(alias.is_dir())  # Symlink resolves within sandbox.
            with self.assertRaisesRegex(AssertionError, "native HOME left disposable case"):
                check("copilot", alias, case, "remove B")
            alias.unlink()
            b.rmdir()
            b.symlink_to(a, target_is_directory=True)
            with self.assertRaisesRegex(AssertionError, "native HOME left disposable case"):
                check("copilot", b / "home", case, "remove B")
            b.unlink()
            b.mkdir()
            (b / "home").mkdir()
            check("copilot", b / "home", case, "remove B")

    def test_marketing_kit_user_and_project_foreign_skills_are_pinned(self):
        # Protect real native User Skills independently of Project Skills;
        # Codex, OpenCode, Cursor, Gemini and Copilot also discover compatibility Skills.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        # These expected paths are independent of the harness root selector:
        # otherwise the test could replicate an incorrect native mapping.
        for target, project_root, user_roots in (
                ("claude", ".claude/skills", (".claude/skills",)),
                ("copilot", ".github/skills", (".copilot/skills", ".agents/skills")),
                ("codex", ".agents/skills", (".codex/skills", ".agents/skills")),
                ("opencode", ".opencode/skills",
                 (".config/opencode/skills", ".agents/skills", ".claude/skills")),
                ("cursor", ".cursor/skills",
                 (".cursor/skills", ".agents/skills", ".claude/skills",
                  ".codex/skills")),
                ("gemini", ".gemini/skills",
                 (".gemini/skills", ".agents/skills"))):
            with self.subTest(target=target), TemporaryDirectory() as temporary:
                case = Path(temporary).resolve()
                env, project, _, _, entries = runner["run_case"](
                    "agentplugins", target, case, "A")
                name = "unmanaged-uap-foreign-skill"
                expected_skills = {
                    project / project_root / name / "SKILL.md",
                    *(Path(env["HOME"]) / root / name / "SKILL.md"
                      for root in user_roots),
                }
                compatible_project = {
                    "opencode": (".agents/skills", ".claude/skills"),
                    "cursor": (".agents/skills", ".claude/skills", ".codex/skills"),
                    "gemini": (".agents/skills",),
                    "copilot": (".agents/skills", ".claude/skills"),
                }
                expected_skills.update({
                    project / root / name / "SKILL.md"
                    for root in compatible_project.get(target, ())
                })
                skills = [(path, content) for path, content in entries
                          if path.name == "SKILL.md"]
                self.assertEqual({path for path, _ in skills}, expected_skills)
                references = [(path, content) for path, content in entries
                              if path.name == "unmanaged-context.md"]
                self.assertEqual(
                    {path for path, _ in references},
                    {skill.parent / "references" / "unmanaged-context.md"
                     for skill in expected_skills})
                pinned = runner["pin_foreign"](entries, case)
                runner["check_foreign"](pinned, case)
                for skill, original in skills:
                    with self.subTest(skill=str(skill)):
                        original_stat = skill.stat()
                        skill.write_text(original + "rewritten\n", encoding="utf-8")
                        with self.assertRaisesRegex(AssertionError, "foreign content modified"):
                            runner["check_foreign"](pinned, case)
                        skill.write_text(original, encoding="utf-8")
                        os.utime(skill, ns=(original_stat.st_atime_ns,
                                            original_stat.st_mtime_ns))
                        runner["check_foreign"](pinned, case)
                        injected = skill.parent / "unexpected-native-file.txt"
                        injected.write_text("unexpected", encoding="utf-8")
                        try:
                            with self.assertRaisesRegex(
                                    AssertionError, "foreign content modified"):
                                runner["check_foreign"](pinned, case)
                        finally:
                            injected.unlink()
                        runner["check_foreign"](pinned, case)
                for reference, original in references:
                    with self.subTest(reference=str(reference)):
                        original_stat = reference.stat()
                        reference.write_text("tampered\n", encoding="utf-8")
                        with self.assertRaisesRegex(
                                AssertionError, "foreign content modified"):
                            runner["check_foreign"](pinned, case)
                        reference.write_text(original, encoding="utf-8")
                        os.utime(reference, ns=(original_stat.st_atime_ns,
                                                original_stat.st_mtime_ns))
                        runner["check_foreign"](pinned, case)
                        injected = reference.parent / "unmanaged-extra.md"
                        injected.write_text("unexpected\n", encoding="utf-8")
                        try:
                            with self.assertRaisesRegex(
                                    AssertionError, "foreign content modified"):
                                runner["check_foreign"](pinned, case)
                        finally:
                            injected.unlink()
                        runner["check_foreign"](pinned, case)

    def test_marketing_kit_opencode_compat_skills_must_be_removed(self):
        # Official OpenCode discovery includes .agents/.claude Skills in
        # both scopes; empty owned native directories must not be a false PASS.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            for scope in ("home", "project"):
                base = case / scope
                base.mkdir()
                for compatible in (".agents", ".claude"):
                    with self.subTest(scope=scope, compatible=compatible):
                        skills = base / compatible / "skills"
                        foreign = skills / "unmanaged-uap-foreign-skill"
                        foreign.mkdir(parents=True)
                        (foreign / "SKILL.md").write_text(
                            "---\nname: unmanaged-uap-foreign-skill\n"
                            "description: keep unchanged\n---\n", encoding="utf-8")
                        check("opencode", base, case, "remove")
                        for owned_name in ("marketing-kit",
                                           "playwright@agentplugins-aaaaaaaaaaaa"):
                            owned = skills / owned_name
                            owned.mkdir()
                            with self.assertRaisesRegex(
                                    AssertionError, "native Marketing Kit remnants"):
                                check("opencode", base, case, "remove")
                            owned.rmdir()
                        check("opencode", base, case, "remove")

    def test_marketing_kit_cursor_compat_skills_must_be_removed(self):
        # Cursor documents .agents/.claude/.codex compatibility Skills in
        # User and Project scopes, not only the primary .cursor/skills tree.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            for scope in ("home", "project"):
                base = case / scope
                base.mkdir()
                for compatible in (".agents", ".claude", ".codex"):
                    with self.subTest(scope=scope, compatible=compatible):
                        skills = base / compatible / "skills"
                        foreign = skills / "unmanaged-uap-foreign-skill"
                        foreign.mkdir(parents=True)
                        (foreign / "SKILL.md").write_text(
                            "---\nname: unmanaged-uap-foreign-skill\n"
                            "description: keep unchanged\n---\n", encoding="utf-8")
                        check("cursor", base, case, "remove")
                        owned = skills / "marketing-kit"
                        owned.mkdir()
                        with self.assertRaisesRegex(
                                AssertionError, "native Marketing Kit remnants"):
                            check("cursor", base, case, "remove")
                        owned.rmdir()
                        check("cursor", base, case, "remove")

    def test_marketing_kit_gemini_alias_skill_cleanup(self):
        # Gemini's documented native .agents/skills alias is discovered
        # independently in User and Project scope.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            for scope in ("home", "project"):
                base = case / scope
                base.mkdir()
                skills = base / ".agents" / "skills"
                foreign = skills / "unmanaged-uap-foreign-skill"
                foreign.mkdir(parents=True)
                (foreign / "SKILL.md").write_text(
                    "---\nname: unmanaged-uap-foreign-skill\n"
                    "description: keep unchanged\n---\n", encoding="utf-8")
                check("gemini", base, case, "remove")
                owned = skills / "marketing-kit"
                owned.mkdir()
                with self.subTest(scope=scope), self.assertRaisesRegex(
                        AssertionError, "native Marketing Kit remnants"):
                    check("gemini", base, case, "remove")
                owned.rmdir()
                check("gemini", base, case, "remove")

    def test_marketing_kit_copilot_project_skill_removal_scans_github_root(self):
        # Copilot Project Skills live in .github/skills, outside MCP config roots.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            owned = project / ".github" / "skills" / "marketing-kit"
            other = project / ".github" / "skills" / "foreign-skill"
            owned.mkdir(parents=True)
            other.mkdir()
            (other / "SKILL.md").write_text("name: foreign-skill\n", encoding="utf-8")
            file = owned / "SKILL.md"
            file.write_text("name: marketing-kit\n", encoding="utf-8")
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", project, case, "Project remove")
            file.unlink()
            # Empty named Skill directories are absent from audit.snapshot()
            # yet remain native residue after a claimed successful remove.
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", project, case, "Project remove")
            owned.rmdir()
            owned_with_receipt = owned.parent / "marketing-kit@agentplugins-aaaaaaaaaaaa"
            owned_with_receipt.mkdir()
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", project, case, "Project remove")
            owned_with_receipt.rmdir()
            # Removing owned Skills must not require deleting a foreign Skill.
            check("copilot", project, case, "Project remove", project_scope=True)
            for compatible in (".agents", ".claude"):
                with self.subTest(compatible=compatible):
                    skill_root = project / compatible / "skills"
                    other_skill = skill_root / "foreign-skill"
                    other_skill.mkdir(parents=True)
                    (other_skill / "SKILL.md").write_text(
                        "---\nname: foreign-skill\ndescription: preserve\n---\n",
                        encoding="utf-8")
                    check("copilot", project, case, "Project remove", project_scope=True)
                    owned_skill = skill_root / "marketing-kit"
                    owned_skill.mkdir()
                    with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                        check("copilot", project, case, "Project remove", project_scope=True)
                    owned_skill.rmdir()
                    check("copilot", project, case, "Project remove", project_scope=True)

    def test_marketing_kit_copilot_project_mcp_cleanup_checks_both_locations(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            (project / ".github").mkdir(parents=True)
            paths = [project / name for name in (".github/mcp.json", ".mcp.json")]
            # Foreign members may refer to a closure alias in their own values;
            # server member identity, rather than whole-file text, is decisive.
            foreign = {"mcpServers": {"foreign-neighbor": {
                "command": "notion", "args": ["playwright", "marketing-kit"]}}}
            original = json.dumps(foreign).encode()
            for path in paths:
                path.write_bytes(original)
            check("copilot", project, case, "remove", project_scope=True)
            for path in paths:
                for alias in ("notion", "playwright", "playwright-bridge",
                              "playwright@agentplugins-aaaaaaaaaaaa"):
                    with self.subTest(path=path.name, alias=alias):
                        changed = {"mcpServers": {**foreign["mcpServers"], alias: {"command": "probe"}}}
                        path.write_text(json.dumps(changed))
                        with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                            check("copilot", project, case, "remove", project_scope=True)
                        path.write_bytes(original)
                        check("copilot", project, case, "remove", project_scope=True)
                        self.assertTrue(all(item.read_bytes() == original for item in paths))
            for path in paths:
                for clean in ({}, {"mcpServers": {}}):
                    path.write_text(json.dumps(clean))
                    check("copilot", project, case, "remove", project_scope=True)
                path.unlink()
            check("copilot", project, case, "remove", project_scope=True)

    def test_marketing_kit_copilot_project_mcp_cleanup_rejects_malformed_config(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            (project / ".github").mkdir(parents=True)
            for relative in (".github/mcp.json", ".mcp.json"):
                path = project / relative
                for body in ('invalid', '[]', '{"mcpServers":[]}',
                             '{"notion":{}}', '{"mcpServers":{"foreign":null}}',
                             '{"mcpServers":{"foreign":{"value":NaN}}}',
                             '{"mcpServers":{"notion":{},"notion":{}}}',
                             '{"mcpServers":{"notion":{}},"mcpServers":{}}',
                             '{"mcpServers":{}} trailing'):
                    with self.subTest(relative=relative, body=body):
                        path.write_text(body)
                        with self.assertRaisesRegex(AssertionError, "malformed Copilot Project MCP"):
                            runner["check_removed_native_components"](
                                "copilot", project, case, "remove", project_scope=True)
                path.unlink()

    def test_marketing_kit_copilot_project_mcp_cleanup_rejects_unsafe_paths(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        for relative in (".github/mcp.json", ".mcp.json"):
            with self.subTest(relative=relative), TemporaryDirectory() as temporary:
                case = Path(temporary).resolve()
                project, outside = case / "project", case / "outside"
                (project / ".github").mkdir(parents=True)
                outside.mkdir()
                external = outside / "foreign.json"
                original = b'{"mcpServers":{"foreign":{}}}'
                external.write_bytes(original)
                path = project / relative
                try:
                    path.symlink_to(external)
                except (OSError, NotImplementedError) as error:
                    self.skipTest(f"host cannot create symlinks: {error}")
                with self.assertRaisesRegex(AssertionError, "unsafe Copilot Project MCP"):
                    runner["check_removed_native_components"](
                        "copilot", project, case, "remove", project_scope=True)
                self.assertEqual(external.read_bytes(), original)
                path.unlink()
                path.mkdir()
                with self.assertRaisesRegex(AssertionError, "invalid Copilot Project MCP"):
                    runner["check_removed_native_components"](
                        "copilot", project, case, "remove", project_scope=True)
                path.rmdir()
                if relative.startswith(".github/"):
                    (project / ".github").rmdir()
                    (project / ".github").symlink_to(outside, target_is_directory=True)
                    with self.assertRaisesRegex(AssertionError, "unsafe native client root"):
                        runner["check_removed_native_components"](
                            "copilot", project, case, "remove", project_scope=True)

    def test_marketing_kit_copilot_project_mcp_cleanup_rejects_hardlinks_and_open_swap(self):
        # A native child can substitute the MCP path after lstat; never read a
        # same-inode symlink or shared hardlink outside the disposable profile.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["copilot_project_mcp_residuals"]
        for relative in (".github/mcp.json", ".mcp.json"):
            with self.subTest(relative=relative), TemporaryDirectory() as temporary:
                case = Path(temporary).resolve()
                project = case / "project"
                (project / ".github").mkdir(parents=True)
                path = project / relative
                original = b'{"mcpServers":{"foreign-neighbor":{}}}'
                path.write_bytes(original)
                linked = case / "linked.json"
                try:
                    os.link(path, linked)
                except (OSError, NotImplementedError) as error:
                    self.skipTest(f"hardlinks unavailable: {error}")
                with self.assertRaisesRegex(AssertionError, "invalid Copilot Project MCP"):
                    check(project, {"notion"}, "remove", case)
                linked.unlink()
                probe = case / "symlink-probe"
                try:
                    probe.symlink_to(path)
                except (OSError, NotImplementedError) as error:
                    self.skipTest(f"symlinks unavailable: {error}")
                probe.unlink()
                moved = case / "original.json"
                real_open = os.open
                swapped = False

                def racing_open(candidate, flags, *args, **kwargs):
                    nonlocal swapped
                    if (Path(candidate) == path or (candidate == path.name and kwargs.get("dir_fd") is not None)) and not swapped:
                        swapped = True
                        path.rename(moved)
                        path.symlink_to(moved)
                    return real_open(candidate, flags, *args, **kwargs)

                if os.name == "nt":
                    reader_globals = runner["audit"]["copilot_settings_read"].__globals__
                    descriptor = reader_globals["copilot_settings_windows_descriptor"]
                    def racing_descriptor(candidate, *args):
                        nonlocal swapped
                        swapped = True
                        path.rename(moved)
                        path.symlink_to(moved)
                        return descriptor(candidate, *args)
                    with patch.dict(reader_globals, {"copilot_settings_windows_descriptor": racing_descriptor}):
                        with self.assertRaisesRegex(AssertionError, "(malformed|replaced) Copilot Project MCP"):
                            check(project, {"notion"}, "remove", case)
                else:
                    with patch.object(os, "open", side_effect=racing_open) as patched_open:
                        # Replacing os.open must not disable the rooted dir-fd
                        # branch we are testing; final open is relative to it.
                        with patch.object(os, "supports_dir_fd", os.supports_dir_fd | {patched_open}):
                            with self.assertRaisesRegex(AssertionError, "(malformed|replaced) Copilot Project MCP"):
                                check(project, {"notion"}, "remove", case)
                self.assertTrue(swapped)
                self.assertTrue(path.is_symlink())
                self.assertEqual(moved.read_bytes(), original)

    def test_marketing_kit_copilot_project_mcp_windows_race_seam_binds_actual_reader_globals(self):
        # Portable binding proof only; actual Win32 handle calls remain CI's job.
        import stat
        from runpy import run_path
        from types import SimpleNamespace
        runner = run_path(str(Path(__file__).resolve().parent / "marketing-kit-project-release-e2e.py"))
        reader_globals = runner["audit"]["copilot_settings_read"].__globals__
        called = []
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            path = project / ".github/mcp.json"
            path.parent.mkdir(parents=True)
            path.write_text('{"mcpServers":{}}')
            def descriptor(candidate, initial, expected):
                called.append(candidate)
                self.assertEqual(candidate, path)
                self.assertEqual(expected, path)
                self.assertTrue(stat.S_ISREG(initial.st_mode))
                raise OSError("mock held-handle refusal")
            native_os = SimpleNamespace(**{**vars(os), "name": "nt", "supports_dir_fd": set()})
            with patch.dict(reader_globals, {"os": native_os,
                    "copilot_settings_windows_descriptor": descriptor}):
                with self.assertRaisesRegex(AssertionError, "malformed Copilot Project MCP"):
                    runner["copilot_project_mcp_residuals"](project, {"notion"}, "remove", case)
            self.assertEqual(called, [path])

    def test_marketing_kit_copilot_project_mcp_ancestor_swap_never_reads_foreign_bytes(self):
        from runpy import run_path
        runner = run_path(str(Path(__file__).resolve().parent / "marketing-kit-project-release-e2e.py"))
        check = runner["copilot_project_mcp_residuals"]
        for ancestor in (".github", "project"):
            with self.subTest(ancestor=ancestor), TemporaryDirectory() as temporary:
                base = Path(temporary).resolve()
                case = base / "case"
                case.mkdir()
                project = case / "project"
                (project / ".github").mkdir(parents=True)
                path = project / ".github/mcp.json"
                path.write_text('{"mcpServers":{}}')
                foreign = base / "foreign"
                (foreign / ".github").mkdir(parents=True)
                foreign_path = foreign / ".github/mcp.json"
                foreign_path.write_text('{"mcpServers":{"private-foreign":{}}}')
                foreign_inode = (foreign_path.stat().st_dev, foreign_path.stat().st_ino)
                redirected = project if ancestor == "project" else project / ".github"
                destination = foreign if ancestor == "project" else foreign / ".github"
                moved = case / "moved-owned"
                original_guard = runner["audit"]["path_inside_case"]
                original_fdopen = os.fdopen
                swapped, foreign_reads = [], []
                def racing_guard(candidate, root):
                    allowed = original_guard(candidate, root)
                    if candidate == path and not swapped:
                        self.assertTrue(allowed)
                        redirected.rename(moved)
                        try:
                            redirected.symlink_to(destination, target_is_directory=True)
                        except (OSError, NotImplementedError) as error:
                            self.skipTest(f"symlinks unavailable: {error}")
                        swapped.append(True)
                    return allowed
                def checked_fdopen(descriptor, *args, **kwargs):
                    current = os.fstat(descriptor)
                    if (current.st_dev, current.st_ino) == foreign_inode:
                        foreign_reads.append(True)
                        raise AssertionError("attempted foreign read")
                    return original_fdopen(descriptor, *args, **kwargs)
                with patch.dict(runner["audit"], {"path_inside_case": racing_guard}), \
                        patch.object(os, "fdopen", side_effect=checked_fdopen):
                    with self.assertRaisesRegex(AssertionError, "malformed Copilot Project MCP"):
                        check(project, {"notion"}, "remove", case)
                self.assertEqual(swapped, [True])
                self.assertEqual(foreign_reads, [])

    def test_marketing_kit_copilot_project_mcp_observed_then_disappeared_is_not_absence(self):
        from runpy import run_path
        runner = run_path(str(Path(__file__).resolve().parent / "marketing-kit-project-release-e2e.py"))
        check = runner["copilot_project_mcp_residuals"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            project.mkdir()
            self.assertEqual(check(project, {"notion"}, "remove", case), set())
            path = project / ".mcp.json"
            path.write_text('{"mcpServers":{}}')
            def disappear(*_):
                path.unlink()
                return None, "absent"
            with patch.dict(runner["audit"], {"copilot_settings_read": disappear}):
                with self.assertRaisesRegex(AssertionError, "malformed Copilot Project MCP"):
                    check(project, {"notion"}, "remove", case)

    def test_marketing_kit_copilot_personal_agents_skill_cleanup(self):
        # GitHub's Copilot CLI documents ~/.agents/skills as a personal root.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_removed_native_components"]
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            home = case / "home"
            skills = home / ".agents" / "skills"
            other = skills / "foreign-skill"
            other.mkdir(parents=True)
            (other / "SKILL.md").write_text(
                "---\nname: foreign-skill\ndescription: preserve\n---\n",
                encoding="utf-8")
            check("copilot", home, case, "User remove")
            owned = skills / "marketing-kit"
            owned.mkdir()
            with self.assertRaisesRegex(AssertionError, "native Marketing Kit remnants"):
                check("copilot", home, case, "User remove")
            owned.rmdir()
            check("copilot", home, case, "User remove")

    def test_marketing_kit_codex_attestation_requires_native_uninstall_proof(self):
        # A signed Project/User binding is not proof of native uninstallation.
        # Only the existing pinned native removal plus fresh absence grants the flag.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            case = Path(temporary) / "A"
            home, project = case / "home", case / "project"
            home.mkdir(parents=True)
            project.mkdir()
            env = {"HOME": str(home), "CODEX_HOME": str(home / ".codex")}
            check = runner["codex_user_native_remove_attestation"]
            calls = []

            def native_uninstall(identity, native_home, native_root, native_env, cwd):
                calls.append((identity, native_home, native_root, cwd))
                return {"completed": False, "reason": "native plugin still registered"}

            with patch.dict(runner["audit"], {
                    "uninstall_native_codex_plugin": native_uninstall}):
                with self.assertRaisesRegex(AssertionError, "native plugin still registered"):
                    check(env, project)
            self.assertEqual(calls, [("hubspot-crm", home, case, project)])

            # A merely truthy field cannot authorize a security attestation.
            for unverified in ({}, {"completed": "true"}, {"completed": False}):
                with patch.dict(runner["audit"], {
                        "uninstall_native_codex_plugin": lambda *_: unverified}):
                    with self.assertRaisesRegex(AssertionError, "unverified"):
                        check(env, project)
            with patch.dict(runner["audit"], {
                    "uninstall_native_codex_plugin": lambda *_: {"completed": True}}):
                self.assertEqual(check(env, project), ("--external-uninstalled",))
                with self.assertRaisesRegex(AssertionError, "exact disposable profile"):
                    check({**env, "CODEX_HOME": str(case / "foreign")}, project)

    def test_marketing_kit_project_a_guard_rejects_rekey_and_lock_rewrite(self):
        # A complete set of distributions is insufficient if B silently
        # replaces A's installation identities or changes A's signed lock.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_project_a_unchanged"]
        baseline = {"root": "id-a", "dependency": "id-child"}
        check(dict(baseline), baseline, b"pinned", b"pinned", "restore B")
        with self.assertRaisesRegex(AssertionError, "installation identities changed"):
            check({"root": "rekeyed", "dependency": "id-child"},
                  baseline, b"pinned", b"pinned", "restore B")
        with self.assertRaisesRegex(AssertionError, "signed lock changed"):
            check(dict(baseline), baseline, b"rewritten", b"pinned", "remove B")

    def test_marketing_kit_peer_baseline_waits_for_own_security_cache(self):
        # Own post-command writes may settle before the peer starts. No writes
        # observed *after* a peer operation are ever excused or rebaselined.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        settle = runner["settled_profile_snapshot"]
        states = iter(({"security": "starting"},
                       {"security": "completed"},
                       {"security": "completed"},
                       {"security": "completed"}))
        with patch.dict(settle.__globals__, {
                "profile_snapshot": lambda *_: next(states),
                "sleep": lambda _: None}):
            self.assertEqual(settle({}, Path("."), attempts=4, interval=0),
                             {"security": "completed"})

        changing = iter(({"cache": index} for index in range(5)))
        with patch.dict(settle.__globals__, {
                "profile_snapshot": lambda *_: next(changing),
                "sleep": lambda _: None}):
            with self.assertRaisesRegex(AssertionError, "did not quiesce"):
                settle({}, Path("."), attempts=5, interval=0)

    def test_marketing_kit_cross_profile_snapshot_detects_hidden_rewrites(self):
        # Sentinels and stable installation IDs do not prove that another
        # profile left native, HOME or UAP state untouched.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            env, project, *_ = runner["run_case"]("unused", "codex", root, "A")
            before = runner["profile_snapshot"](env, project)
            runner["check_profile_unchanged"](env, project, before, "restore B")
            native = Path(env["HOME"]) / ".codex" / "managed.json"
            native.write_bytes(b"before")
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, before, "restore B")
            after = runner["profile_snapshot"](env, project)
            original_stat = native.stat()
            native.write_bytes(b"after")
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, after, "remove B")
            native.write_bytes(b"before")
            os.utime(native, ns=(original_stat.st_atime_ns,
                                  original_stat.st_mtime_ns))
            runner["check_profile_unchanged"](env, project, after, "remove B")

            # Changes outside the selected client's native roots must fail too.
            sibling = Path(env["HOME"]) / ".config" / "other-app" / "settings.json"
            sibling.parent.mkdir(parents=True)
            sibling.write_bytes(b"foreign")
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, after, "restore B")
            sibling.unlink()
            # Clean the newly created empty ancestors as well; they are now
            # intentionally observable foreign-state mutations.
            sibling.parent.rmdir()
            sibling.parent.parent.rmdir()
            runner["check_profile_unchanged"](env, project, after, "restore B")

            # A's durable UAP receipt/data state must remain untouched by B/C.
            receipt = Path(env["AGENTPLUGINS_HOME"]) / "foreign-receipt.json"
            receipt.write_bytes(b"other installation")
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, after, "remove C")
            receipt.unlink()
            runner["check_profile_unchanged"](env, project, after, "remove C")

            # A peer must not create unexpected files inside Project A either.
            extra = project / "unexpected-peer-state.json"
            extra.write_bytes(b"foreign")
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, after, "restore B")
            extra.unlink()
            runner["check_profile_unchanged"](env, project, after, "restore B")

            # Empty directories are foreign state too; no file hash would catch them.
            empty = project / "unexpected-empty-peer-dir"
            empty.mkdir()
            with self.assertRaisesRegex(AssertionError, "original isolated profile changed"):
                runner["check_profile_unchanged"](env, project, after, "restore B")
            empty.rmdir()
            runner["check_profile_unchanged"](env, project, after, "restore B")

    def test_marketing_kit_scoped_snapshot_rejects_metadata_only_changes(self):
        # Equal bytes alone cannot prove that a foreign native file was kept.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            env, project, *_ = runner["run_case"]("unused", "codex", root, "peer")
            foreign = Path(env["HOME"]) / ".codex" / "foreign-settings.json"
            foreign.write_bytes(b"same bytes")
            before = runner["profile_snapshot"](env, project)
            check = runner["check_profile_unchanged"]
            original_mode = foreign.stat().st_mode & 0o7777
            try:
                foreign.chmod(original_mode ^ 0o200)
                with self.assertRaisesRegex(AssertionError,
                                            "original isolated profile changed"):
                    check(env, project, before, "peer chmod")
            finally:
                foreign.chmod(original_mode)
            check(env, project, before, "peer mode restored")

            # A timestamp-only touch is a foreign change even with identical
            # bytes, inode and permissions.
            original_stat = foreign.stat()
            try:
                os.utime(foreign, ns=(original_stat.st_atime_ns,
                                      original_stat.st_mtime_ns - 2_000_000_000))
                with self.assertRaisesRegex(AssertionError,
                                            "original isolated profile changed"):
                    check(env, project, before, "peer timestamp changed")
            finally:
                os.utime(foreign, ns=(original_stat.st_atime_ns,
                                      original_stat.st_mtime_ns))
            check(env, project, before, "peer timestamp restored")

            # An atomically replaced file with identical bytes is not the
            # original foreign file, even when its permissions are equal.
            saved = root / "saved-foreign-native"
            foreign.replace(saved)
            try:
                foreign.write_bytes(b"same bytes")
                with self.assertRaisesRegex(AssertionError,
                                            "original isolated profile changed"):
                    check(env, project, before, "peer replacement")
            finally:
                foreign.unlink(missing_ok=True)
                saved.replace(foreign)
            check(env, project, before, "peer identity restored")

    def test_marketing_kit_snapshot_rejects_same_mode_directory_replacement(self):
        # The complete protected tree can look identical after swapping an
        # empty directory: bytes, names and permissions alone do not prove
        # foreign-state isolation. Check the profile root and a nested root.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        for nested in (False, True):
            with self.subTest(nested=nested), TemporaryDirectory() as temporary:
                base = Path(temporary)
                protected = base / "protected"
                protected.mkdir()
                victim = protected / "empty" if nested else protected
                if nested:
                    victim.mkdir()
                before = runner["scoped_snapshot"]([protected])
                saved = base / "saved-original"
                victim.rename(saved)
                try:
                    victim.mkdir(mode=saved.stat().st_mode & 0o7777)
                    self.assertNotEqual(runner["scoped_snapshot"]([protected]), before)
                finally:
                    victim.rmdir()
                    saved.rename(victim)
                self.assertEqual(runner["scoped_snapshot"]([protected]), before)

    def test_marketing_kit_native_uninstall_checks_peer_on_success_and_failure(self):
        # The audited native Codex uninstall runs outside the UAP CLI wrapper.
        # Both success and error paths must detect mutations in a peer HOME.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            env, project, *_ = runner["run_case"]("unused", "codex", root, "peer")
            before = runner["profile_snapshot"](env, project)
            marker = Path(env["HOME"]) / ".codex" / "unexpected-native-write.json"

            def verify_peer():
                runner["check_profile_unchanged"](env, project, before,
                                                   "native Codex uninstall")

            for must_fail in (False, True):
                def native_command():
                    marker.write_text("unexpected cross-profile write", encoding="utf-8")
                    if must_fail:
                        raise RuntimeError("native CLI failed")
                    return ("--external-uninstalled",)

                try:
                    with self.assertRaisesRegex(AssertionError,
                                                "original isolated profile changed"):
                        runner["guarded_native_attestation"](native_command,
                                                              (verify_peer,))
                finally:
                    marker.unlink(missing_ok=True)
            self.assertEqual(
                runner["guarded_native_attestation"](
                    lambda: ("--external-uninstalled",), (verify_peer,)),
                ("--external-uninstalled",))

            def failed_without_mutation():
                raise RuntimeError("native CLI failed")

            with self.assertRaisesRegex(RuntimeError, "native CLI failed"):
                runner["guarded_native_attestation"](failed_without_mutation,
                                                      (verify_peer,))

    def test_marketing_kit_removed_user_c_profile_is_not_mutated_by_user_a(self):
        # The final User A remove happens *after* User C has been removed.
        # It must not recreate a file in C's HOME or durable UAP data.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            env_c, project_c, *_ = runner["run_case"]("unused", "codex", root, "C")
            before = runner["profile_snapshot"](env_c, project_c)
            check = runner["check_profile_unchanged"]
            check(env_c, project_c, before, "User A remove")
            for path in (Path(env_c["HOME"]) / ".codex" / "unexpected-peer.json",
                         Path(env_c["AGENTPLUGINS_HOME"]) / "unexpected-receipt.json"):
                path.write_text("cross-profile mutation", encoding="utf-8")
                with self.assertRaisesRegex(AssertionError,
                                            "original isolated profile changed"):
                    check(env_c, project_c, before, "User A remove")
                path.unlink()
                check(env_c, project_c, before, "User A remove")

    def test_marketing_kit_snapshot_rejects_symlink_retarget_without_following(self):
        # The shared file/dir snapshot records only 'symlink', which cannot
        # distinguish a link retargeted to a different foreign profile.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            project = root / "project"
            left, right = root / "left", root / "right"
            for directory in (project, left, right):
                directory.mkdir()
            link = project / "external-native-profile"
            try:
                link.symlink_to(left, target_is_directory=True)
            except (OSError, NotImplementedError) as error:
                self.skipTest(f"host cannot create directory symlinks: {error}")
            before = runner["scoped_snapshot"]([project])
            # Preserve the original inode while probing both a retarget and
            # a recreated link to the SAME target; neither is foreign-state
            # preservation even when the final target string is unchanged.
            saved = root / "saved-original-native-link"
            link.rename(saved)
            try:
                link.symlink_to(right, target_is_directory=True)
                self.assertNotEqual(runner["scoped_snapshot"]([project]), before)
                link.unlink()
                link.symlink_to(left, target_is_directory=True)
                self.assertNotEqual(runner["scoped_snapshot"]([project]), before)
            finally:
                link.unlink(missing_ok=True)
                saved.rename(link)
            self.assertEqual(runner["scoped_snapshot"]([project]), before)

    def test_marketing_kit_snapshot_rejects_recreated_root_symlink(self):
        # A protected symlink root must retain its inode, not just its target.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            base = Path(temporary)
            target = base / "actual-profile"
            target.mkdir()
            link = base / "protected-profile"
            try:
                link.symlink_to(target, target_is_directory=True)
            except (OSError, NotImplementedError) as error:
                self.skipTest(f"host cannot create directory symlinks: {error}")
            before = runner["scoped_snapshot"]([link])
            saved = base / "saved-original-link"
            link.rename(saved)
            try:
                link.symlink_to(target, target_is_directory=True)
                self.assertNotEqual(runner["scoped_snapshot"]([link]), before)
            finally:
                link.unlink(missing_ok=True)
                saved.rename(link)
            self.assertEqual(runner["scoped_snapshot"]([link]), before)

    def test_marketing_kit_user_scope_cannot_write_untracked_project_state(self):
        # A User command may succeed while creating a new file in the current
        # Project, leaving its signed lock, manifest and sentinels unchanged.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_user_project_unchanged"]
        snapshot = runner["scoped_snapshot"]
        with TemporaryDirectory() as temporary:
            project = Path(temporary) / "project"
            project.mkdir()
            (project / "uap.toml").write_text("original", encoding="utf-8")
            foreign = project / "other-tool.txt"
            foreign.write_text("owned by another tool", encoding="utf-8")
            baseline = snapshot([project])
            check(project, baseline, "User add")

            untracked = project / "unexpected-user-scope-output.json"
            untracked.write_text("unexpected", encoding="utf-8")
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, baseline, "User add")
            untracked.unlink()

            original_stat = foreign.stat()
            foreign.write_text("overwritten by User scope", encoding="utf-8")
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, baseline, "User remove")
            foreign.write_text("owned by another tool", encoding="utf-8")
            os.utime(foreign, ns=(original_stat.st_atime_ns,
                                   original_stat.st_mtime_ns))
            check(project, baseline, "User remove")

            empty = project / "unexpected-empty-user-dir"
            empty.mkdir()
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, baseline, "User remove")
            empty.rmdir()
            check(project, baseline, "User remove")

    def test_marketing_kit_snapshot_rejects_removed_or_replaced_empty_root(self):
        # A snapshot with no child files previously equated an empty protected
        # Project with a missing root or a regular file. These are mutations.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        snapshot = runner["scoped_snapshot"]
        check = runner["check_user_project_unchanged"]
        with TemporaryDirectory() as temporary:
            project = Path(temporary) / "empty-project"
            project.mkdir()
            baseline = snapshot([project])
            check(project, baseline, "User add")
            project.rmdir()
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, baseline, "User remove")

            missing = snapshot([project])
            project.mkdir()
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, missing, "User add")
            project.rmdir()
            project.write_bytes(b"replaced with a regular file")
            with self.assertRaisesRegex(AssertionError, "User lifecycle modified Project A"):
                check(project, baseline, "User repair")

    def test_marketing_kit_user_project_receipt_ids_are_scope_isolated(self):
        # Fresh User A and cold User C must not inherit receipt identities
        # from removed Project A or B, even with the same signed closure.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_scope_id_isolation"]
        project_a = {"root": "project-a", "child": "project-a-child"}
        project_b = {"root": "project-b", "child": "project-b-child"}
        user = {"root": "user-a", "child": "user-a-child"}
        check(user, (project_a, project_b), "User add")
        for copied in (project_a["root"], project_b["child"]):
            with self.assertRaisesRegex(AssertionError,
                                        "reused installation IDs across scopes"):
                check({"root": copied, "child": "fresh-user"},
                      (project_a, project_b), "User cold restore")

    def test_marketing_kit_cold_restore_guard_requires_full_disjoint_lock(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["check_cold_restore"]
        original = {dist: f"A-{i}"
                    for i, dist in enumerate(sorted(runner["EXPECTED"]))}
        restored = {dist: f"B-{i}"
                    for i, dist in enumerate(sorted(runner["EXPECTED"]))}
        check(restored, original, b"pinned", b"pinned",
              b"portable", b"portable", "User B")
        incomplete = dict(restored)
        incomplete.pop(next(iter(incomplete)))
        with self.assertRaisesRegex(AssertionError, "mandatory signed closure"):
            check(incomplete, original, b"pinned", b"pinned",
                  b"portable", b"portable", "User B")
        reused = {**restored, next(iter(restored)): next(iter(original.values()))}
        with self.assertRaisesRegex(AssertionError, "reused installation IDs"):
            check(reused, original, b"pinned", b"pinned",
                  b"portable", b"portable", "User B")
        with self.assertRaisesRegex(AssertionError, "modified pinned lock"):
            check(restored, original, b"pinned", b"tampered",
                  b"portable", b"portable", "User B")
        with self.assertRaisesRegex(AssertionError, "modified portable manifest"):
            check(restored, original, b"pinned", b"pinned",
                  b"portable", b"tampered", "User B")

    def test_marketing_kit_lock_guard_rejects_duplicate_or_unidentified_pins(self):
        # Comparing lock keys as a set can hide a duplicate signed package.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        with TemporaryDirectory() as temporary:
            project = Path(temporary)
            def check(packages):
                (project / "uap.lock").write_text(
                    json.dumps({"packages": packages}), encoding="utf-8")
                return runner["lock_ids"](project)

            root = {"source_key": "directory:777genius/marketing-kit"}
            child = {"source_key": "directory:777genius/notion"}
            self.assertEqual(check([root, child]),
                             {root["source_key"], child["source_key"]})
            with self.assertRaisesRegex(AssertionError, "duplicate signed lock"):
                check([root, root])
            for invalid in (None, "", 123):
                with self.assertRaisesRegex(AssertionError, "invalid signed lock"):
                    check([{"source_key": invalid}])
            with self.assertRaisesRegex(AssertionError, "invalid signed lock"):
                check([{"other": "directory:777genius/notion"}])
