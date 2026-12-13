"""Guard the fast-draft / explicit full-draft / full-ready package-manager CI contract.

Structural checks only; they do not substitute for GitHub event evaluation.
Dependency-free so drafts can run without setting up Go or accounts.
"""

from pathlib import Path
import importlib.util
import json
from tempfile import TemporaryDirectory
import textwrap
from unittest.mock import Mock, patch
import re
import os
import shutil
import subprocess
import unittest

WORKFLOW = Path(__file__).resolve().parents[1] / ".github/workflows/package-manager-e2e.yml"
NATIVE_WORKFLOW = WORKFLOW.with_name("agentplugins-native-clients.yml")
RESILIENCE_WORKFLOW = WORKFLOW.with_name("package-manager-resilience.yml")


class PackageManagerCIPolicyTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.body = WORKFLOW.read_text(encoding="utf-8")

    def test_kimi_skill_pin_matches_strict_repeat_log_observer(self):
        workflow = WORKFLOW.with_name("live-install-audit.yml").read_text(encoding="utf-8")
        branch = workflow.split("            kimi)", 1)[1].split(";;", 1)[0]
        pins = re.findall(r"npm install --global @moonshot-ai/kimi-code@([^\s;]+)", branch)
        self.assertIn('if [[ "$KIND" == "skill" ]]; then', branch)
        self.assertEqual(pins, ["2.5.2", "2.4.1"])
        source = (WORKFLOW.parents[2] / "scripts/live-install-audit.py").read_text(encoding="utf-8")
        # Evaluate only the real pure predicate, without importing the live
        # harness or running any of its module-level setup.
        import ast
        tree = ast.parse(source)
        predicate = next(node for node in tree.body if isinstance(node, ast.FunctionDef)
                         and node.name == "kimi_log_evidence_eligible")
        self.assertEqual([arg.arg for arg in predicate.args.args], ["target", "kind", "platform", "version"])
        self.assertIsInstance(predicate.body[-1], ast.Return)
        expression = compile(ast.Expression(predicate.body[-1].value), "kimi_log_evidence_eligible", "eval")
        builtins = {"isinstance": isinstance, "dict": dict, "type": type, "int": int}
        def eligible(target, kind, platform, version):
            return eval(expression, {"__builtins__": builtins},
                        {"target": target, "kind": kind, "platform": platform, "version": version})

        assignment = next(node for node in ast.walk(tree) if isinstance(node, ast.Assign)
                          and any(isinstance(target, ast.Name) and target.id == "kimi_log_case"
                                  for target in node.targets))
        self.assertEqual(ast.dump(assignment.value), ast.dump(ast.parse(
            "kimi_log_evidence_eligible(target, kind, sys.platform, client_version)", mode="eval").body))
        version = {"status": "reported", "value": pins[0], "exit_code": 0}
        for value, expected in ((pins[0], True), ("2.3.2", True), (pins[1], False),
                                ("2.3.1", False), ("2.5.3", False), (pins[0] + "\n", False), ("", False)):
            with self.subTest(version=value):
                self.assertIs(eligible("kimi", "skill", "linux", {**version, "value": value}), expected)
        for target, kind, platform, changed in (
                ("copilot", "skill", "linux", version), ("kimi", "plugin", "linux", version),
                ("kimi", "skill", "darwin", version), ("kimi", "skill", "win32", version),
                ("kimi", "skill", "linux", {**version, "status": "unreported"}),
                ("kimi", "skill", "linux", {**version, "exit_code": 1}),
                ("kimi", "skill", "linux", {**version, "exit_code": False}),
                ("kimi", "skill", "linux", {**version, "exit_code": 0.0}),
                ("kimi", "skill", "linux", None)):
            with self.subTest(target=target, kind=kind, platform=platform, version=changed):
                self.assertIs(eligible(target, kind, platform, changed), False)

    def test_ready_pr_and_main_are_always_full(self):
        self.assertRegex(self.body, r"(?m)^  pull_request:\s*$")
        self.assertIn("types: [opened, synchronize, reopened, ready_for_review, labeled]", self.body)
        self.assertRegex(self.body, r"(?m)^  push:\n    branches: \[main\]")
        self.assertRegex(self.body, r"(?m)^  workflow_dispatch:\s*$")
        self.assertIn("github.event.pull_request.draft == false", self.body)
        self.assertIn("github.event.label.name == 'ci:full'", self.body)
        self.assertIn("contains(github.event.pull_request.labels.*.name, 'ci:full')", self.body)
        # Ordinary PRs stay on the four already-qualified source-build OSs.
        # Weekly/manual deep E2E expands to both genuine ARM64 hosted runners.
        self.assertIn("os: ${{ fromJSON(", self.body)
        self.assertIn('["ubuntu-24.04","windows-2025","macos-15","macos-15-intel"]', self.body)
        self.assertIn('["ubuntu-24.04","ubuntu-24.04-arm","windows-2025","windows-11-arm","macos-15","macos-15-intel"]', self.body)
        self.assertIn("schedule:", self.body)
        self.assertIn("fail-fast: false", self.body)

    def test_ci_full_label_opts_into_real_package_matrix_without_bypassing_draft_default(self):
        job = re.search(r"(?ms)^  package-manager:\n(.*?)(?=^  [\w-]+:|\Z)", self.body)[1]
        condition = re.search(r"(?m)^    if: (.+)$", job)[1]

        def admitted(*, event="pull_request", action="synchronize", draft=False,
                     label="", labels=()):
            expression = condition.removeprefix("${" + "{").removesuffix("}}").strip()
            values = {
                "github.event_name": event,
                "github.event.action": action,
                "github.event.pull_request.draft": draft,
                "github.event.label.name": label,
                "github.event.pull_request.labels.*.name": list(labels),
            }
            for key in sorted(values, key=len, reverse=True):
                expression = expression.replace(key, repr(values[key]))
            expression = re.sub(r"\btrue\b", "True", expression)
            expression = re.sub(r"\bfalse\b", "False", expression)
            expression = expression.replace("&&", " and ").replace("||", " or ")
            return eval(expression, {"__builtins__": {},
                                     "contains": lambda items, value: value in items}, {})

        cases = (
            ({"draft": True}, False),
            ({"draft": True, "labels": ("ci:full",)}, True),
            ({"draft": True, "action": "labeled", "label": "ci:full",
              "labels": ("ci:full",)}, True),
            ({"draft": True, "action": "labeled", "label": "triage",
              "labels": ("ci:full", "triage")}, False),
            ({"draft": False}, True),
            ({"draft": False, "action": "labeled", "label": "ci:full",
              "labels": ("ci:full",)}, False),
            ({"event": "push"}, True),
            ({"event": "workflow_dispatch"}, True),
        )
        for context, expected in cases:
            with self.subTest(context=context):
                self.assertIs(admitted(**context), expected)

    def test_release_qualification_reuses_workflows_and_fail_closed_profiles(self):
        root = WORKFLOW.parent
        version = (root / "agentplugins-published-version.yml").read_text(encoding="utf-8")
        installer = (root / "agentplugins-native-install.yml").read_text(encoding="utf-8")
        self.assertIn("workflow_call:", version)
        # GitHub Release may be public before npm environment approval.
        # For unpinned PR/weekly smoke, only npm latest may select a target,
        # and it still requires the corresponding public GitHub release.
        # Ordinary source-PR smoke may test historical npm latest; trusted
        # publication must additionally prove newest GitHub/npm parity.
        self.assertIn('releases/latest" --jq', version)
        self.assertIn('latest_parity_required=true', version)
        self.assertIn('"${GITHUB_EVENT_NAME}" == "workflow_run" || -z "$requested"', version)
        self.assertIn('latest_public_tag', version)
        self.assertIn('tag="agentplugins-v$current"', version)
        self.assertIn('[[ "$current" =~ ^[0-9]+\\.[0-9]+\\.[0-9]+$ ]]', version)
        self.assertIn("npm view universal-agent-plugins dist-tags.latest", version)
        self.assertIn("npm view \"universal-agent-plugins@$version\" version", version)
        for target in ("darwin-amd64", "darwin-arm64", "linux-amd64",
                       "linux-arm64", "windows-amd64", "windows-arm64"):
            self.assertIn("target: " + target, installer)
        self.assertIn("needs: release-version", installer)
        self.assertIn("schedule:", installer)
        for workflow in ("agentplugins-published-windows-audit.yml",
                         "agentplugins-published-macos-audit.yml"):
            body = (root / workflow).read_text(encoding="utf-8")
            with self.subTest(workflow=workflow):
                self.assertIn("uses: ./.github/workflows/agentplugins-published-version.yml", body)
                self.assertIn("Agentplugins NPM Publish", body)
                self.assertIn("schedule:", body)
                self.assertIn("AUDIT_LIMIT:", body)
                self.assertIn("target: [codex, claude, opencode, gemini, copilot, cline, kimi, qoder, pi]", body)
                self.assertIn("exclude:", body)
                self.assertIn("- target: pi", body)
                self.assertIn("require_trusted_publish: true", body)
                self.assertIn("kind: plugin", body)
                self.assertIn("kind: [plugin, skill]", body)
                self.assertIn("scripts/live-install-audit.py", body)
                self.assertIn("AUDIT_VENDOR_OUTCOME:", body)
                self.assertIn("if: always()", body)
                self.assertNotIn("continue-on-error: true", body)
        for workflow in ("agentplugins-published-catalog-audit.yml",
                         "agentplugins-published-other-clients-audit.yml"):
            body = (root / workflow).read_text(encoding="utf-8")
            with self.subTest(workflow=workflow):
                self.assertIn("uses: ./.github/workflows/agentplugins-published-version.yml", body)
                self.assertIn("Agentplugins NPM Publish", body)
                self.assertIn("schedule:", body)
                self.assertIn("scripts/live-install-audit.py", body)
                self.assertNotIn("universal-agent-plugins@0.1.101", body)

    def test_deep_macos_docker_hub_has_genuine_cli_prerequisite(self):
        macos = (WORKFLOW.parent / "agentplugins-published-macos-audit.yml").read_text(
            encoding="utf-8")
        # Published audits no longer run on PRs. The full plugin lane retains
        # the real Docker CLI prerequisite; it cannot be skipped for publishing.
        self.assertIn("if: ${{ matrix.kind == 'plugin' }}", macos)
        self.assertIn("brew install docker", macos)
        self.assertIn("command -v docker", macos)
        self.assertIn("docker --version", macos)
        self.assertNotIn("continue-on-error: true", macos)


    def test_published_audits_only_run_after_qualified_publish_or_explicit_window(self):
        root = WORKFLOW.parent
        for workflow in (
            "agentplugins-published-windows-audit.yml",
            "agentplugins-published-macos-audit.yml",
            "agentplugins-published-catalog-audit.yml",
            "agentplugins-published-other-clients-audit.yml",
        ):
            body = (root / workflow).read_text(encoding="utf-8")
            with self.subTest(workflow=workflow):
                events = body.split("\npermissions:", 1)[0]
                self.assertNotRegex(events, r"(?m)^  (pull_request|push):")
                self.assertIn("  workflow_run:", events)
                self.assertIn("    workflows: ['Agentplugins NPM Publish']", events)
                self.assertIn("    types: [completed]", events)
                self.assertIn("  schedule:", events)
                self.assertIn("  workflow_dispatch:", events)
                self.assertIn("require_trusted_publish: true", body)
                self.assertIn("github.event.workflow_run.conclusion == 'success'", body)
                self.assertIn("permissions:\n  contents: read\n  actions: read", body)
                self.assertIn("cancel-in-progress: false", body)
                self.assertNotIn("continue-on-error: true", body)

    def test_trusted_publish_resolver_rejects_staging_only_runs(self):
        root = WORKFLOW.parent
        version = (root / "agentplugins-published-version.yml").read_text(encoding="utf-8")
        native = (root / "agentplugins-native-install.yml").read_text(encoding="utf-8")
        self.assertIn("require_trusted_publish:", version)
        self.assertIn("PUBLISH_RUN_ID:", version)
        self.assertIn("PUBLISH_HEAD_REF:", version)
        self.assertIn("Verify public npm provenance and lifecycle", version)
        self.assertIn("Publish npm package with trusted provenance", version)
        self.assertIn('requested="${PUBLISH_HEAD_REF#agentplugins-v}"', version)
        self.assertIn("actions: read", version)
        # The native installer remains a resolver caller, without requiring
        # the publisher's run identity on manual or PR executions.
        self.assertIn("actions: read", native)
        self.assertIn("uses: ./.github/workflows/agentplugins-published-version.yml", native)
        self.assertIn("require_trusted_publish: ${{ github.event_name == 'workflow_run' }}", native)

    def test_trusted_publish_latest_parity_negative_fixtures(self):
        version = (WORKFLOW.parent / "agentplugins-published-version.yml").read_text(encoding="utf-8")
        # Test the exact Bash condition used by the trusted-publisher lane.
        predicate = ('[[ "$published" == "$version" && "$current" == "$version" '
                     '&& "$latest_public_tag" == "$tag" ]]')
        self.assertIn(predicate, version)
        bash = shutil.which("bash")
        if not bash:
            self.skipTest("Bash unavailable; structural release assertions still run")
        cases = [
            ("matching .112", "0.1.112", "0.1.112", "agentplugins-v0.1.112", "0.1.112", True),
            ("GitHub .111 npm latest .110", "0.1.111", "0.1.110", "agentplugins-v0.1.111", "0.1.111", False),
            ("newer GitHub latest", "0.1.111", "0.1.111", "agentplugins-v0.1.112", "0.1.111", False),
            ("wrong package", "0.1.110", "0.1.111", "agentplugins-v0.1.111", "0.1.111", False),
        ]
        for name, published, current, latest, exact, expected in cases:
            with self.subTest(case=name):
                env = dict(os.environ, published=published, current=current,
                           latest_public_tag=latest, version=exact,
                           tag="agentplugins-v" + exact)
                result = subprocess.run([bash, "-c", predicate], env=env,
                                        capture_output=True, timeout=5, check=False)
                self.assertEqual(result.returncode == 0, expected, name)

        # This is the exact event-mode guard from the resolver, not a
        # Python reimplementation; published audits pass require=true.
        mode_guard = ('[[ "${REQUIRE_TRUSTED_PUBLISH}" == "true" && '
                      '( "${GITHUB_EVENT_NAME}" == "workflow_run" || -z "$requested" ) ]]')
        self.assertIn(mode_guard, version)
        modes = [
            ("published on schedule", "true", "schedule", "", True),
            ("published manual unpinned", "true", "workflow_dispatch", "", True),
            ("trusted publish event", "true", "workflow_run", "0.1.112", True),
            ("manual historical explicit", "true", "workflow_dispatch", "0.1.110", False),
            ("native source PR smoke", "false", "pull_request", "", False),
            ("native installer weekly smoke", "false", "schedule", "", False),
        ]
        for name, require, event_name, requested, expected in modes:
            with self.subTest(mode=name):
                env = dict(os.environ, REQUIRE_TRUSTED_PUBLISH=require,
                           GITHUB_EVENT_NAME=event_name, requested=requested)
                result = subprocess.run([bash, "-c", mode_guard], env=env,
                                        capture_output=True, timeout=5, check=False)
                self.assertEqual(result.returncode == 0, expected, name)

    def test_firebase_current_source_proof_stays_automatic_and_independent(self):
        body = (WORKFLOW.parent / "agentplugins-windows-firebase-capture-probe.yml").read_text()
        self.assertRegex(body, r"(?m)^  pull_request:\s*$")
        self.assertRegex(body, r"(?m)^  workflow_dispatch:\s*$")
        # An event-dependent timeout does not disable automatic execution.
        # The source job itself must remain unconditional on every event.
        header = body.split("    steps:", 1)[0].split("jobs:", 1)[1]
        self.assertNotRegex(header, r"(?m)^    (?:if|'if'|\"if\")\s*:",
                            "Firebase source job must stay unconditional")
        events = body.split("  workflow_dispatch:", 1)[0]
        for path in ("scripts/firebase_runtime_failure.py",
                     "scripts/test_firebase_runtime_failure.py", "scripts/claude_windows_cache_custody.py"):
            self.assertIn("      - '" + path + "'", events)
        steps = dict(re.findall(r"(?ms)^      - name: ([^\n]+)\n(.*?)(?=^      - |\Z)", body))
        native = next(step for step in steps.values()
                      if "npm.cmd install --global '@anthropic-ai/claude-code@2.1.263'" in step)
        self.assertIn("id: native-bootstrap", native)
        self.assertNotIn("        if:", native)
        self.assertIn("npm.cmd install --global '@anthropic-ai/claude-code@2.1.263'", native)
        self.assertIn("claude --version", native)
        self.assertNotIn("universal-agent-plugins", native)
        build = steps["Build exact current-source CLI for Windows"]
        self.assertIn("if: ${{ !cancelled() }}", build)
        self.assertIn("go build -trimpath -ldflags='-X main.version=0.1.115'", build)
        source = steps["Genuine current-source Firebase add, repeat, native attribution and remove"]
        source_version = re.search(r"main\.version=([0-9.]+)", build).group(1)
        self.assertIn("assert cli_version == 'agentplugins " + source_version + "'", source)
        self.assertIn("if: ${{ !cancelled() && steps.source-build.outcome == 'success' }}", source)
        self.assertIn("AUDIT_VENDOR_OUTCOME: ${{ steps.native-bootstrap.outcome }}", source)
        # The source job explicitly checks out the PR head, not the synthetic
        # merge commit in GITHUB_SHA. The post-build receipt must use that
        # same immutable authority on PRs and the event SHA on manual runs.
        expected = "${{ github.event.pull_request.head.sha || github.sha }}"
        checkout = body.split("      - name: Verify exact source checkout", 1)[0]
        self.assertIn("          ref: " + expected, checkout)
        self.assertIn("EXPECTED_COMMIT: " + expected, steps["Verify exact source checkout"])
        self.assertIn("EXPECTED_COMMIT: " + expected, source)
        self.assertIn("assert actual_head == os.environ['EXPECTED_COMMIT']", source)
        self.assertIn("assert clean_worktree,", source)
        self.assertNotIn("assert actual_head == os.environ['GITHUB_SHA']", source)
        self.assertIn("'source_tree': actual_tree", source)
        self.assertIn("'source_cli_sha256': cli_sha256", source)
        self.assertIn("Current-source Windows Firebase native lifecycle unqualified", source)
        self.assertNotIn("workflow_dispatch", source)
        artifact = steps["Preserve current-source Firebase evidence on failure"]
        self.assertIn("if: always()", artifact)
        self.assertIn("source-firebase-claude.json", artifact)

    def test_firebase_automatic_policy_rejects_actual_job_conditions(self):
        body = (WORKFLOW.parent / "agentplugins-windows-firebase-capture-probe.yml").read_text()
        for key, condition in (("if", "${{ github.event_name == 'workflow_dispatch' }}"),
                               ("'if'", "false"),
                               ('"if"', "${{ needs.legacy.result == 'success' }}")):
            with self.subTest(key=key, condition=condition):
                gated = body.replace("    runs-on: windows-2025",
                                     f"    {key}: {condition}\n    runs-on: windows-2025", 1)
                self.assertNotEqual(gated, body)
                with patch.object(Path, "read_text", return_value=gated), \
                     self.assertRaisesRegex(AssertionError, "Firebase source job must stay unconditional"):
                    self.test_firebase_current_source_proof_stays_automatic_and_independent()

    def test_firebase_legacy_control_requires_manual_execution_and_native_proof(self):
        body = (WORKFLOW.parent / "agentplugins-windows-firebase-capture-probe.yml").read_text()
        steps = dict(re.findall(r"(?ms)^      - name: ([^\n]+)\n(.*?)(?=^      - |\Z)", body))
        install = next(step for step in steps.values()
                       if "npm.cmd install --global universal-agent-plugins@0.1.101" in step)
        legacy = steps["Genuine pinned Firebase add, repeat, native attribution and remove"]
        for step in (install, legacy):
            self.assertIn("if: ${{ github.event_name == 'workflow_dispatch' }}", step)
            self.assertNotIn("continue-on-error", step)
        self.assertIn("npm.cmd install --global universal-agent-plugins@0.1.101", install)
        self.assertIn("$v -ne 'agentplugins 0.1.101'", install)
        self.assertIn("'published_cli': 'agentplugins 0.1.101'", legacy)
        for assertion in ("row.get('status') != 'passed'", "row.get('repeat_verified') is not True",
                          "row.get('removal_verified') is not True", "row.get('sentinels_preserved') is not True",
                          "row.get('native_residuals') != []"):
            self.assertIn(assertion, legacy)
        self.assertIn("raise SystemExit('Published Windows Firebase native lifecycle unqualified')", legacy)
        artifact = steps["Preserve exact-source evidence on failure"]
        self.assertIn("if: ${{ always() && github.event_name == 'workflow_dispatch' }}", artifact)
        self.assertIn("published-firebase-claude.json", artifact)

    def test_firebase_source_program_refuses_failed_bootstrap_before_native_activity(self):
        body = (WORKFLOW.parent / "agentplugins-windows-firebase-capture-probe.yml").read_text()
        step = body.split("      - name: Genuine current-source Firebase add, repeat, native attribution and remove\n", 1)[1]
        program = textwrap.dedent(step.split("          @'\n", 1)[1].split("          '@ | python -", 1)[0])
        original_spec = importlib.util.spec_from_file_location
        native_case = Mock(side_effect=AssertionError("native case reached after failed bootstrap"))

        def bind_case(*args, **kwargs):
            spec = original_spec(*args, **kwargs)
            if args[0] == "published_firebase":
                execute = spec.loader.exec_module

                def load(audit):
                    execute(audit)
                    audit.do_case = native_case

                spec.loader.exec_module = load
            return spec

        with TemporaryDirectory() as temporary:
            (Path(temporary) / "agentplugins-source.exe").touch()
            with (patch.dict("os.environ", {"AUDIT_VENDOR_OUTCOME": "failure", "RUNNER_TEMP": temporary}),
                  patch("importlib.util.spec_from_file_location", side_effect=bind_case),
                  patch("subprocess.check_output", side_effect=AssertionError("native observation reached")) as observation):
                with self.assertRaisesRegex(SystemExit, "Vendor bootstrap was not verified"):
                    exec(compile(program, "<firebase-source-workflow>", "exec"), {})
                observation.assert_not_called()
        native_case.assert_not_called()

    def test_draft_only_runs_disposable_harness_preflight(self):
        self.assertIn("github.event_name == 'pull_request' && github.event.pull_request.draft", self.body)
        self.assertIn("name: draft evidence preflight", self.body)
        self.assertIn("test_package_manager_e2e.py", self.body)
        self.assertIn("test_package_manager_ci_policy.py", self.body)
        self.assertRegex(self.body, r"(?m)^    timeout-minutes: 5\s*$")
        self.assertNotIn("continue-on-error: true", self.body)

    def test_required_source_and_test_paths_are_watched(self):
        for path in (
            "'cli/**'", "'install/integrationctl/**'", "'sdk/**'", "'go.work*'",
            "'**/go.mod'", "'**/go.sum'", "'scripts/package-manager-e2e.py'",
            "'scripts/package_manager_binary.py'", "'scripts/test_package_manager_e2e.py'",
            "'scripts/test_package_manager_ci_policy.py'",
            "'.github/workflows/agentplugins-native-clients.yml'",
            "'.github/workflows/package-manager-resilience.yml'",
            "'.github/workflows/package-manager-e2e.yml'",
        ):
            event_paths = re.findall(r"(?m)^      - " + re.escape(path) + r"$", self.body)
            self.assertEqual(len(event_paths), 2, path)
        # Replace superseded PR runs; preserve every non-PR run independently.
        concurrency = re.search(r"(?m)^concurrency:\n((?:  .+\n)+)", self.body)
        self.assertIsNotNone(concurrency)
        self.assertIn("github.event.action != 'labeled'", concurrency[1])
        self.assertIn("github.event.label.name == 'ci:full'", concurrency[1])
        self.assertIn("github.event.pull_request.draft == true", concurrency[1])
        self.assertIn("github.run_id", concurrency[1])

    def test_each_preflight_rejection_is_an_independent_fail_closed_step(self):
        # One native command per Actions step: Windows PowerShell must never
        # return the second test's exit code after the first test fails.
        for test in ("test_package_manager_e2e.py", "test_package_manager_ci_policy.py"):
            run = "        run: python -B -m unittest discover -s scripts -p " + test
            self.assertEqual(self.body.count(run + "\n"), 2, test)

    def test_native_matrix_not_lost_when_draft_becomes_ready(self):
        native = NATIVE_WORKFLOW.read_text(encoding="utf-8")
        self.assertIn("types: [opened, synchronize, reopened, ready_for_review, labeled]", native)
        self.assertIn("branches: [main, 'feat/project-*', feat/source-transports-e2e, 'fix/live-audit-*']", native)
        self.assertEqual(native.count("github.event.pull_request.draft == false"), 2)
        self.assertEqual(native.count("contains(github.event.pull_request.labels.*.name, 'ci:full')"), 2)
        self.assertEqual(native.count("github.event.label.name == 'ci:full'"), 4)
        # The PR classifier may narrow a client's cells, but an unavailable
        # classification or a shared source change must still admit all three.
        self.assertIn(
            "client: ${{ fromJSON(needs.changes.result == 'success' && needs.changes.outputs.native_clients || "
            '\'["codex","claude","opencode"]\') }}',
            native,
        )
        self.assertIn("opencode-v2-project:", native)
        self.assertIn("target: linux-amd64", native)
        self.assertIn("client: opencode", native)
        self.assertIn("--project-components", native)
        self.assertIn("schedule:", native)
        self.assertIn("workflow_dispatch:", native)

    def test_resilience_runs_at_open_or_ready_and_targets_only_risk_changes(self):
        resilience = RESILIENCE_WORKFLOW.read_text(encoding="utf-8")
        self.assertIn("types: [opened, synchronize, reopened, ready_for_review]", resilience)
        self.assertIn("github.event.pull_request.draft == false", resilience)
        self.assertIn("schedule:", resilience)
        self.assertIn("workflow_dispatch:", resilience)
        self.assertIn("-fuzz '^FuzzVersionSelectionOrderAndPinReplay$'", resilience)
        self.assertIn("go test -race", resilience)
        for path in ("environment/resolver_reliability_test.go", "processlock/reliability_test.go"):
            self.assertIn(path, resilience)


