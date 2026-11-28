"""Verify the immutable source, then run focused or counterfactual Gemini tests."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

BASE = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
BASE_TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
PACKAGE = "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/gemini"
PREFIX = "install/integrationctl/agentplugins/clients/gemini/"
ROOT = Path(__file__).resolve().parent

def require(value, reason):
    if not value:
        raise RuntimeError(reason)

def git(root, *args):
    return subprocess.check_output(["git", "-C", str(root), *args], timeout=30, text=True).strip()

def verify_source(root, manifest, candidate):
    expected_head = manifest["candidate_commit"] if candidate else BASE
    expected_tree = manifest["candidate_tree"] if candidate else BASE_TREE
    require(git(root, "rev-parse", "HEAD") == expected_head, "exact source HEAD")
    require(git(root, "rev-parse", "HEAD^{tree}") == expected_tree, "exact source tree")
    require(not git(root, "status", "--porcelain", "--untracked-files=all"), "initial source cleanliness")
    if candidate:
        require(git(root, "show", "-s", "--format=%P", "HEAD").split() == [BASE], "single exact merged-source parent")
        changed = git(root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD").splitlines()
        require(set(changed) == set(manifest["files"]), "exact eight-file source delta")
        for name, blob in manifest["files"].items():
            require(git(root, "rev-parse", "HEAD:" + name) == blob, "candidate blob " + name)
        for name, blob in manifest["unchanged_e2e_files"].items():
            require(git(root, "rev-parse", "HEAD:" + name) == blob, "unchanged E2E oracle " + name)
    return {"head": expected_head, "tree": expected_tree, "parent": git(root, "show", "-s", "--format=%P", "HEAD")}

def execute_test(root, mode, race):
    command = ["go", "test", "-count=1", "-timeout=8m", "-json"]
    if race:
        require(subprocess.check_output(["go", "env", "CGO_ENABLED"], cwd=root, text=True).strip() == "1", "race requires CGO")
        command.append("-race")
    if mode == "counterfactual":
        command += ["-run", "^TestGeminiSkillsInventorySettlesOnlyCleanOrphan$/^settled$"]
    command.append("./agentplugins/clients/gemini")
    result = subprocess.run(command, cwd=root / "install" / "integrationctl", stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=540)
    require(len(result.stdout) <= 8388608 and len(result.stderr) <= 1048576, "bounded test output")
    sys.stdout.write(result.stdout.decode("utf-8"))
    sys.stdout.write(result.stderr.decode("utf-8"))
    sys.stdout.flush()
    events = [json.loads(line) for line in result.stdout.decode("utf-8").splitlines() if line.strip()]
    tests = [event for event in events if event.get("Test")]
    packages = [event for event in events if not event.get("Test") and event.get("Action") in {"pass", "fail"}]
    require(len(packages) == 1 and packages[0].get("Package") == PACKAGE, "one actual package outcome")
    if mode == "counterfactual":
        target = "TestGeminiSkillsInventorySettlesOnlyCleanOrphan/settled"
        require(result.returncode != 0 and packages[0]["Action"] == "fail", "original source must fail regression")
        require(any(event.get("Test") == target and event.get("Action") == "fail" for event in tests), "meaningful regression failure")
        output = "".join(event.get("Output", "") for event in events)
        require("mode=settled calls=1" in output and "err=<nil>" in output, "original one-call stale inventory failure")
        require(b"[build failed]" not in result.stdout + result.stderr, "compile failure is not a regression witness")
    else:
        require(result.returncode == 0 and packages[0]["Action"] == "pass", "whole Gemini package success")
        require(not any(event.get("Action") == "fail" for event in tests), "no failed test node")
        required = {
            "TestGeminiSkillsInventorySettlesOnlyCleanOrphan",
            "TestGeminiLeaseEmptinessRestartsHeldEnumeration",
            "TestGeminiSettlementRejectsChangedRootOrLease",
            "TestGeminiOtherInventoryDoesNotEnterSettlement",
            "TestGeminiSettlementRejectsSymlinkLease",
            "TestGeminiColdProfileRejectsNativeCreatedAlias",
            "TestGeminiRemovedLeaseFinalObservation",
        }
        require(required <= {event.get("Test") for event in tests if event.get("Action") in {"pass", "skip"}}, "all focused contract roots ran")
        mandatory_passes = {
            "TestGeminiSkillsInventorySettlesOnlyCleanOrphan/settled",
            "TestGeminiSkillsInventorySettlesOnlyCleanOrphan/cold-settled",
            "TestGeminiRemovedLeaseFinalObservation/removed",
            "TestGeminiRemovedLeaseFinalObservation/renamed",
            "TestGeminiPreparedSetupRequiresExactSupportedSkillProject",
        }
        if sys.platform == "darwin":
            mandatory_passes.add("TestGeminiRemovedLeaseFinalObservation/renamed-then-removed")
        require(mandatory_passes <= {event.get("Test") for event in tests if event.get("Action") == "pass"}, "platform regression cases passed without skips")
    return {
        "mode": mode, "command": command, "exit_code": result.returncode,
        "stdout_bytes": len(result.stdout), "stdout_sha256": hashlib.sha256(result.stdout).hexdigest(),
        "stderr_bytes": len(result.stderr), "stderr_sha256": hashlib.sha256(result.stderr).hexdigest(),
        "run_nodes": sum(event.get("Action") == "run" for event in tests),
        "pass_nodes": sum(event.get("Action") == "pass" for event in tests),
        "skip_nodes": [event["Test"] for event in tests if event.get("Action") == "skip"],
        "failed_nodes": [event["Test"] for event in tests if event.get("Action") == "fail"],
        "package_elapsed": packages[0].get("Elapsed"),
    }

parser = argparse.ArgumentParser()
parser.add_argument("--source", required=True, type=Path)
parser.add_argument("--control", type=Path)
parser.add_argument("--race", action="store_true")
parser.add_argument("--identity-only", action="store_true")
parser.add_argument("--receipt", type=Path)
args = parser.parse_args()
manifest_bytes = (ROOT / "manifest.json").read_bytes()
manifest = json.loads(manifest_bytes)
require(manifest["base_commit"] == BASE and manifest["base_tree"] == BASE_TREE, "fixed merged base")
require(len(manifest["files"]) == 8 and all(name.startswith(PREFIX) for name in manifest["files"]), "eight scoped files")
source = args.source.resolve()
source_identity = verify_source(source, manifest, True)
receipt = {
    "kind": "gemini_settlement_source" if args.identity_only else "gemini_settlement_contracts",
    "source": source_identity,
    "manifest_sha256": hashlib.sha256(manifest_bytes).hexdigest(),
    "workflow_origin_commit": os.environ["GITHUB_SHA"],
    "workflow_run_id": os.environ["GITHUB_RUN_ID"],
    "workflow_run_attempt": os.environ["GITHUB_RUN_ATTEMPT"],
    "runner_os": os.environ["RUNNER_OS"],
    "runner_arch": os.environ["RUNNER_ARCH"],
    "runner_environment": os.environ.get("RUNNER_ENVIRONMENT"),
    "e2e_oracle_modified": False,
    "files": manifest["files"],
    "unchanged_e2e_files": manifest["unchanged_e2e_files"],
}
if not args.identity_only:
    require(subprocess.check_output(["go", "env", "GOVERSION"], cwd=source, timeout=30, text=True).strip() == "go1.26.11", "pinned Go toolchain")
    goroot = subprocess.check_output(["go", "env", "GOROOT"], cwd=source, timeout=30, text=True).strip()
    formatter = Path(goroot) / "bin" / ("gofmt.exe" if os.name == "nt" else "gofmt")
    unformatted = subprocess.check_output([str(formatter), "-l", *manifest["files"]], cwd=source, timeout=30)
    require(not unformatted, "all eight candidate files must pass pinned gofmt")
    receipt["formatting"] = {"status": "passed", "toolchain": "go1.26.11", "files": sorted(manifest["files"])}
    receipt["positive"] = execute_test(source, "positive", args.race)
    if args.control:
        control = args.control.resolve()
        receipt["control_source"] = verify_source(control, manifest, False)
        name = PREFIX + "native_inventory_settlement_test.go"
        target = control / name
        require(not target.exists(), "standalone control regression is new")
        shutil.copyfile(source / name, target)
        require(git(control, "hash-object", str(target)) == manifest["files"][name], "exact standalone regression bytes")
        require(git(control, "diff", "--name-only") == "", "original product implementation unchanged")
        require(git(control, "ls-files", "--others", "--exclude-standard").splitlines() == [name], "only standalone regression added to control")
        receipt["counterfactual"] = execute_test(control, "counterfactual", args.race)
    receipt["status"] = "contracts-passed"
else:
    receipt["status"] = "source-verified"
if args.receipt:
    args.receipt.parent.mkdir(parents=True, exist_ok=True)
    args.receipt.write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n", encoding="utf-8")
print(json.dumps(receipt, sort_keys=True), flush=True)
