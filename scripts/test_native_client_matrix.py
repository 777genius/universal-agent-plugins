"""Bootstrap security tests. Never downloads or executes a native client."""
import base64
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import re
import tarfile
import tempfile
import sys
from types import SimpleNamespace
import unittest
from unittest.mock import patch
import zipfile

SPEC = importlib.util.spec_from_file_location("native_matrix", Path(__file__).with_name("run-native-client-matrix.py"))
matrix = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(matrix)
RELEASED_SPEC = importlib.util.spec_from_file_location("released_native_evidence", Path(__file__).with_name("verify-released-native-evidence.py"))
released = importlib.util.module_from_spec(RELEASED_SPEC)
RELEASED_SPEC.loader.exec_module(released)


class NativeMatrixTests(unittest.TestCase):
    def test_release_identity_rejected_before_network(self):
        for tag, commit, repo in [("latest", "a" * 40, "777genius/universal-agent-plugins"), ("agentplugins-v1.2.3", "main", "777genius/universal-agent-plugins"), ("agentplugins-v1.2.3", "a" * 40, "other/repo"), ("agentplugins-v1.2.3", "a" * 40, "777genius/plugin-kit-ai")]:
            with patch.object(matrix.subprocess, "check_output") as network:
                with self.assertRaises(ValueError):
                    matrix.provision_release(Path("."), Path("."), "darwin-arm64", tag, commit, repo)
                network.assert_not_called()

    def test_release_requires_public_stable_and_exact_producer_commit(self):
        good = {"tag_name": "agentplugins-v1.2.3", "draft": False, "prerelease": False}
        for responses in [[dict(good, draft=True)], [dict(good, prerelease=True)], [good, {"sha": "b" * 40}]]:
            with patch.object(matrix.subprocess, "check_output", side_effect=[json.dumps(r) for r in responses]), patch.object(matrix.subprocess, "run") as download:
                with self.assertRaises(ValueError):
                    matrix.provision_release(Path("."), Path("."), "darwin-arm64", good["tag_name"], "a" * 40, "777genius/universal-agent-plugins")
                download.assert_not_called()

    def test_released_installer_requires_all_three_attestations(self):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            asset = "agentplugins_1.2.3_darwin_arm64"
            def download(*args, **kwargs):
                (directory / "release-assets" / asset).write_bytes(b"installer")
                (directory / "release-assets/checksums.txt").write_bytes(b"checksums")
            responses = [
                {"tag_name": "agentplugins-v1.2.3", "draft": False, "prerelease": False},
                {"sha": "a" * 40, "commit": {"tree": {"sha": "b" * 40}}},
                {"version": "1.2.3", "manifest_sha256": "c" * 64, "assets": {"darwin-arm64": {"file": asset, "sha256": "d" * 64, "size": 9}}}, [], [], []]
            # Simulate the Windows ANSI locale while real child processes emit
            # UTF-8 JSON. Cyrillic я contains 0x8f, undefined in cp1252.
            payloads = iter(json.dumps({**r, "unicode_note": "я 😀"} if isinstance(r, dict) else r,
                                       ensure_ascii=False).encode("utf-8") for r in responses)
            real_run = matrix.subprocess.run
            def child_output(command, **kwargs):
                payload = next(payloads)
                return real_run([sys.executable, "-c", "import sys; sys.stdout.buffer.write(" + repr(payload) + ")"],
                                stdout=matrix.subprocess.PIPE, check=True, **kwargs).stdout
            with patch.object(matrix.subprocess, "_text_encoding", return_value="cp1252"), patch.object(matrix.subprocess, "check_output", side_effect=child_output) as check, patch.object(matrix.subprocess, "run", side_effect=download):
                installer, evidence = matrix.provision_release(Path("."), directory, "darwin-arm64", "agentplugins-v1.2.3", "a" * 40, "777genius/universal-agent-plugins")
            self.assertEqual(installer.read_bytes(), b"installer")
            self.assertEqual(evidence["commit"], "a" * 40)
            self.assertEqual(evidence["tree"], "b" * 40)
            for call in check.call_args_list[-3:]:
                command = call.args[0]
                self.assertIn("--deny-self-hosted-runners", command)
                self.assertEqual(command[command.index("--source-digest") + 1], "a" * 40)
                self.assertIn("github.com/777genius/universal-agent-plugins/.github/workflows/agentplugins-release.yml", command)
            self.assertEqual(set(evidence["attestations"]), {asset, "checksums.txt", "release-manifest.json"})

    def test_release_json_invalid_utf8_fails_before_download(self):
        real_run = matrix.subprocess.run
        def child_output(command, **kwargs):
            return real_run([sys.executable, "-c", "import sys; sys.stdout.buffer.write(b'\\xff')"],
                            stdout=matrix.subprocess.PIPE, check=True, **kwargs).stdout
        with patch.object(matrix.subprocess, "_text_encoding", return_value="cp1252"), patch.object(matrix.subprocess, "check_output", side_effect=child_output), patch.object(matrix.subprocess, "run") as download:
            with self.assertRaises(UnicodeDecodeError):
                matrix.provision_release(Path("."), Path("."), "darwin-arm64", "agentplugins-v1.2.3", "a" * 40, "777genius/universal-agent-plugins")
            download.assert_not_called()

    def test_windows_profile_is_ready_for_pretest_probe_without_ambient_appdata(self):
        with tempfile.TemporaryDirectory() as temp:
            home = Path(temp) / "home"
            home.mkdir()
            ambient = {"APPDATA": str(Path(temp) / "foreign-roaming"), "LOCALAPPDATA": str(Path(temp) / "foreign-local")}
            with patch.dict(matrix.os.environ, ambient):
                env = matrix.profile_environment(home, "windows-amd64")
                # Ordinary Python child only: exercise the exact profile passed
                # to the pre-test probe without running a client or installer.
                if matrix.os.name == "nt":
                    env["SystemRoot"] = matrix.os.environ["SystemRoot"]
                output = matrix.subprocess.check_output([sys.executable, "-c",
                    "import os,json; from pathlib import Path; "
                    "paths={k:os.environ[k] for k in ('HOME','USERPROFILE','APPDATA','LOCALAPPDATA')}; "
                    "[(Path(paths[k])/'probe.txt').write_text('isolated') for k in ('APPDATA','LOCALAPPDATA')]; "
                    "print(json.dumps(paths))"], env=env, encoding="utf-8", errors="strict")
            measured = json.loads(output)
            self.assertEqual(measured["HOME"], str(home))
            self.assertEqual(measured["USERPROFILE"], str(home))
            for key, subdir in (("APPDATA", "Roaming"), ("LOCALAPPDATA", "Local")):
                self.assertEqual(measured[key], str(home / "AppData" / subdir))
                self.assertEqual((Path(measured[key]) / "probe.txt").read_text(), "isolated")
                self.assertFalse(Path(ambient[key]).exists())

    def test_git_bash_discovery_supports_runner_git_layouts(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            (root / "bin").mkdir()
            bash = root / "bin/bash.exe"
            bash.write_bytes(b"fixture")
            for relative in ["bin/git.exe", "cmd/git.exe", "mingw64/bin/git.exe"]:
                self.assertEqual(matrix.find_git_bash(root / relative), bash)
            self.assertIsNone(matrix.find_git_bash(root / "unrelated/deep/tree/git.exe"))

    def test_extended_runtime_is_required_for_opencode_proof(self):
        self.assertIn("TestAgentpluginsOpenCodeNativeRuntimeExtended", matrix.REQUIRED_TESTS["opencode"])

    def test_command_lifecycle_is_required_for_every_client(self):
        for client, test in {"codex": "TestAgentpluginsCodexNativeCommandsLifecycle",
                             "claude": "TestAgentpluginsClaudeNativeCommandsLifecycle",
                             "opencode": "TestAgentpluginsOpenCodeNativeCommandsLifecycle"}.items():
            self.assertIn(test, matrix.REQUIRED_TESTS[client])

    def test_patterns_select_exactly_the_required_tests(self):
        # The Go suite is the source of truth: a pattern that misses a required
        # test fails the run late, and one that selects an unrequired test lets
        # a skip or an unreviewed test into the proof.
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual(set(matrix.PATTERNS), set(matrix.REQUIRED_TESTS))
        self.assertEqual(released.CLIENT_TESTS, matrix.REQUIRED_TESTS)
        for client, pattern in matrix.PATTERNS.items():
            self.assertTrue(pattern.startswith("^") and pattern.endswith("$"), client)
            selected = {name for name in declared if re.search(pattern, name)}
            self.assertEqual(selected, matrix.REQUIRED_TESTS[client], client)

    def test_runtime_rejects_ambient_and_self_hosted_machine(self):
        for env in [{}, {"GITHUB_ACTIONS": "true", "RUNNER_ENVIRONMENT": "self-hosted", "AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED": "1"}]:
            with patch.dict(matrix.os.environ, env, clear=True):
                with self.assertRaises(RuntimeError):
                    matrix.require_hosted("darwin-arm64")

    def test_browser_skills_requires_the_exact_current_source_dual_client_lane(self):
        _, required = matrix.select_native_tests("codex", project_components=True)
        matrix.browser_native_tests("codex", "linux-amd64", True, False, required)
        for client, target, project, released, selected in [
            ("claude", "linux-amd64", True, False, required),
            ("opencode", "linux-amd64", True, False, required),
            ("codex", "darwin-arm64", True, False, required),
            ("codex", "windows-amd64", True, False, required),
            ("codex", "linux-amd64", False, False, required),
            ("codex", "linux-amd64", True, True, required),
            ("codex", "linux-amd64", True, False, matrix.REQUIRED_TESTS["codex"]),
        ]:
            with self.subTest(client=client, target=target, project=project, released=released, selected=selected):
                with self.assertRaises(ValueError):
                    matrix.browser_native_tests(client, target, project, released, selected)

    def test_browser_tools_reject_non_disposable_execution_before_lookup(self):
        for env in [{}, {"GITHUB_ACTIONS": "true", "RUNNER_ENVIRONMENT": "self-hosted",
                         "AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED": "1"}]:
            with patch.dict(matrix.os.environ, env, clear=True), patch.object(matrix.shutil, "which") as lookup:
                with self.assertRaises(RuntimeError):
                    matrix.browser_runtime_environment(Path("/unused"))
                lookup.assert_not_called()

    def test_project_terminal_tooling_does_not_require_browser_or_ambient_profile(self):
        with tempfile.TemporaryDirectory() as temporary:
            source = Path(temporary).resolve()
            driver = source / "scripts/terminal-ui"
            driver.mkdir(parents=True)
            for name in ("native_skills.py", "harness.py", "pty_owner.py", "native_skills_windows.py",
                         "windows_conpty.py", "windows_job.py", "skills_matrix.py",
                         "skills_fixture.py", "skills_oracles.py"):
                (driver / name).write_text("inert fixture", encoding="utf-8")
            python = Path(matrix.sys.executable).resolve()
            for target in ("linux-amd64", "darwin-arm64", "windows-amd64"):
                with self.subTest(target=target), patch.object(matrix, "require_hosted") as hosted:
                    result = matrix.project_terminal_environment(source, target)
                    hosted.assert_called_once_with(target)
                    self.assertEqual(result, {"AGENTPLUGINS_NATIVE_PROJECT_SOURCE": str(source),
                                              "AGENTPLUGINS_NATIVE_PROJECT_PYTHON": str(python)})
            with patch.object(matrix, "require_hosted"):
                with self.assertRaises(ValueError):
                    matrix.project_terminal_environment(source, "unsupported-host")
                (driver / "windows_job.py").unlink()
                with self.assertRaises(RuntimeError):
                    matrix.project_terminal_environment(source, "windows-amd64")
                (driver / "pty_owner.py").unlink()
                with self.assertRaises(RuntimeError):
                    matrix.project_terminal_environment(source, "darwin-arm64")

    def test_browser_requires_both_native_lifecycles_without_widening_other_lanes(self):
        _, ordinary = matrix.select_native_tests("codex", project_components=True)
        self.assertNotIn(matrix.BROWSER_PROJECT_TEST, ordinary)
        pattern, required = matrix.browser_native_tests("codex", "linux-amd64", True, False, ordinary)
        self.assertEqual(required, ordinary | {matrix.BROWSER_PROJECT_TEST})
        self.assertNotIn(matrix.BROWSER_PROJECT_TEST, ordinary)
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual({name for name in declared if re.search(pattern, name)}, required)
        self.assertNotIn(matrix.BROWSER_PROJECT_TEST, released.CLIENT_TESTS["codex"])
        with self.assertRaises(ValueError):
            matrix.browser_native_tests("codex", "darwin-arm64", True, False, ordinary)
        with self.assertRaises(ValueError):
            matrix.browser_native_tests("codex", "linux-amd64", True, True, ordinary)

    def test_source_project_proof_selects_exact_required_codex_tests(self):
        pattern, required = matrix.select_native_tests("codex", project_components=True)
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual(required, matrix.REQUIRED_TESTS["codex"] | matrix.PROJECT_TESTS["codex"])
        self.assertEqual({name for name in declared if re.search(pattern, name)}, required)
        self.assertNotIn("TestAgentpluginsCodexNativeProjectComponentsLifecycle", released.CLIENT_TESTS["codex"])
        self.assertNotIn("TestAgentpluginsCodexNativeTrustedProjectMCP", released.CLIENT_TESTS["codex"])
        self.assertNotIn("TestAgentpluginsCodexNativeProjectModelForeignMCP", released.CLIENT_TESTS["codex"])
        mixed = "TestAgentpluginsCodexClaudeNativeMixedProjectSkillsLifecycle"
        self.assertIn(mixed, required)
        self.assertNotIn(mixed, released.CLIENT_TESTS["codex"])
        for client in ("claude", "opencode"):
            _, other = matrix.select_native_tests(client, project_components=True)
            self.assertNotIn(mixed, other)

    def test_source_project_proof_selects_exact_required_claude_tests(self):
        pattern, required = matrix.select_native_tests("claude", project_components=True)
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual(required, matrix.REQUIRED_TESTS["claude"] | matrix.PROJECT_TESTS["claude"])
        self.assertEqual({name for name in declared if re.search(pattern, name)}, required)
        self.assertNotIn("TestAgentpluginsClaudeNativeProjectPreparedLifecycle", released.CLIENT_TESTS["claude"])
        self.assertNotIn("TestAgentpluginsClaudeNativeTrustedProjectDiscovery", released.CLIENT_TESTS["claude"])
        self.assertNotIn("TestAgentpluginsClaudeNativeTrustedProjectMCPCall", released.CLIENT_TESTS["claude"])

    def test_codex_source_pin_and_version_preserve_released_contract(self):
        self.assertEqual(set(matrix.CODEX_SOURCE_PINS), set(matrix.PINS))
        for target in matrix.PINS:
            source = SimpleNamespace(client="codex", target=target, project_components=True)
            pin = matrix.selected_pin(source, "codex")
            self.assertEqual(pin[:3], ("github", "openai/codex", "rust-v0.162.0"))
            matrix.require_verified_pin(pin[4])
            self.assertEqual(matrix.expected_client_version(source), "0.162.0")
            historical = matrix.PINS[target]["codex"]
            self.assertEqual(historical[:3], ("github", "openai/codex", "rust-v0.153.4"))
            self.assertNotEqual(pin, historical)
            for mode in ({"release_tag": "agentplugins-v1.2.3"}, {"release_state": "draft"},
                         {"prepared_input": Path("prepared")}, {"prepare_only": True}):
                with self.subTest(target=target, mode=mode):
                    args = SimpleNamespace(client="codex", target=target, **mode)
                    self.assertEqual(matrix.selected_pin(args, "codex"), historical)
                    self.assertEqual(matrix.expected_client_version(args), "0.153.4")
            record = {}
            for field, name in (("client_asset", "codex"), ("scanner_asset", "lintai"), ("ripgrep_asset", "rg")):
                _, repo, version, archive, integrity, _ = matrix.PINS[target][name]
                record[field] = {"source": f"https://github.com/{repo}/releases/tag/{version}",
                                 "version": version, "archive": archive, "archive_integrity": integrity,
                                 "binary_sha256": "a" * 64}
            released.verify_tools(record, target, "codex")
            record["client_asset"].update(source=f"https://github.com/{pin[1]}/releases/tag/{pin[2]}",
                                          version=pin[2], archive_integrity=pin[4])
            with self.assertRaisesRegex(ValueError, "wrong pinned tool"):
                released.verify_tools(record, target, "codex")

    def test_expected_version_follows_selected_claude_and_opencode_pin(self):
        for client, generation, expected in (("claude", "v1", "2.1.263 (Claude Code)"),
                                             ("opencode", "v1", "1.18.34"), ("opencode", "v2", "2.2.5")):
            args = SimpleNamespace(client=client, target="linux-amd64", opencode_generation=generation)
            self.assertEqual(matrix.expected_client_version(args), expected)

    def test_opencode_v2_is_separate_from_unchanged_v1_native_matrix(self):
        v1_pattern, v1_required = matrix.select_native_tests("opencode", project_components=True)
        v2_pattern, v2_required = matrix.select_native_tests(
            "opencode", project_components=True, opencode_generation="v2")
        self.assertEqual(v2_required, {
            "TestAgentpluginsOpenCodeNativeProjectComponentsLifecycle",
            "TestAgentpluginsOpenCodeV2NativeProjectMCPHandshake",
        })
        self.assertIn("TestAgentpluginsOpenCodeNativeProjectComponentsLifecycle", v2_pattern)
        self.assertIn("TestAgentpluginsOpenCodeV2NativeProjectMCPHandshake", v2_pattern)
        self.assertEqual(v1_required, matrix.REQUIRED_TESTS["opencode"] | matrix.PROJECT_TESTS["opencode"] | {matrix.OPENCODE_V1_SKILL_TEST})
        self.assertNotIn(matrix.OPENCODE_V1_SKILL_TEST, v2_required)
        self.assertIsNone(re.search(v2_pattern, matrix.OPENCODE_V1_SKILL_TEST))
        self.assertNotIn("TestAgentpluginsOpenCodeV2NativeProjectMCPHandshake", v1_pattern)
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual({name for name in declared if re.search(v2_pattern, name)}, v2_required)
        self.assertNotEqual(v1_pattern, v2_pattern)
        for target, pin in matrix.OPENCODE_V2_PINS.items():
            self.assertIn(target, matrix.PINS)
            self.assertEqual(pin[:3], ("github", "anomalyco/opencode", "v2.2.5"))
            self.assertEqual(pin[-1], "opencode.exe" if target.startswith("windows") else "opencode")
            matrix.require_verified_pin(pin[4])
            self.assertNotEqual(pin, matrix.PINS[target]["opencode"])
        for bad in [
            ("claude", True, False), ("codex", True, False),
            ("opencode", False, False), ("opencode", True, True),
        ]:
            with self.assertRaisesRegex(ValueError, "V2 qualification requires"):
                matrix.select_native_tests(*bad, opencode_generation="v2")

    def test_source_project_proof_selects_exact_required_opencode_tests(self):
        pattern, required = matrix.select_native_tests("opencode", project_components=True)
        declared = set()
        for path in (Path(__file__).resolve().parents[1] / "repotests").glob("*_test.go"):
            declared.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(encoding="utf-8"), re.M))
        self.assertEqual(required, matrix.REQUIRED_TESTS["opencode"] | matrix.PROJECT_TESTS["opencode"] | {matrix.OPENCODE_V1_SKILL_TEST})
        self.assertEqual({name for name in declared if re.search(pattern, name)}, required)
        self.assertNotIn("TestAgentpluginsOpenCodeNativeProjectComponentsLifecycle", released.CLIENT_TESTS["opencode"])
        self.assertNotIn(matrix.OPENCODE_V1_SKILL_TEST, released.CLIENT_TESTS["opencode"])
        for is_release in (False, True):
            old_pattern, old_required = matrix.select_native_tests("opencode", released=is_release)
            self.assertNotIn(matrix.OPENCODE_V1_SKILL_TEST, old_required)
            self.assertIsNone(re.search(old_pattern, matrix.OPENCODE_V1_SKILL_TEST))
        for suffix in ("Extra", "/child"):
            self.assertIsNone(re.search(pattern, matrix.OPENCODE_V1_SKILL_TEST + suffix))

    def test_source_project_proof_rejects_released_and_unsupported_clients(self):
        for client in matrix.PROJECT_TESTS:
            with self.assertRaises(ValueError):
                matrix.select_native_tests(client, project_components=True, released=True)
        for client in set(matrix.REQUIRED_TESTS) - set(matrix.PROJECT_TESTS):
            with self.assertRaises(ValueError):
                matrix.select_native_tests(client, project_components=True)
        for client in matrix.REQUIRED_TESTS:
            self.assertEqual(matrix.select_native_tests(client), (matrix.PATTERNS[client], matrix.REQUIRED_TESTS[client]))

    def test_target_must_be_native(self):
        env = {"GITHUB_ACTIONS": "true", "RUNNER_ENVIRONMENT": "github-hosted", "AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED": "1"}
        with patch.dict(matrix.os.environ, env, clear=True), patch.object(matrix.platform, "system", return_value="Darwin"), patch.object(matrix.platform, "machine", return_value="arm64"):
            matrix.require_hosted("darwin-arm64")
            with self.assertRaises(RuntimeError):
                matrix.require_hosted("windows-amd64")

    def test_integrity_checks_exact_archive(self):
        body = b"native-client-fixture"
        for pin in ["sha256:" + hashlib.sha256(body).hexdigest(), "sha512-" + base64.b64encode(hashlib.sha512(body).digest()).decode()]:
            matrix.verify_digest(body, pin)
            changed = body + b"changed"
            algorithm = "sha256" if pin.startswith("sha256:") else "sha512"
            expected = hashlib.new(algorithm, body).hexdigest()
            actual = hashlib.new(algorithm, changed).hexdigest()
            for tool, label in (("opencode", "opencode"), ("/private/credential-token", "archive")):
                with self.subTest(algorithm=algorithm, tool=label):
                    with self.assertRaises(ValueError) as refused:
                        matrix.verify_digest(changed, pin, tool)
                    self.assertEqual(str(refused.exception),
                                     f"archive integrity mismatch: tool={label} algorithm={algorithm} expected={expected} actual={actual}")
                    self.assertNotIn("native-client-fixture", str(refused.exception))
                    self.assertNotIn("credential-token", str(refused.exception))

    def test_tar_selects_only_regular_exact_binary(self):
        archive = io.BytesIO()
        with tarfile.open(fileobj=archive, mode="w:gz") as out:
            link = tarfile.TarInfo("client")
            link.type = tarfile.SYMTYPE
            link.linkname = "/etc/passwd"
            out.addfile(link)
        with self.assertRaises(ValueError):
            matrix.extract_binary(archive.getvalue(), "client.tgz", "client")

    def test_duplicate_binaries_rejected(self):
        archive = io.BytesIO()
        with zipfile.ZipFile(archive, "w") as out:
            out.writestr("one/client.exe", b"one")
            out.writestr("two/client.exe", b"two")
        with self.assertRaises(ValueError):
            matrix.extract_binary(archive.getvalue(), "client.zip", "client.exe")

    def test_archive_paths_never_materialized(self):
        archive = io.BytesIO()
        with zipfile.ZipFile(archive, "w") as out:
            out.writestr("../../client.exe", b"binary")
            out.writestr("postinstall.sh", b"must never run")
        self.assertEqual(matrix.extract_binary(archive.getvalue(), "client.zip", "client.exe"), b"binary")


if __name__ == "__main__":
    unittest.main()