class HeavyNativeSelectionPolicyTests(unittest.TestCase):
    """Exercise the deployed classifier and admission expressions without GitHub."""

    full_native = ["codex", "claude", "opencode"]
    full_remaining = ["cursor", "kiro", "windsurf", "grok", "chatgpt"]
    full_live = ["codex", "claude", "opencode", "gemini", "copilot", "cline", "kimi", "qoder", "pi"]
    full_cross_platform = ["gemini", "copilot", "cline", "qoder", "kimi"]

    @classmethod
    def setUpClass(cls):
        cls.workflows = {
            name: (WORKFLOW.parent / name).read_text()
            for name in ("agentplugins-native-clients.yml", "live-install-audit.yml",
                         "live-install-remaining-clients.yml", "pr-changes.yml")
        }

    def classify(self, files, *, event="pull_request", changed=None, fail=False):
        bash = shutil.which("bash")
        if not bash:
            self.skipTest("classifier runs on Linux with Bash")
        body = self.workflows["pr-changes.yml"]
        script = textwrap.dedent(body.split("        run: |\n", 1)[1])
        with TemporaryDirectory() as temporary:
            root = Path(temporary)
            listing, output = root / "files", root / "output"
            listing.write_text("\n".join(json.dumps({"filename": path, "previous_filename": None})
                                         for path in files), encoding="utf-8", newline="\n")
            gh = root / "gh"
            gh.write_text('#!/bin/sh\n[ "$FAKE_GH_FAIL" = 1 ] && exit 1\n'
                          'case "$*" in\n'
                          '  *"/files?"*) cat "$FAKE_GH_FILES" ;;\n'
                          '  *) printf "%s\\t%s\\t%s\\n" "$PR_HEAD_SHA" "$PR_BASE_SHA" "$CHANGED_FILES" ;;\n'
                          'esac\n',
                          encoding="utf-8", newline="\n")
            gh.chmod(0o755)
            env = {**os.environ, "PATH": str(root) + os.pathsep + os.environ["PATH"],
                   "GITHUB_EVENT_NAME": event, "GITHUB_OUTPUT": str(output),
                   "GITHUB_REPOSITORY": "owner/repo", "PR_NUMBER": "7",
                   "PR_HEAD_SHA": "a" * 40, "PR_BASE_SHA": "b" * 40,
                   "CHANGED_FILES": str(len(files) if changed is None else changed),
                   "FAKE_GH_FILES": str(listing), "FAKE_GH_FAIL": "1" if fail else "0"}
            # Keep the script out of Windows Bash launcher argument limits.
            # Binary stdin also preserves LF instead of translating it to CRLF.
            # Windows ARM launches multiple Git Bash/native helper processes;
            # retain a finite harness deadline without treating startup as a policy failure.
            result = subprocess.run([bash, "-s"], input=script.encode("utf-8"), env=env,
                                    capture_output=True, timeout=30 if os.name == "nt" else 5, check=False)
            self.assertEqual(result.returncode, 0, result.stderr.decode("utf-8", errors="replace"))
            pairs = [line.split("=", 1) for line in output.read_text().splitlines()]
            self.assertEqual(len(pairs), len(dict(pairs)), "duplicate classifier output")
            return {key: json.loads(value) for key, value in pairs if key.endswith("_clients")}

    def job(self, workflow, name):
        body = self.workflows[workflow]
        return re.search(r"(?ms)^  " + re.escape(name) + r":\n(.*?)(?=^  [\w-]+:|\Z)", body)[1]

    def expression(self, expression, *, result="success", selection="[]", pilot="success",
                   cancelled=False, event="pull_request", action="synchronize", draft=False,
                   label="", labels=(), sdk_only=False, current_source_lane="all"):
        # Only the expression vocabulary used by these four admission gates.
        # Values replace complete context atoms before the restricted evaluation.
        values = {"needs.changes.result": result, "needs.native-pilot.result": pilot,
                  "github.event_name": event, "github.event.action": action,
                  "github.event.pull_request.draft": draft, "github.event.label.name": label,
                  "github.event.pull_request.labels.*.name": list(labels),
                  "inputs.sdk_linux_only": sdk_only, "inputs.current_source_lane": current_source_lane}
        for name in ("native_clients", "remaining_clients", "live_clients", "live_cross_platform_clients"):
            values["needs.changes.outputs." + name] = selection
        expression = expression.strip().removeprefix("${{").removesuffix("}}").strip()
        for key in sorted(values, key=len, reverse=True):
            expression = expression.replace(key, repr(values[key]))
        expression = expression.replace("!cancelled()", repr(not cancelled))
        expression = re.sub(r"\bfalse\b", "False", expression)
        expression = re.sub(r"\btrue\b", "True", expression)
        expression = expression.replace("!inputs", "not inputs")
        expression = expression.replace("!True", "not True").replace("!False", "not False")
        expression = expression.replace("&&", " and ").replace("||", " or ")
        return eval(expression, {"__builtins__": {}, "fromJSON": json.loads,
                                 "contains": lambda items, item: item in items}, {})

    def test_classifier_survives_windows_launch_transport(self):
        run, write_text = subprocess.run, Path.write_text

        def windows_write_text(path, data, encoding=None, errors=None, newline=None):
            # Model Windows defaults while honoring an explicit LF newline.
            return write_text(path, data, encoding=encoding, errors=errors,
                              newline="\r\n" if newline is None else newline)

        def windows_transport(args, **kwargs):
            # Model the launcher argument limit and Windows text stdin newline
            # conversion while still executing the real classifier in Bash.
            if isinstance(kwargs.get("input"), str):
                kwargs["input"] = kwargs["input"].replace("\n", "\r\n")
            return run([arg[:8192] for arg in args], **kwargs)

        with patch.object(subprocess, "run", side_effect=windows_transport), \
                patch.object(Path, "write_text", windows_write_text):
            self.assertEqual(self.classify(["scripts/project_native_cursor_acquisition.py", "docs/archive.md"]), {
                "native_clients": [], "remaining_clients": ["cursor"], "live_clients": [],
                "live_cross_platform_clients": self.full_cross_platform})

    def test_expanded_isolated_inputs_preserve_scoped_selection(self):
        cases = [
            (["scripts/project_native_cursor_acquisition.py"], [], ["cursor"], [], self.full_cross_platform),
            (["scripts/claude_darwin_metadata.py"], [], ["kiro"], [], self.full_cross_platform),
            (["scripts/test_claude_darwin_metadata.py"], [], ["kiro"], [], self.full_cross_platform),
            (["scripts/devin_structured_inventory_admission.py"], [], ["windsurf"], [], self.full_cross_platform),
            (["scripts/test_devin_structured_inventory_admission.py"], [], ["windsurf"], [], self.full_cross_platform),
            (["scripts/codex_plugin_retention_audit.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/test_codex_plugin_retention_audit.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/native_client_research.py"], self.full_native, self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/project_native_research.py"], [], self.full_remaining, [], self.full_cross_platform),
            (["scripts/native_client_draft.py"], self.full_native, self.full_remaining, [], self.full_cross_platform),
            (["cli/internal/agentpluginscli/install_report.go"], self.full_native, self.full_remaining, [], self.full_cross_platform),
            (["cli/cmd/agentplugins/compose.go"], self.full_native, self.full_remaining, [], self.full_cross_platform),
            (["install/integrationctl/agentplugins/installer/types.go"], self.full_native, self.full_remaining, [], self.full_cross_platform),
            (["scripts/windows_owned_job.py"], [], [], self.full_live, self.full_cross_platform),
            (["scripts/test_live_install_audit_components.py"], [], [], self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_support.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_gemini.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_copilot.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_pi.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_qoder.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_marketing_receipts.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_marketing_native_cleanup.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_source_evidence.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_native_ownership.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_claude_retirement.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_windows_custody.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/live_install_audit_env_codex_sqlite.py"], [], self.full_remaining, self.full_live, self.full_cross_platform),
            (["scripts/devin_project_auto_install_e2e.py"], [], ["windsurf"], [], self.full_cross_platform),
            (["scripts/prepare-codex-linux-sandbox.sh"], self.full_native, ["chatgpt"], ["codex"], []),
            (["scripts/qoder_prepared_skill_audit.py"], [], [], ["qoder"], ["qoder"]),
            (["install/integrationctl/agentplugins/clients/claude/config.go"], ["claude"], self.full_remaining, [], self.full_cross_platform),
            (["scripts/project_native_cursor_acquisition.py", "docs/archive.md"], [], ["cursor"], [], self.full_cross_platform),
            (["docs/archive.md", "scripts/project_native_cursor_acquisition.py"], [], ["cursor"], [], self.full_cross_platform),
            (["scripts/project_native_cursor_acquisition.py", "scripts/claude_darwin_metadata.py"], [], ["cursor", "kiro"], [], self.full_cross_platform),
            (["scripts/claude_darwin_metadata.py", "scripts/project_native_cursor_acquisition.py"], [], ["cursor", "kiro"], [], self.full_cross_platform),
            ([".github/workflows/pr-changes.yml"], self.full_native, self.full_remaining, self.full_live, self.full_cross_platform),
        ]
        for files, native, remaining, live, cross_platform in cases:
            with self.subTest(files=files):
                self.assertEqual(self.classify(files), {"native_clients": native,
                    "remaining_clients": remaining, "live_clients": live,
                    "live_cross_platform_clients": cross_platform})

    def test_classifier_unsafe_or_unavailable_inputs_stay_full(self):
        for kwargs in ({"fail": True}, {"changed": 3000}, {"changed": 1},
                       {"event": "workflow_dispatch"}, {"event": "schedule"}):
            with self.subTest(kwargs=kwargs):
                self.assertEqual(self.classify([], **kwargs), {"native_clients": self.full_native,
                    "remaining_clients": self.full_remaining, "live_clients": self.full_live,
                    "live_cross_platform_clients": self.full_cross_platform})
        for path in ("docs/unsafe\tname.md", "docs/unsafe\rname.md"):
            with self.subTest(path=path):
                self.assertEqual(self.classify([path]), {
                    "native_clients": self.full_native, "remaining_clients": self.full_remaining,
                    "live_clients": self.full_live, "live_cross_platform_clients": self.full_cross_platform})

    def test_classifier_dependency_is_watched_by_all_three_callers(self):
        for workflow, body in self.workflows.items():
            if workflow == "pr-changes.yml":
                continue
            with self.subTest(workflow=workflow):
                events = body.split("\npermissions:", 1)[0]
                self.assertIn("      - '.github/workflows/pr-changes.yml'\n", events)

    def test_isolated_live_helpers_trigger_and_select_their_consumers(self):
        events = self.workflows["live-install-audit.yml"].split("  workflow_dispatch:", 1)[0]
        for path, remaining, live in (
            ("scripts/qoder_skill_diagnostic.py", [], ["qoder"]),
            ("scripts/grok_project_skill_audit.py", ["grok"], ["copilot"]),
        ):
            with self.subTest(path=path):
                self.assertIn("      - '" + path + "'\n", events)
                self.assertEqual(self.classify([path]), {
                    "native_clients": [], "remaining_clients": remaining, "live_clients": live,
                    "live_cross_platform_clients": live})

    def test_kiro_boundary_watches_imported_python_dependencies(self):
        body = (WORKFLOW.parent / "kiro-acp-boundary.yml").read_text()
        events = body.split("  workflow_dispatch:", 1)[0]
        for path in ("scripts/project_native_service.py", "scripts/project_native_kiro_auth.py",
                     "scripts/native_client_draft.py"):
            with self.subTest(path=path):
                self.assertIn("      - '" + path + "'\n", events)
        for path in ("install/integrationctl/adapters/process/**", "install/integrationctl/ports/**"):
            self.assertIn("      - '" + path + "'\n", events)

    def test_grok_contracts_provision_pinned_yaml_before_import(self):
        body = self.job("live-install-remaining-clients.yml", "remaining-client-install")
        setup = body.index("      - name: Set up Python for Grok audit contracts")
        install = body.index("      - name: Install pinned Grok audit parser")
        tests = body.index("      - name: Verify bounded pretrusted Grok diagnostic contracts")
        self.assertLess(setup, install)
        self.assertLess(install, tests)
        self.assertIn("actions/setup-python@ece7cb06caefa5fff74198d8649806c4678c61a1", body[setup:install])
        self.assertIn("python-version: '3.12'", body[setup:install])
        self.assertIn("id: grok-audit-python", body[setup:install])
        interpreter = "GROK_AUDIT_PYTHON: ${{ steps.grok-audit-python.outputs.python-path }}"
        self.assertIn(interpreter, body[install:tests])
        self.assertIn('"$GROK_AUDIT_PYTHON" -m pip install PyYAML==6.0.3', body[install:tests])
        audit = body.split("      - name: Run real acquisitions and report every source and outcome", 1)[1]
        audit = audit.split("      - name:", 1)[0]
        self.assertIn(interpreter, audit)
        binding = audit.index('audit_python="$GROK_AUDIT_PYTHON"')
        self.assertGreater(binding, audit.rindex("export PATH="))
        self.assertIn('audit_python=python3', audit[:binding])
        self.assertIn('if [[ "$AUDIT_TARGET" == grok ]]; then', audit[:binding])
        self.assertIn('import yaml; raise SystemExit(yaml.__version__ != "6.0.3")', audit[binding:])
        self.assertIn('"$audit_python" scripts/live-install-audit.py', audit[binding:])
        for step in (body[setup:install], body[install:tests]):
            self.assertIn("if: ${{ matrix.target == 'grok' }}", step)

    def test_matrix_admission_skips_empty_but_failure_uses_full_even_with_partial_outputs(self):
        for workflow, job, full in (
            ("agentplugins-native-clients.yml", "native-client", self.full_native),
            ("live-install-audit.yml", "real-native-cli-matrix", self.full_live),
            ("live-install-remaining-clients.yml", "remaining-client-install", self.full_remaining),
            ("live-install-audit.yml", "cross-platform-native", self.full_cross_platform),
        ):
            body = self.job(workflow, job)
            condition = re.search(r"(?m)^    if: (.+)$", body)[1]
            matrix = re.search(r"(?m)^        (?:client|target): (\$\{\{.+\}\})$", body)[1]
            self.assertIn("!cancelled()", condition)  # overrides implicit success() after needs failure
            for result, selection, admitted, expected in (
                ("success", "[]", False, []),
                ("success", json.dumps(full[:1]), True, full[:1]),
                ("failure", "", True, full),
                ("failure", "[]", True, full),
                ("failure", json.dumps(full[:1]), True, full),
            ):
                with self.subTest(workflow=workflow, result=result, selection=selection):
                    self.assertEqual(self.expression(condition, result=result, selection=selection), admitted)
                    self.assertEqual(self.expression(matrix, result=result, selection=selection), expected)
                    self.assertFalse(self.expression(condition, result=result, selection=selection, cancelled=True))
            if job == "real-native-cli-matrix":
                for pilot in ("failure", "cancelled", "skipped"):
                    self.assertFalse(self.expression(condition, result="failure", pilot=pilot))
            with self.assertRaises(json.JSONDecodeError):
                self.expression(matrix, result="success", selection="{malformed")

    def test_live_pilot_and_historical_smoke_preserve_real_prerequisite_and_event_policy(self):
        body = self.job("live-install-audit.yml", "native-pilot")
        condition = re.search(r"(?m)^    if: (.+)$", body)[1]
        self.assertIn("!cancelled()", condition)
        for result in ("success", "failure"):
            self.assertTrue(self.expression(condition, result=result, selection="[]"))
            self.assertFalse(self.expression(condition, result=result, cancelled=True))
            self.assertFalse(self.expression(condition, result=result, draft=True))
            self.assertFalse(self.expression(condition, result=result, action="labeled", label="unrelated"))
            self.assertTrue(self.expression(condition, result=result, draft=True, action="labeled",
                                            label="ci:full", labels=("ci:full",)))
        smoke = self.job("live-install-audit.yml", "published-cli-smoke")
        self.assertIn("    needs: native-pilot\n", smoke)
        self.assertNotRegex(smoke, r"(?m)^    if:")
        remaining = self.job("live-install-remaining-clients.yml", "remaining-client-install")
        condition = re.search(r"(?m)^    if: (.+)$", remaining)[1]
        for kwargs in ({"draft": True}, {"action": "labeled", "label": "unrelated"}):
            self.assertFalse(self.expression(condition, result="failure", **kwargs))
        self.assertTrue(self.expression(condition, result="failure", draft=True, action="labeled",
                                        label="ci:full", labels=("ci:full",)))

    def test_current_source_cross_platform_native_lifecycle_is_tier_gated(self):
        body = self.job("live-install-audit.yml", "cross-platform-native")
        pilot = self.job("live-install-audit.yml", "native-pilot")
        tier_gate = ("(github.event_name != 'pull_request' || "
                     "(github.event.action != 'labeled' || "
                     "(github.event.label.name == 'ci:full' && github.event.pull_request.draft == true)) && "
                     "(github.event.pull_request.draft == false || "
                     "contains(github.event.pull_request.labels.*.name, 'ci:full')))")
        self.assertEqual(re.search(r"(?m)^    if: (.+)$", body)[1],
                         "${{ !cancelled() && (needs.changes.result != 'success' || "
                         "needs.changes.outputs.live_cross_platform_clients != '[]') && " + tier_gate + " }}")
        # The dedicated manual Cline lane bypasses the broad pilot, while
        # both jobs retain exactly the same PR-tier and cancellation gates.
        self.assertEqual(re.search(r"(?m)^    if: (.+)$", pilot)[1],
                         "${{ !cancelled() && (github.event_name != 'workflow_dispatch' || "
                         "inputs.current_source_lane != 'cline-windows') && " + tier_gate + " }}")
        manual_cline = ("github.event_name == 'workflow_dispatch' && "
                        "inputs.current_source_lane == 'cline-windows'")
        self.assertEqual(re.search(r"(?m)^        os: (.+)$", body)[1],
                         "${{ fromJSON(" + manual_cline +
                         " && '[\"windows-2025\"]' || '[\"macos-15\",\"windows-2025\"]') }}")
        self.assertEqual(re.search(r"(?m)^        target: (.+)$", body)[1],
                         "${{ fromJSON(" + manual_cline +
                         " && '[\"cline\"]' || needs.changes.result == 'success' && "
                         "needs.changes.outputs.live_cross_platform_clients || "
                         "'[\"gemini\",\"copilot\",\"cline\",\"qoder\",\"kimi\"]') }}")
        manual = {"event": "workflow_dispatch", "current_source_lane": "cline-windows", "result": "skipped"}
        self.assertTrue(self.expression(re.search(r"(?m)^    if: (.+)$", body)[1], **manual))
        for axis, expected in (("os", ["windows-2025"]), ("target", ["cline"])):
            matrix = re.search(r"(?m)^        " + axis + r": (.+)$", body)[1]
            self.assertEqual(self.expression(matrix, **manual), expected)
        self.assertIn("runs-on: ${{ matrix.os }}", body)
        bootstrap = body.split("        id: native-install\n", 1)[1].split("\n      - name:", 1)[0]
        pins = {"gemini": "@google/gemini-cli@0.66.0", "copilot": "@github/copilot@1.0.105",
                "cline": "cline@3.0.74", "qoder": "@qoder-ai/qodercli@1.1.81"}
        branches = re.findall(r"(?m)^            ([a-z]+)\) npm install --global ([^\s;]+) ;;$", bootstrap)
        self.assertEqual(len(branches), len(pins))
        self.assertEqual(dict(branches), pins)
        self.assertIn('case "$TARGET" in', bootstrap)
        self.assertIn("            *) exit 2 ;;", bootstrap)
        self.assertIn("go build -trimpath -ldflags='-X main.version=0.1.115'", body)
        self.assertIn('kinds = {"qoder": ("plugin",), "kimi": ("skill",)}.get(target, ("plugin", "skill"))', body)
        self.assertIn('npm install --global @moonshot-ai/kimi-code@2.3.2', bootstrap)
        self.assertIn('pathlib.Path(found).resolve() == expected', bootstrap)
        provision = body.split("      - name: Provision SHA-pinned genuine Windows Kimi executable", 1)[1].split("      - name:", 1)[0]
        self.assertIn("if: matrix.target == 'kimi' && runner.os == 'Windows'", provision)
        self.assertIn('matrix["PINS"]["windows-amd64"]["kimi"]', provision)
        self.assertIn('matrix["provision"](pin, directory, "kimi")', provision)
        self.assertIn('GH_TOKEN:', provision)
        self.assertNotIn('GH_TOKEN:', bootstrap)
        events = self.workflows["live-install-audit.yml"].split("  workflow_dispatch:", 1)[0]
        for path in ("scripts/run-native-client-matrix.py", "scripts/native_client_draft.py"):
            self.assertIn("      - '" + path + "'\n", events)
        self.assertIn('for kind in kinds:', body)
        self.assertIn('report.get("passed") == 1', body)
        self.assertIn('rows[0].get("status") == "passed"', body)
        self.assertIn('("repeat_verified", "removal_verified", "sentinels_preserved")', body)
        self.assertIn("AUDIT_VENDOR_OUTCOME: ${{ steps.native-install.outcome }}", body)
        self.assertNotIn("continue-on-error:", body)
        self.assertIn("if: always()", body)

    def test_cross_platform_native_reports_are_independent_and_source_bound(self):
        import hashlib
        import platform
        import sys

        body = self.job("live-install-audit.yml", "cross-platform-native")
        proof_step = body.split("      - name: Prove real plugin and Skill lifecycle independently on this host", 1)[1]
        program = textwrap.dedent(proof_step.split("python - <<'PY'\n", 1)[1].split("\n          PY", 1)[0])
        fixture = Path("tests/live-install/fixtures.json")
        fixture_bytes = (WORKFLOW.parents[2] / fixture).read_bytes()
        fixtures = json.loads(fixture_bytes)
        fixture_digest = hashlib.sha256(fixture_bytes).hexdigest()
        original_read_bytes = Path.read_bytes

        def read_bytes(path):
            return fixture_bytes if path == fixture else original_read_bytes(path)

        for problem in (None, "cli-mutated", "missing", "malformed", "shape", "launch", "exit", "head", "run", "architecture",
                        "source", "index", "count", "prepared", "sentinel", "qoder", "qoder-unregistered", "qoder-remnant",
                        "kimi", "kimi-not-ready", "kimi-unpinned", "kimi-bytes", "kimi-wrong-pin", "kimi-ready-numeric",
                        "kimi-windows", "kimi-windows-binary-mismatch", "kimi-windows-path-mismatch",
                        "kimi-windows-mutated", "kimi-windows-report-path",
                        "kimi-windows-scratch-missing", "kimi-windows-scratch-file",
                        "copilot", "copilot-wrong-pin", "copilot-extra-component", "copilot-prerelease"):
            with self.subTest(problem=problem), TemporaryDirectory() as temporary:
                root = Path(temporary)
                windows = bool(problem and problem.startswith("kimi-windows"))
                host = "win32" if windows else "darwin"
                (root / ("agentplugins-source.exe" if windows else "agentplugins-source")).write_bytes(b"inert test binary")
                target = next((client for client in ("qoder", "kimi", "copilot") if problem and problem.startswith(client)), "cline")
                pin = {"qoder": "1.1.81", "cline": "3.0.74", "kimi": "2.3.2", "copilot": "1.0.105"}[target]
                runner_env = {"RUNNER_OS": "Windows" if windows else "macOS", "RUNNER_ENVIRONMENT": "github-hosted",
                       "GITHUB_SHA": "a" * 40, "AUDIT_PR_HEAD_SHA": "b" * 40, "GITHUB_RUN_ID": "123",
                       "TARGET": target, "RUNNER_TEMP": temporary, "AUDIT_VENDOR_OUTCOME": "success"}
                # Keep the artifact/CLI directory separate from the audit subprocess scratch.
                scratch = root / "native-scratch"
                if windows:
                    if problem == "kimi-windows-scratch-file":
                        scratch.write_bytes(b"not a directory")
                    else:
                        scratch.mkdir()
                runner_env["AUDIT_NATIVE_SCRATCH"] = "" if problem == "kimi-windows-scratch-missing" else str(scratch)
                runner_env.update({key: temporary for key in ("TEMP", "TMP", "TMPDIR")})
                architecture = platform.machine()
                binary = root.resolve() / "verified-kimi/kimi.exe"
                if windows:
                    binary.parent.mkdir()
                    binary.write_bytes(b"inert Kimi fixture")
                    (binary.parent / "provenance.json").write_text(json.dumps({
                        "version": "@moonshot-ai/kimi-code@2.3.2",
                        "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
                    }), encoding="utf-8")
                    if problem == "kimi-windows-binary-mismatch":
                        binary.write_bytes(b"replaced fixture")
                attempts = []

                def audit(argv, *, check, env):
                    self.assertIs(check, False)
                    self.assertEqual(Path(argv[argv.index("--cli") + 1]).parent, root)
                    self.assertEqual(Path(argv[argv.index("--report-dir") + 1]), root / "cross-platform-proof")
                    for key in ("RUNNER_TEMP", "TEMP", "TMP", "TMPDIR"):
                        self.assertEqual(env[key], str(scratch) if windows else temporary)
                        self.assertEqual(os.environ[key], temporary)
                    for key in ("GITHUB_SHA", "AUDIT_PR_HEAD_SHA", "GITHUB_RUN_ID", "TARGET"):
                        self.assertEqual(env[key], runner_env[key])
                    kind = argv[argv.index("--kind") + 1]
                    attempts.append(kind)
                    path = Path(argv[argv.index("--report-dir") + 1]) / f"{target}-{kind}.json"
                    cases = fixtures["plugin_aliases"] if kind == "plugin" else fixtures["skills"]
                    row = {"target": target, "kind": kind, "index": 0,
                           "source": cases[0] if kind == "plugin" else cases[0]["source"], "status": "passed",
                           "repeat_verified": True, "removal_verified": True, "sentinels_preserved": True}
                    report = {"github_sha": runner_env["GITHUB_SHA"], "pr_head_sha": runner_env["AUDIT_PR_HEAD_SHA"],
                              "github_run_id": runner_env["GITHUB_RUN_ID"], "platform": host,
                              "architecture": architecture, "fixture_sha256": fixture_digest,
                              "target": target, "kind": kind, "fixture_count": len(cases),
                              "cli_version": {"status": "reported", "value": "agentplugins 0.1.115", "exit_code": 0},
                              "client_version": {"status": "reported", "value": pin, "exit_code": 0},
                              "cases_attempted": 1, "passed": 1, "results": [row]}
                    if target == "copilot":
                        version = {"copilot-wrong-pin": "1.0.106", "copilot-extra-component": pin + ".1",
                                   "copilot-prerelease": pin + "-dev"}.get(problem, pin)
                        report["client_version"]["value"] = f"GitHub Copilot CLI {version}.\nRun 'copilot update' to check for updates."
                    if target == "qoder":
                        row["qoder_native_after_repeat"] = {"status": "unqualified-list" if problem == "qoder-unregistered" else "registered"}
                        row["qoder_native_after_remove"] = {"status": "registered" if problem == "qoder-remnant" else "absent"}
                    if target == "kimi":
                        row["public_skill_ready"] = {"after-add": True, "repeat-add": problem != "kimi-not-ready"}
                        row["lock_exact_source_pinned"] = problem != "kimi-unpinned"
                        row["skill_bytes_match"] = problem != "kimi-bytes"
                        if problem == "kimi-wrong-pin":
                            report["client_version"]["value"] = "2.3.2-dev"
                        if problem == "kimi-ready-numeric":
                            row["public_skill_ready"]["repeat-add"] = 1
                        if windows:
                            report["client_binary"] = str(binary)
                            if problem == "kimi-windows-report-path":
                                report["client_binary"] = str(binary.with_name("other.exe"))
                            if problem == "kimi-windows-mutated":
                                binary.write_bytes(b"changed during audit")
                    if kind == "plugin":
                        if problem == "cli-mutated":
                            Path(argv[argv.index("--cli") + 1]).write_bytes(b"replaced CLI")
                        if problem == "launch":
                            raise OSError("inert launch failure")
                        if problem == "exit":
                            return subprocess.CompletedProcess(argv, 1)
                        if problem == "missing":
                            return subprocess.CompletedProcess(argv, 0)
                        if problem == "malformed":
                            path.write_text("{", encoding="utf-8")
                            return subprocess.CompletedProcess(argv, 0)
                        if problem == "shape":
                            report["results"] = [None]
                        elif problem == "head":
                            report["pr_head_sha"] = "c" * 40
                        elif problem == "run":
                            report["github_run_id"] = "456"
                        elif problem == "architecture":
                            report["architecture"] = "wrong"
                        elif problem == "source":
                            row["source"] = "foreign"
                        elif problem == "index":
                            row["index"] = 1
                        elif problem == "count":
                            report["passed"] = True
                        elif problem == "prepared":
                            row["status"] = "prepared-lifecycle-passed"
                        elif problem == "sentinel":
                            row["sentinels_preserved"] = False
                    path.write_text(json.dumps(report), encoding="utf-8")
                    return subprocess.CompletedProcess(argv, 0)

                with (patch.dict(os.environ, runner_env), patch.object(sys, "platform", host),
                      patch("platform.machine", return_value=architecture),
                      patch("shutil.which", return_value=str(binary.with_name("other.exe") if problem == "kimi-windows-path-mismatch" else binary)),
                      patch.object(Path, "read_bytes", read_bytes),
                      patch("subprocess.check_output", side_effect=["a" * 40, "c" * 40, ""]),
                      patch("subprocess.run", side_effect=audit)):
                    if problem in (None, "qoder", "kimi", "kimi-windows", "copilot"):
                        exec(compile(program, "<native-audit-workflow>", "exec"), {})
                    elif problem in ("kimi-windows-binary-mismatch", "kimi-windows-path-mismatch"):
                        with self.assertRaisesRegex(SystemExit, "Kimi Windows binary provenance differs"):
                            exec(compile(program, "<native-audit-workflow>", "exec"), {})
                        self.assertEqual(attempts, [])
                        refusal = json.loads((root / "cross-platform-proof/refusal.json").read_text(encoding="utf-8"))
                        self.assertEqual(refusal["status"], "refused")
                        self.assertEqual(refusal["check"], "kimi-windows-binary-provenance")
                        self.assertIs(refusal["binary_verified"], False)
                        self.assertEqual(refusal["github_sha"], runner_env["GITHUB_SHA"])
                        self.assertFalse((root / "cross-platform-proof/source.json").exists())
                        continue
                    elif problem in ("kimi-windows-scratch-missing", "kimi-windows-scratch-file"):
                        with self.assertRaisesRegex(SystemExit, "Verified NTFS native scratch missing"):
                            exec(compile(program, "<native-audit-workflow>", "exec"), {})
                        self.assertEqual(attempts, [])
                        self.assertFalse((root / "cross-platform-proof" / f"{target}-skill.json").exists())
                        continue
                    else:
                        with self.assertRaisesRegex(SystemExit, "skill:" if target == "kimi" else "plugin:"):
                            exec(compile(program, "<native-audit-workflow>", "exec"), {})
                self.assertEqual(attempts, ["plugin"] if problem == "cli-mutated" else
                                 {"qoder": ["plugin"], "kimi": ["skill"]}.get(target, ["plugin", "skill"]))
                self.assertEqual((root / "cross-platform-proof" / f"{target}-skill.json").is_file(),
                                 target != "qoder" and problem != "cli-mutated")

    def test_native_label_events_preserve_qualification(self):
        workflow = self.workflows["agentplugins-native-clients.yml"]
        concurrency = workflow.split("concurrency:\n", 1)[1].split("\njobs:", 1)[0]
        real_event = "github.event_name == 'pull_request' && (github.event.action != 'labeled' || (github.event.label.name == 'ci:full' && github.event.pull_request.draft == true))"
        self.assertIn(real_event + " && github.event.pull_request.number", concurrency)
        self.assertIn("(" + real_event + ") || github.event_name == 'push'", concurrency)
        for job in ("native-client", "opencode-v2-project"):
            condition = re.search(r"(?m)^    if: (.+)$", self.job("agentplugins-native-clients.yml", job))[1]
            for draft, action, label, labels, admitted in (
                (False, "labeled", "triage", ("triage",), False),
                (False, "labeled", "ci:full", ("ci:full",), False),
                (True, "labeled", "triage", ("ci:full", "triage"), False),
                (True, "labeled", "ci:full", ("ci:full",), True),
                (True, "synchronize", "", ("ci:full",), True),
                (True, "synchronize", "", (), False),
                (False, "ready_for_review", "", (), True),
            ):
                with self.subTest(job=job, draft=draft, action=action, label=label):
                    self.assertEqual(self.expression(condition, selection='["opencode"]', draft=draft,
                                                    action=action, label=label, labels=labels), admitted)
                    event_replaces = action != "labeled" or (label == "ci:full" and draft)
                    self.assertEqual(bool(self.expression(real_event, draft=draft, action=action,
                                                          label=label, labels=labels)), event_replaces)

    def test_opencode_v2_admission_preserves_selection_and_failure_fallback(self):
        body = self.job("agentplugins-native-clients.yml", "opencode-v2-project")
        condition = re.search(r"(?m)^    if: (.+)$", body)[1]
        for result, selection, admitted in (
            ("success", "[]", False), ("success", '["claude"]', False),
            ("success", '["opencode"]', True), ("failure", '["claude"]', True),
        ):
            with self.subTest(result=result, selection=selection):
                self.assertEqual(self.expression(condition, result=result, selection=selection), admitted)
                self.assertFalse(self.expression(condition, result=result, selection=selection, cancelled=True))
                self.assertFalse(self.expression(condition, result=result, selection=selection,
                                                 event="workflow_dispatch", sdk_only=True))


if __name__ == "__main__":
    unittest.main()
