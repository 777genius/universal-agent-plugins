"""Native registration, foreign ownership and residual-removal contracts.

Collected once through the historical IsolatedClientEnvironmentTest class.
"""
from contextlib import contextmanager
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
from types import SimpleNamespace
from unittest.mock import Mock, patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class NativeOwnershipContracts:
    def test_qoder_native_cli_proves_owned_registration_and_removal(self):
        # BUG-039: exact native local ID+version only, never cache evidence.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            home = Path(temporary) / "home"
            profile = home / ".qoder"
            profile.mkdir(parents=True, exist_ok=True)
            # macOS /var may resolve to /private/var; the production probe
            # requires the same canonical directory as isolated_client_env.
            env = {"QODER_CONFIG_DIR": str(profile.resolve(strict=True))}
            native = str(Path(temporary) / "trusted-qodercli")
            def probe(rows, code=0):
                return {"exit_code": code, "_json": rows}
            with patch.dict(audit.AGENT_BINARIES, {"qodercli": native}, clear=True):
                with patch.object(audit, "call", return_value=probe([
                    {"id": "atlassian@local", "version": "0.1.0"}])) as called:
                    self.assertEqual(audit.qoder_native_plugin_state(
                        home, env, home, "atlassian", "0.1.0"), {"status": "registered"})
                    self.assertEqual(called.call_args.args[0],
                                     [native, "--config-dir", str(profile), "plugins", "list", "--json"])
                    self.assertEqual(called.call_args.args[1], env)
                with patch.object(audit, "call", return_value=probe([])):
                    self.assertEqual(audit.qoder_native_plugin_state(
                        home, env, home, "atlassian")["status"], "absent")
                for rows in [
                    [{"id": "atlassian@local"}],
                    [{"id": "atlassian@local", "version": "0.2.0"}],
                    [{"id": "atlassian@foreign", "version": "0.1.0"}],
                    [{"id": "atlassian@local", "version": "0.1.0"}] * 2,
                    [{"id": "atlassian@local", "version": 1}],
                    [{"id": "atlassian@local@extra", "version": "0.1.0"}],
                    [{"id": "other@local", "version": "1.0.0"}, "malformed"],
                ]:
                    with self.subTest(rows=rows), patch.object(audit, "call", return_value=probe(rows)):
                        self.assertNotEqual(audit.qoder_native_plugin_state(
                            home, env, home, "atlassian", "0.1.0")["status"], "registered")
                with patch.object(audit, "call", return_value=probe([], code=1)):
                    self.assertNotEqual(audit.qoder_native_plugin_state(
                        home, env, home, "atlassian")["status"], "absent")
                with patch.dict(audit.AGENT_BINARIES, {}, clear=True):
                    self.assertEqual(audit.qoder_native_plugin_state(
                        home, env, home, "atlassian")["status"], "unqualified-prerequisites")
                self.assertEqual(audit.qoder_native_plugin_state(
                    home, {"QODER_CONFIG_DIR": str(home / "foreign")},
                    home, "atlassian")["status"], "unqualified-prerequisites")
                foreign = Path(temporary) / "foreign"
                foreign.mkdir()
                profile.rmdir()
                try:
                    profile.symlink_to(foreign, target_is_directory=True)
                except (OSError, NotImplementedError):
                    return
                self.assertEqual(audit.qoder_native_plugin_state(
                    home, env, home, "atlassian")["status"], "unqualified-prerequisites")


    def test_native_residual_uses_exact_tokens_not_url_substrings(self):
        # BUG-042: a native URL hostname is not the managed GitHub plugin.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary) / ".copilot"
            root.mkdir()
            settings = root / "settings.json"
            observed = [".copilot/settings.json"]
            settings.write_text('{"homepage": "https://github.com/other/repo"}')
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"), [])
            # A foreign marketplace plugin is also not UAP's managed namespace.
            settings.write_text('{"enabledPlugins":{"github@foreign":true}}')
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"), [])
            settings.write_text(
                '{"enabledPlugins":{"github@agentplugins-aaaaaaaaaaaa":false}}')
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"), observed)
            settings.write_text('{"plugins":{"github":{"enabled":true}}}')
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"), observed)
            settings.write_text("unrelated" * 150000)
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"),
                [observed[0] + ": unscanned-too-large"])
            settings.unlink()
            try:
                settings.symlink_to(root / "missing")
            except (OSError, NotImplementedError):
                return
            self.assertEqual(audit.native_identity_residuals(
                [root], "github", observed, "copilot"),
                [observed[0] + ": symlink"])

    def test_invalid_utf8_skill_name_still_visible_to_readonly_oracle(self):
        # BUG-043: malformed source bytes are not rewritten or omitted.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            project = Path(temporary).resolve() / "project"
            target = project / ".claude/skills/raw"
            target.mkdir(parents=True)
            skill = target / "SKILL.md"
            source = b"\xff\xfe---\nname: raw\n---\n"
            skill.write_bytes(source)
            self.assertEqual(audit.skill_file_present(project, "claude", "raw"),
                             ".claude/skills/raw/SKILL.md")
            self.assertIsNone(audit.skill_file_present(project, "claude", "foreign"))
            self.assertEqual(skill.read_bytes(), source)

    def test_qoder_passive_cache_does_not_hide_active_residue_or_symlinks(self):
        # BUG-018: observed Qoder cache and run manifests outlive native remove.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary) / ".qoder"
            cache = root / "plugins/cache/local/atlassian/0.1.0/plugin.json"
            log = root / "logs/runs/run-1/manifest.json"
            active = root / "plugins/installed_plugins_v2.json"
            settings = root / "settings.json"
            for path in (cache, log, active, settings):
                path.parent.mkdir(parents=True, exist_ok=True)
            cache.write_text('{"name":"atlassian"}')
            log.write_text('{"plugin":"atlassian"}')
            active.write_text('{"plugin":"atlassian"}')
            settings.write_text('{"mcpServers":{"atlassian":{}}}')
            observed = [
                ".qoder/plugins/cache/local/atlassian/0.1.0/plugin.json",
                ".qoder/logs/runs/run-1/manifest.json",
                ".qoder/plugins/installed_plugins_v2.json",
                ".qoder/settings.json",
            ]
            self.assertEqual(
                audit.native_identity_residuals([root], "atlassian", observed, "qoder"),
                [".qoder/plugins/installed_plugins_v2.json", ".qoder/settings.json"])
            active.write_text("{}")
            settings.write_text("{}")
            self.assertEqual(audit.native_identity_residuals(
                [root], "atlassian", observed, "qoder"), [])
            cache.unlink()
            cache.symlink_to(settings)
            self.assertEqual(audit.native_identity_residuals(
                [root], "atlassian", observed, "qoder"),
                [".qoder/plugins/cache/local/atlassian/0.1.0/plugin.json: symlink"])
            self.assertFalse(audit.passive_native_path("cline", "plugins/cache/local/demo"))
            self.assertFalse(audit.passive_native_path("qoder", "settings.json"))


    def test_post_remove_native_rescan_detects_late_registration(self):
        # BUG-020: a native setting written by remove after the add snapshot
        # must not be mistaken for a successful full lifecycle.
        audit = load_audit()
        identity = "atlassian"
        source = "github:example/native-plugin@" + ("a" * 40)
        matched = [{"name": identity, "installation_id": "owned-once",
                    "clients": [{"client_id": "grok", "verification": "installation_verified"}]}]

        def verify_case(late_registration):
            with TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                native = root / "plugin-00/home/.grok"
                managed = native / "managed-plugin.json"
                late = native / "new-settings.json"
                state = {"installed": False, "add_count": 0}

                def fake_call(argv, env, cwd, timeout=105):
                    operation = argv[1]
                    if operation == "add":
                        state["add_count"] += 1
                        if state["add_count"] == 1:
                            managed.write_text('{"name":"atlassian"}')
                        state["installed"] = True
                    elif operation == "remove":
                        managed.unlink()
                        if late_registration:
                            late.write_text('{"nativePlugin":"atlassian"}')
                        state["installed"] = False
                    installations = matched if state["installed"] else []
                    return {"exit_code": 0, "stdout_tail": "", "stderr_tail": "",
                            "timeout": False,
                            "_json": {"data": {"installations": installations}}}

                with patch.object(audit, "call", side_effect=fake_call), \
                     patch.object(audit, "matching_installations", return_value=matched):
                    evidence = audit.do_case("/unused/agentplugins", "grok", "plugin",
                                             source, 0, root, {source: identity})
                self.assertTrue(evidence["listed_identity"])
                self.assertTrue(evidence["repeat_verified"])
                self.assertTrue(evidence["sentinels_preserved"])
                self.assertTrue(evidence["post_list_schema_valid"])
                self.assertEqual(evidence["cleanup"]["exit_code"], 0)
                self.assertIn(".grok/managed-plugin.json", evidence["native_identity_files"])
                return evidence

        clean = verify_case(False)
        self.assertEqual(clean["status"], "passed")
        self.assertTrue(clean["removal_verified"])
        self.assertEqual(clean["native_residuals"], [])

        delayed = verify_case(True)
        self.assertEqual(delayed["status"], "cleanup-failed")
        self.assertFalse(delayed["removal_verified"])
        self.assertEqual(delayed["native_residuals"], [".grok/new-settings.json"])



    def test_post_remove_reminted_identity_under_new_id_fails_cleanup(self):
        # BUG-022: disjoint old IDs do not prove this package/target is gone.
        audit = load_audit()
        source = "github:example/native-plugin@" + ("a" * 40)
        old = {"name": "atlassian", "installation_id": "owned-old",
               "clients": [{"client_id": "grok",
                            "verification": "installation_verified"}]}
        reminted = {"name": "atlassian", "installation_id": "owned-new",
                    "clients": [{"client_id": "grok",
                                 "verification": "installation_verified"}]}
        with TemporaryDirectory() as temporary:
            runroot = Path(temporary).resolve()
            native = runroot / "plugin-00/home/.grok/managed-plugin.json"
            state = {"removed": False}

            def fake_call(argv, env, cwd, timeout=105):
                command = argv[1]
                if command == "add" and not native.exists():
                    native.write_text('{"name":"atlassian"}')
                elif command == "remove":
                    native.unlink()
                    state["removed"] = True
                entries = [reminted] if state["removed"] else [old]
                return {"exit_code": 0, "stdout_tail": "", "stderr_tail": "",
                        "timeout": False,
                        "_json": {"data": {"installations": entries}}}

            with patch.object(audit, "call", side_effect=fake_call):
                with patch.object(audit, "matching_installations", return_value=[old]):
                    result = audit.do_case(
                        "/unused/agentplugins", "grok", "plugin", source, 0,
                        runroot, {source: "atlassian"})
        self.assertTrue(result["listed_identity"])
        self.assertTrue(result["repeat_verified"])
        self.assertTrue(result["sentinels_preserved"])
        self.assertEqual(result["cleanup"]["exit_code"], 0)
        self.assertTrue(result["post_list_schema_valid"])
        self.assertEqual(result["native_residuals"], [])
        self.assertEqual(result["matched_installation_ids"], ["owned-old"])
        self.assertTrue(result["post_remove_identity_registered"])
        self.assertFalse(result["removal_verified"])
        self.assertEqual(result["status"], "cleanup-failed")


    def test_codex_native_registration_requires_exact_local_marketplace(self):
        # The actual Codex CLI owns [plugins."name@agentplugins-<hash>"].
        # A source cache, arbitrary URL or unrelated marketplace is not proof.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary)
            root = case / "home/.codex"
            root.mkdir(parents=True)
            managed = case / "uap-data/managed"
            managed.mkdir(parents=True)
            config = root / "config.toml"
            key = "agentplugins-" + "a" * 12
            config.write_text(
                f'[plugins."atlassian@{key}"]\nenabled = true\n'
                f'[marketplaces.{key}]\nsource_type = "local"\n'
                'source = ' + json.dumps(str(managed), ensure_ascii=False) + '\n',
                encoding="utf-8")
            changes = list(audit.snapshot([root]).items())
            self.assertEqual(
                audit.attributable_native_changes([root], changes, "atlassian", "codex"),
                [".codex/config.toml"])
            self.assertEqual(
                audit.attributable_native_changes([root], changes, "github", "codex"),
                [])
            self.assertFalse(audit.codex_owned_native_config(
                config, "atlassian-wrong", case))
            escaped = Path(temporary).parent / "other-account"
            managed_value = json.dumps(str(managed), ensure_ascii=False)
            escaped_value = json.dumps(str(escaped), ensure_ascii=False)
            config.write_text(config.read_text(encoding="utf-8").replace(managed_value, escaped_value),
                              encoding="utf-8")
            self.assertFalse(audit.codex_owned_native_config(config, "atlassian", case))
            config.write_text(
                config.read_text(encoding="utf-8").replace(escaped_value, managed_value)
                .replace(f"agentplugins-{'a' * 12}", "random-market"), encoding="utf-8")
            self.assertFalse(audit.codex_owned_native_config(config, "atlassian", case))

    def test_large_native_file_rewrite_changes_snapshot(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary) / ".grok"
            root.mkdir()
            native = root / "managed.json"
            native.write_bytes(b"A" * (5 * 1024 * 1024))
            before = audit.snapshot([root])
            native.write_bytes(b"B" * (5 * 1024 * 1024))
            after = audit.snapshot([root])
            self.assertNotEqual(before, after)
            self.assertEqual(len(before[".grok/managed.json"]), 64)
            self.assertNotIn("too-large", after.values())

    def test_native_attribution_excludes_cache_and_unrelated_url(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary) / ".qoder"
            cache = root / "plugins/cache/local/github/app.json"
            url = root / "settings.json"
            native = root / "plugins/installed_plugins_v2.json"
            for f in (cache, url, native):
                f.parent.mkdir(parents=True, exist_ok=True)
            cache.write_text('{"name":"github"}')
            url.write_text('{"repository":"https://github.com/other/repo"}')
            native.write_text('{"plugins":{"github":{"enabled":true}}}')
            files = audit.snapshot([root])
            changes = list(files.items())
            credited = audit.attributable_native_changes([root], changes, "github", "qoder")
            self.assertEqual(credited, [".qoder/plugins/installed_plugins_v2.json"])
            self.assertFalse(audit.exact_native_identity(
                'source = "https://github.com/example/package"', "github"))
            self.assertTrue(audit.exact_native_identity(
                'name = "github"', "github"))

    def test_native_and_temp_symlink_escape_rejected_before_untrusted_writes(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            case = root / "case"
            home = case / "home"
            data = case / "uap-data"
            foreign = root / "foreign"
            foreign.mkdir()
            home.mkdir(parents=True)
            data.mkdir()
            (home / ".codex").symlink_to(foreign, target_is_directory=True)
            with self.assertRaisesRegex(ValueError, "native profile"):
                audit.isolated_client_env(home, case, data)
            (home / ".codex").unlink()
            (case / "tmp").rmdir()
            (case / "tmp").symlink_to(foreign, target_is_directory=True)
            with self.assertRaisesRegex(ValueError, "temp root"):
                audit.isolated_client_env(home, case, data)

            future = root / "run" / "plugin-00"
            future.parent.mkdir()
            future.symlink_to(foreign, target_is_directory=True)
            # The explicit preflight must reject redirected case roots before
            # mkdir or any third-party command can traverse the link.
            with self.assertRaisesRegex(ValueError, "audit case root is redirected"):
                audit.do_case("/unused/audit-cli", "codex", "plugin",
                              "atlassian", 0, future.parent, {})
            self.assertEqual(list(foreign.iterdir()), [])

    def test_skill_removal_rejects_surviving_links_and_native_registration(self):
        from types import SimpleNamespace
        audit = load_audit()
        identity = "demo-skill"
        item = {"name": identity, "folder": identity, "repo": "example/skills",
                "ref": "a" * 40, "source": "https://github.com/example/skills",
                "skill_md_git_blob_sha1": "b" * 40}
        match = [{"name": identity, "installation_id": "skill-1",
                  "clients": [{"client_id": "claude",
                               "verification": "installation_verified"}]}]

        def check(residue, selected_target="claude", readiness=("ready", "ready"),
                  actions=(None, None)):
            with TemporaryDirectory() as temporary:
                runroot = Path(temporary).resolve()
                project = runroot / "skill-00/project"
                target = "codex" if residue == "post-native-recreated" else selected_target
                native = runroot / "skill-00/home" / ("." + target)
                skill = project / audit.PROJECT_SKILL_ROOTS[target][0] / "demo-skill/SKILL.md"
                selected_match = [dict(match[0], clients=[
                    {"client_id": target, "verification": "installation_verified"}])]
                state, phases = {"installed": False}, []
                def native_checkpoint(phase, present):
                    phases.append(phase)
                    if phase == "removed" and residue == "post-native-recreated":
                        skill.parent.mkdir(parents=True, exist_ok=True)
                        skill.write_text("---\nname: demo-skill\n---\n")
                observer = SimpleNamespace(
                    guard=lambda: None, checkpoint=native_checkpoint,
                    temporary_git_state=lambda: ({}, {}),
                    repeat_runtime_only=lambda *args: False,
                    evidence=lambda: {"phases": list(phases)})
                def fake_call(argv, env, cwd, timeout=105):
                    if argv[1] == "skills":
                        state["add_count"] = state.get("add_count", 0) + 1
                        # A genuine repeated add is a no-op: Cursor checks the
                        # pinned tree's inode/mtime as well as its content.
                        if not state["installed"]:
                            skill.parent.mkdir(parents=True, exist_ok=True)
                            skill.write_text("---\nname: demo-skill\n---\n")
                            (project / "uap.toml").write_text("demo-skill\n")
                            (project / "uap.lock").write_text('{"name":"demo-skill"}')
                        state["installed"] = True
                    elif argv[1] == "remove":
                        skill.unlink()
                        skill.parent.rmdir()
                        (project / "uap.lock").unlink()
                        state["installed"] = False
                        if residue == "symlink":
                            skill.parent.mkdir()
                            skill.symlink_to(project / "unmanaged")
                        elif residue == "native":
                            (native / "agent-registry.json").write_text(
                                '{"skills":{"demo-skill":{}}}')
                    elif argv[1] == "list" and not state["installed"]:
                        state["post_list_empty"] = True
                        if residue == "post-list-recreated":
                            skill.parent.mkdir(parents=True, exist_ok=True)
                            skill.write_text("---\nname: demo-skill\n---\n")
                        elif residue == "post-list-foreign":
                            (runroot / "skill-00/home/foreign-untouched.txt").write_text("changed by list")
                    result = {"data": {"installations": selected_match if state["installed"] else []}}
                    if argv[1] == "skills":
                        result = {"schema_version": 1, "command": "skills add", "result": "success",
                                  "status": "succeeded", "scope": "project", "items": [{
                                      "alias": identity, "targetId": target, "status": "succeeded"}]}
                        index = state["add_count"] - 1
                        if readiness[index] is not None:
                            result["readiness"] = readiness[index]
                        if actions[index] is not None:
                            result["next_actions"] = actions[index]
                    return {"exit_code": 0, "stdout_tail": "", "stderr_tail": "",
                            "timeout": False, "_json": result}
                with patch.object(audit, "call", side_effect=fake_call), \
                     patch.object(audit, "matching_installations", return_value=selected_match), \
                     patch.object(audit, "locked_skill_is_pinned", return_value=True), \
                     patch.object(audit, "matches_pinned_skill_bytes", return_value=True), \
                     patch.dict(audit.AGENT_BINARIES, {"codex": "/inert/codex"}, clear=True), \
                     patch.dict(audit.CODEX_RUNTIME_AUDIT, {
                         "CodexRuntimeAudit": lambda *args: observer,
                         "public_skill_ready": lambda *args: True}):
                    evidence = audit.do_case("/unused/agentplugins", target, "skill",
                                             item, 0, runroot, {})
                self.assertTrue(evidence["installed"] if "installed" in evidence
                                else evidence["listed_identity"])
                self.assertTrue(evidence["repeat_verified"])
                self.assertTrue(state.get("post_list_empty"))
                self.assertTrue(evidence["post_list_schema_valid"])
                self.assertFalse(evidence["post_remove_identity_registered"])
                return evidence
        clean = check(None)
        self.assertTrue(clean["removal_verified"])
        self.assertEqual(clean["status"], "passed")
        self.assertTrue(clean["sentinels_preserved"])
        self.assertIsNone(clean["post_removal_skill"])
        self.assertEqual(clean["post_removal_leftovers"], [])
        self.assertEqual(clean["post_skill_tree_delta"], [])
        linked = check("symlink")
        self.assertFalse(linked["removal_verified"])
        self.assertEqual(linked["status"], "cleanup-failed")
        self.assertTrue(linked["post_removal_leftovers"])
        native = check("native")
        self.assertFalse(native["removal_verified"])
        self.assertEqual(native["status"], "cleanup-failed")
        self.assertTrue(native["native_residuals"])


        for mutation in ("post-list-recreated", "post-native-recreated"):
            with self.subTest(mutation=mutation):
                recreated = check(mutation)
                self.assertFalse(recreated["removal_verified"])
                self.assertEqual(recreated["status"], "cleanup-failed")
                self.assertTrue(recreated["post_removal_skill"])
                self.assertTrue(recreated["post_removal_leftovers"])
                self.assertTrue(recreated["post_skill_tree_delta"])
                if mutation == "post-native-recreated":
                    self.assertIn("removed", recreated["codex_runtime_proof"]["phases"])
        foreign = check("post-list-foreign")
        self.assertFalse(foreign["sentinels_preserved"])
        self.assertEqual(foreign["status"], "cleanup-failed")

        # Actual catalog runs for these clients had clean file lifecycles but
        # public needs_action. Preserve the cleanup proof without native PASS.
        for target in ("cursor", "kiro", "windsurf", "claude"):
            for readiness in (("needs_action", "needs_action"), ("ready", "needs_action"),
                              ("needs_action", "ready"), (None, "ready"), ("ready", None),
                              (True, "ready"), ("unknown", "ready")):
                with self.subTest(target=target, readiness=readiness):
                    pending = check(None, target, readiness)
                    self.assertEqual(pending["status"], "incomplete-native-proof")
                    self.assertTrue(pending["removal_verified"])
                    self.assertTrue(pending["repeat_verified"])
                    self.assertTrue(pending["sentinels_preserved"])
                    self.assertEqual(pending["public_skill_ready"], {
                        "after-add": readiness[0] == "ready", "repeat-add": readiness[1] == "ready"})
            ready = check(None, target)
            self.assertEqual(ready["status"], "passed")
            for actions in ((["finish setup"], None), (None, ["finish setup"]), ({"pending": True}, None)):
                with self.subTest(target=target, actions=actions):
                    pending = check(None, target, actions=actions)
                    self.assertEqual(pending["status"], "incomplete-native-proof")
                    self.assertTrue(pending["removal_verified"])
        pending_with_residue = check("symlink", readiness=("needs_action", "needs_action"))
        self.assertEqual(pending_with_residue["status"], "cleanup-failed")
        self.assertFalse(pending_with_residue["removal_verified"])


    def test_copilot_settings_probe_redacts_values_and_keeps_refusals(self):
        # BUG-019: distinguish a qualified native key from incidental text,
        # never include native settings contents in retained E2E artifacts.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve() / "plugin-00"
            home = case / "home"
            settings = home / ".copilot/settings.json"
            settings.parent.mkdir(parents=True)
            self.assertEqual(
                audit.copilot_settings_sanitized_shape(home, case, "atlassian"),
                {"status": "absent"})
            settings.write_text(
                '{"plugins":{"atlassian@agentplugins-aaaaaaaaaaaa":true},'
                '"unmanaged":{"secret":"confidential-password-123",'
                '"url":"https://example.invalid/atlassian"}}')
            proof = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(proof["status"], "parsed")
            self.assertEqual(proof["allowed_sections"], ["plugins"])
            self.assertEqual(proof["match_counts"]["qualified_key"], 1)
            self.assertEqual(proof["match_counts"]["reference_value"], 1)
            self.assertEqual(proof["match_counts"]["exact_key"], 0)
            self.assertNotIn("confidential-password-123", str(proof))
            self.assertNotIn("example.invalid", str(proof))
            self.assertNotIn("unmanaged", str(proof))
            settings.write_text('{"plugins":{}}')
            clean = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(clean["status"], "parsed")
            self.assertFalse(any(clean["match_counts"].values()))

    def test_copilot_enabled_plugin_values_are_exact_and_never_exported(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve() / "case"
            home = case / "home"
            settings = home / ".copilot/settings.json"
            settings.parent.mkdir(parents=True)
            settings.write_text(json.dumps({"enabledPlugins": {
                "atlassian@agentplugins-aaaaaaaaaaaa": True,
                "atlassian@agentplugins-bbbbbbbbbbbb": False,
                "atlassian@agentplugins-cccccccccccc": "private-auth-token",
                "unrelated@agentplugins-dddddddddddd": True,
                "atlassian@agentplugins-not-a-hex": "private-user-value",
            }, "unmanaged": {"API_KEY": "private-secret-value"}}))
            proof = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(proof["status"], "parsed")
            self.assertEqual(proof["enabled_plugin_value_counts"],
                             {"true": 1, "false": 1, "non_boolean": 1})
            self.assertEqual(proof["match_counts"]["qualified_key"], 3)
            self.assertFalse(any(secret in str(proof) for secret in (
                "private-auth-token", "private-secret-value",
                "private-user-value", "unrelated@agentplugins")))
            settings.write_text('{"enabledPlugins":{"other@agentplugins-aaaaaaaaaaaa":true}}')
            clean = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(clean["enabled_plugin_value_counts"],
                             {"true": 0, "false": 0, "non_boolean": 0})

    def test_copilot_settings_probe_rejects_unsafe_paths_and_bad_json(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            case, outside = root / "case", root / "outside"
            settings = case / "home/.copilot/settings.json"
            settings.parent.mkdir(parents=True)
            outside.write_text('{"plugins":{"atlassian":true}}')
            settings.symlink_to(outside)
            self.assertEqual(audit.copilot_settings_sanitized_shape(
                case / "home", case, "atlassian")["status"], "unsafe-path")
            settings.unlink()
            settings.write_text('{"invalid-json"')
            self.assertEqual(audit.copilot_settings_sanitized_shape(
                case / "home", case, "atlassian")["status"],
                "unreadable-or-invalid-json")
            settings.write_bytes(b"X" * (1024 * 1024 + 1))
            self.assertEqual(audit.copilot_settings_sanitized_shape(
                case / "home", case, "atlassian")["status"],
                "not-regular-or-too-large")



    def test_pi_foreign_skill_uses_separate_preserved_project(self):
        audit = load_audit()
        item = {"name": "frontend-design", "source": "unused-fixture",
                "repo": "example/skills", "folder": "frontend-design",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "test refusal",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        for mutation in (None, "bytes", "extra-file"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                runroot = Path(temporary).resolve()
                case = runroot / "skill-00"
                neighbor = case / "project-b/.pi/skills/foreign-neighbor/SKILL.md"
                def source_refusal(*args, **kwargs):
                    if mutation == "bytes":
                        neighbor.write_text("changed")
                    elif mutation == "extra-file":
                        (neighbor.parent / "unowned.txt").write_text("unexpected")
                    return dict(refused)
                with patch.object(audit, "call", side_effect=source_refusal):
                    if mutation:
                        with self.assertRaisesRegex(ValueError, "Pi foreign project changed"):
                            audit.do_case("/unused/agentplugins", "pi", "skill", item, 0, runroot, {})
                    else:
                        row = audit.do_case("/unused/agentplugins", "pi", "skill", item, 0, runroot, {})
                        self.assertEqual(neighbor.read_text(),
                                         "---\nname: foreign-neighbor\ndescription: unrelated\n---\n")
                        self.assertFalse((case / "project/.pi/skills/foreign-neighbor").exists())
                        self.assertTrue(row["sentinels_preserved"])
                        self.assertEqual(row["status"], "install-failed")

    def test_pi_foreign_project_redirect_is_refused_before_fixture_write(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            runroot, outside = root / "run", root / "outside"
            case = runroot / "skill-00"
            case.mkdir(parents=True)
            outside.mkdir()
            try:
                (case / "project-b").symlink_to(outside, target_is_directory=True)
            except (OSError, NotImplementedError) as error:
                self.skipTest(f"symlinks unavailable: {error}")
            with patch.object(audit, "call") as forbidden:
                with self.assertRaisesRegex(ValueError, "foreign Skill neighbor escapes"):
                    audit.do_case("/unused/agentplugins", "pi", "skill", {}, 0, runroot, {})
                forbidden.assert_not_called()
            self.assertEqual(list(outside.iterdir()), [])

    def test_pi_foreign_project_mkdir_swap_refuses_before_fixture_write(self):
        audit = load_audit()
        item = {"name": "frontend-design", "source": "unused-fixture",
                "repo": "example/skills", "folder": "frontend-design",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "test refusal",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            runroot, outside = root / "run", root / "outside"
            case = runroot / "skill-00"
            project_b = case / "project-b"
            foreign = project_b / ".pi/skills/foreign-neighbor/SKILL.md"
            outside_member = outside / ".pi/skills/foreign-neighbor/SKILL.md"
            outside_member.parent.mkdir(parents=True)
            before = audit.scoped_snapshot((outside,))
            original_mkdir, swapped = Path.mkdir, []
            def redirected_mkdir(path, *args, **kwargs):
                result = original_mkdir(path, *args, **kwargs)
                if path == foreign.parent and not swapped:
                    project_b.rename(case / "original-project-b")
                    try:
                        project_b.symlink_to(outside, target_is_directory=True)
                    except (OSError, NotImplementedError) as error:
                        self.skipTest(f"symlinks unavailable: {error}")
                    swapped.append(True)
                return result
            with (patch.object(Path, "mkdir", redirected_mkdir),
                  patch.object(audit, "call", return_value=refused) as forbidden):
                with self.assertRaisesRegex(ValueError, "Pi foreign Skill neighbor.*before fixture write"):
                    audit.do_case("/unused/agentplugins", "pi", "skill", item, 0, runroot, {})
                forbidden.assert_not_called()
            self.assertEqual(swapped, [True])
            self.assertEqual(audit.scoped_snapshot((outside,)), before)
            self.assertFalse(outside_member.exists())

    def test_pi_existing_foreign_skill_refuses_without_overwriting_bytes(self):
        audit = load_audit()
        item = {"name": "frontend-design", "source": "unused-fixture",
                "repo": "example/skills", "folder": "frontend-design",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "test refusal",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        for linked in (False, True):
            with self.subTest(hardlink=linked), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                runroot, outside = root / "run", root / "outside"
                project_b = runroot / "skill-00/project-b"
                foreign = project_b / ".pi/skills/foreign-neighbor/SKILL.md"
                foreign.parent.mkdir(parents=True)
                outside.mkdir()
                original = outside / "foreign.txt"
                original.write_bytes(b"original foreign bytes\n")
                if linked:
                    try:
                        os.link(original, foreign)
                    except (OSError, NotImplementedError) as error:
                        self.skipTest(f"hardlinks unavailable: {error}")
                else:
                    foreign.write_bytes(original.read_bytes())
                before = audit.scoped_snapshot((project_b, outside))
                with patch.object(audit, "call", return_value=refused) as forbidden:
                    with self.assertRaises(FileExistsError):
                        audit.do_case("/unused/agentplugins", "pi", "skill", item, 0, runroot, {})
                    forbidden.assert_not_called()
                self.assertEqual(audit.scoped_snapshot((project_b, outside)), before)
                self.assertEqual(foreign.read_bytes(), b"original foreign bytes\n")
                self.assertEqual(original.read_bytes(), b"original foreign bytes\n")

    def test_pi_foreign_project_must_be_ordinary_before_baseline(self):
        audit = load_audit()
        item = {"name": "frontend-design", "source": "unused-fixture",
                "repo": "example/skills", "folder": "frontend-design",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "test refusal",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        for replacement in ("symlink", "file", "absent"):
            with self.subTest(replacement=replacement), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                runroot, outside = root / "run", root / "outside"
                case = runroot / "skill-00"
                project_b = case / "project-b"
                foreign = project_b / ".pi/skills/foreign-neighbor/SKILL.md"
                outside.mkdir()
                before = audit.scoped_snapshot((outside,))
                original_open, swapped = Path.open, []
                @contextmanager
                def redirected_open(path, *args, **kwargs):
                    with original_open(path, *args, **kwargs) as stream:
                        yield stream
                    mode = args[0] if args else kwargs.get("mode", "r")
                    if path == foreign and mode in ("w", "x") and not swapped:
                        project_b.rename(case / "original-project-b")
                        if replacement == "symlink":
                            try:
                                project_b.symlink_to(outside, target_is_directory=True)
                            except (OSError, NotImplementedError) as error:
                                self.skipTest(f"symlinks unavailable: {error}")
                        elif replacement == "file":
                            project_b.write_bytes(b"replacement")
                        swapped.append(True)
                with (patch.object(Path, "open", redirected_open),
                      patch.object(audit, "call", return_value=refused) as forbidden):
                    with self.assertRaisesRegex(ValueError, "Pi foreign project.*ordinary contained directory"):
                        audit.do_case("/unused/agentplugins", "pi", "skill", item, 0, runroot, {})
                    forbidden.assert_not_called()
                self.assertEqual(swapped, [True])
                self.assertEqual(audit.scoped_snapshot((outside,)), before)

    def test_qoder_foreign_skill_is_never_placed_in_uap_managed_bundle(self):
        audit = load_audit()
        item = {"name": "frontend-design", "source": "unused-fixture",
                "repo": "example/skills", "folder": "frontend-design",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "test refusal",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        with TemporaryDirectory() as temporary:
            runroot = Path(temporary).resolve()
            with patch.object(audit, "call", return_value=refused):
                row = audit.do_case("/unused/agentplugins", "qoder", "skill",
                                    item, 0, runroot, {})
            project = runroot / "skill-00/project"
            foreign = project / ".qoder/skills/foreign-neighbor/SKILL.md"
            managed_foreign = project / ".uap/managed/clients/qoder/foreign-neighbor"
            self.assertTrue(foreign.is_file())
            self.assertEqual(foreign.read_text(encoding="utf-8"),
                             "---\nname: foreign-neighbor\ndescription: unrelated\n---\n")
            self.assertFalse(managed_foreign.exists())
            self.assertTrue(row["sentinels_preserved"])

    def test_grok_foreign_skill_is_not_an_invalid_native_plugin(self):
        # BUG-060: Grok rejects a plugins/ child lacking plugin.json before
        # reviewing any selected source. The unrelated Skill belongs in skills/.
        audit = load_audit()
        item = {"name": "frontend-design", "repo": "example/skills",
                "folder": "frontend-design", "source": "unused",
                "skill_md_git_blob_sha1": "0" * 40}
        refused = {"exit_code": 1, "stdout_tail": "", "stderr_tail": "refused",
                   "timeout": False, "_json": {"data": {"installations": []}}}
        # The Grok project prerequisite uses a real isolated git init.
        # Mock source installs, not the pinned local Git executable itself.
        real_call = audit.call
        def source_refusal(argv, env, cwd, timeout=105):
            if argv[0] == audit.GIT_EXECUTABLE:
                return real_call(argv, env, cwd, timeout)
            return dict(refused)
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            with patch.object(audit, "call", side_effect=source_refusal):
                evidence = audit.do_case("/unused/agentplugins", "grok", "skill",
                                         item, 0, root, {})
            project = root / "skill-00/project"
            self.assertTrue((project / ".git").is_dir())
            foreign = project / ".grok/skills/foreign-neighbor/SKILL.md"
            self.assertTrue(foreign.is_file())
            self.assertEqual(foreign.read_text(encoding="utf-8"),
                             "---\nname: foreign-neighbor\ndescription: unrelated\n---\n")
            self.assertFalse((project / ".grok/plugins/foreign-neighbor").exists())
            self.assertTrue(evidence["sentinels_preserved"])
            self.assertEqual(evidence["status"], "install-failed")
