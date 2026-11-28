"""Read-only selected Marketing artifact batch; no six-client matrix claim."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

REPO = "777genius/universal-agent-plugins"
API = "https://api.github.com"
HEAD = "17e41299d8e9161d89073fc5f6ae3ef19f62af50"
CHECKOUT = "17e41299d8e9161d89073fc5f6ae3ef19f62af50"
TREE = "c6c70563195d6f646eb03f6a174372b411e973d4"
MAIN = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
ORIGIN = "1d51c6eff9457890a960f86c7a9549abe8e6de0a"
ORIGIN_TREE = "214e4cbd47b8c3c37905d1ffd72fdae6a1f2e105"
SELECTION_MANIFEST = "65c0eeb395d9368eb1dcbbeb5f242c8997e7018fec3ce033e9f3a33dd3a48d57"
CORE = "2fb57dbb98b792063d7a459f86bbe7c97040b66a"
WORKFLOW = ".github/workflows/uap1130-claude-preflight-validation.yml"
WORKFLOW_BLOB = "47c031e125949dc32a4c07ba47e0fe4902b0028b"
RUNTIME_BRANCH = "codex/uap1130-r35-artifact-audit"
RUN = 46181799042
JOB = 141092802307
CLIENTS = {"claude"}
NATIVE_PACKAGES = {
    "codex": "@openai/codex@0.153.4",
    "claude": "@anthropic-ai/claude-code@2.1.263",
    "gemini": "@google/gemini-cli@0.66.0",
    "opencode": "opencode-ai@1.18.34",
    "copilot": "@github/copilot@1.0.105",
}
API_LIMIT, ZIP_LIMIT, LOG_LIMIT = 4 << 20, 256 << 20, 32 << 20
sys.dont_write_bytecode = True

SOURCE_FILES = {
    ".github/workflows/marketing-kit-project-release-e2e.yml": "43b74949ae4420b56dbd848f71775338e217e67d",
    "scripts/claude_cache_retirement_audit.py": "ecb56574b3e892be42cb6c79c3df346268c522c6",
    "scripts/codex_runtime_audit.py": "759b35886a434a7f17e2c36d8fd93d6a12bbe45d",
    "scripts/live-install-audit.py": "ceab34554b6851be09fae9dbc5345fdd753bd0f8",
    "scripts/marketing-kit-project-release-e2e.py": "af2ac520fbd9adee43b411864df73b0ea3b936de",
    "scripts/marketing_kit_claude_discovery.py": "7f1e14c453d7e9f8bcabcfed7bb4343343bf5743",
    "scripts/marketing_kit_claude_retirement.py": "c96774600899745327892d6e24e9a47c68c0ee2a",
    "scripts/marketing_kit_codex_profile.py": "7214510d013d7077fa0cc8adf949ec82778c9574",
    "scripts/native_client_project_artifacts.py": "bfcb69f1393b9b5671062da6e40dce54b3ea7951",
    "scripts/native_client_research.py": "c28e5f88dc26fa58efd45492b41ad899e6335605",
    "scripts/test_live_install_audit_env.py": "1d4c36f2b7e6b64233a037634a644f52013ccf7c",
    "scripts/test_marketing_kit_claude_discovery.py": "7bef17e6cadd821a1a23142d6e0db96ce9ab210c",
    "scripts/test_marketing_kit_claude_retirement.py": "0ad598ed18ba88f3e0589b191b380461c866c7b2",
    "scripts/test_marketing_kit_codex_profile.py": "37159810eb32778cee838d1ec540012c3b2da04a",
    "scripts/test_marketing_kit_codex_sqlite.py": "0f01d6fab0a0fdda7205d418797bafc6a605e947",
    "scripts/test_marketing_kit_copilot_refusal.py": "6f7516aa1e8ec435b572d93190a61ffc57743d55",
    "scripts/test_marketing_kit_peer_initialization.py": "7faacd179627922f0bc48d4a4ea317bafac9d356",
    "scripts/test_marketing_kit_policy_boundary.py": "c17da88d634165cc7de087ae275933ac997f8002"
}

def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(body):
    return hashlib.sha256(body).hexdigest()


def pairs(values):
    result = {}
    for key, value in values:
        require(key not in result, "duplicate_json_key")
        result[key] = value
    return result


def decode(body):
    return json.loads(body.decode("utf-8"), object_pairs_hook=pairs,
                      parse_constant=lambda _: require(False, "nonfinite_json"))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, msg, headers, newurl):
        return None


OPENER = urllib.request.build_opener(NoRedirect())


def response(request, limit):
    try:
        reply = OPENER.open(request, timeout=45)
    except urllib.error.HTTPError as error:
        reply = error
    try:
        status, headers = reply.code, reply.headers
        body = reply.read(limit + 1) if status == 200 else b""
        require(len(body) <= limit, "response_bound")
        return status, headers, body
    finally:
        reply.close()


def api_request(path, token):
    require(path.startswith("/repos/" + REPO + "/")
            and "?" not in path and "#" not in path, "api_path")
    return urllib.request.Request(API + path, headers={
        "Authorization": "Bearer " + token, "Accept": "application/vnd.github+json",
        "X-GitHub-Api-Version": "2022-11-28",
        "User-Agent": "uap-native-retained-byte-audit",
    })


def api(path, token):
    status, _, body = response(api_request(path, token), API_LIMIT)
    require(status == 200, "api_status")
    return decode(body)


def signed_url(url):
    parsed = urllib.parse.urlsplit(url)
    host = (parsed.hostname or "").lower()
    require(parsed.scheme == "https" and parsed.port in (None, 443)
            and parsed.username is None and parsed.password is None
            and not parsed.fragment and not any(ord(c) < 32 for c in url),
            "signed_url")
    require(any(host.endswith(suffix) for suffix in (
        ".blob.core.windows.net", ".githubusercontent.com",
        ".actions.githubusercontent.com", ".amazonaws.com")), "signed_host")


def redirected(path, token, limit):
    status, headers, _ = response(api_request(path, token), 0)
    require(status == 302, "api_download_redirect")
    location = headers.get("Location", "")
    for _ in range(4):
        signed_url(location)
        # Fresh tokenless requests: no API Authorization or cookies forwarded.
        request = urllib.request.Request(location, headers={
            "User-Agent": "uap-native-retained-byte-audit"})
        status, headers, body = response(request, limit)
        if status == 200:
            return body
        require(status in (301, 302, 303, 307, 308), "download_status")
        location = urllib.parse.urljoin(location, headers.get("Location", ""))
    raise ValueError("redirect_limit")


def git(source, *args):
    completed = subprocess.run(["git", "-C", str(source), *args], check=False,
                               stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                               timeout=20)
    require(completed.returncode == 0 and len(completed.stdout) <= API_LIMIT,
            "source_git")
    return completed.stdout.decode("utf-8").strip()


def blob_hash(body):
    return hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()


def positive(value):
    return type(value) is int and value > 0






def manifest_checks(manifest):
    require(manifest["schema_version"] == 1 and manifest["repo"] == REPO
            and manifest["head"] == HEAD and manifest["checkout"] == CHECKOUT
            and manifest["tree"] == TREE and manifest["core_blob"] == CORE
            and manifest["event"] == "push"
            and manifest["run_id"] == RUN and manifest["run_attempt"] == 1
            and manifest["runtime_workflow_commit"] == ORIGIN
            and manifest["runtime_workflow_tree"] == ORIGIN_TREE,
            "manifest_identity")
    for field in ("runtime_workflow_commit", "runtime_workflow_tree"):
        require(isinstance(manifest[field], str)
                and re.fullmatch("[0-9a-f]{40}", manifest[field]), "runtime_manifest_identity")
    require(manifest["runtime_workflow_blob"] == WORKFLOW_BLOB, "runtime_workflow_pin")
    selected = manifest["selected_clients"]
    require(isinstance(selected, list) and 0 < len(selected) <= len(CLIENTS)
            and all(isinstance(client, str) and client in CLIENTS for client in selected)
            and selected == sorted(set(selected)), "manifest_selected_clients")
    require(isinstance(manifest["lanes"], list)
            and [lane["client"] for lane in manifest["lanes"]] == selected,
            "manifest_selected_lane_order")
    clients, jobs, artifacts = set(), set(), set()
    for lane in manifest["lanes"]:
        client = lane["client"]
        require(client in CLIENTS and client not in clients, "manifest_client")
        clients.add(client)
        require(positive(lane["job_id"]) and positive(lane["artifact_id"])
                and lane["job_id"] not in jobs and lane["artifact_id"] not in artifacts,
                "manifest_lane_ids")
        jobs.add(lane["job_id"])
        artifacts.add(lane["artifact_id"])
        require(type(lane["archive_size"]) is int
                and 0 < lane["archive_size"] <= ZIP_LIMIT
                and isinstance(lane["archive_sha256"], str)
                and re.fullmatch("[0-9a-f]{64}", lane["archive_sha256"]),
                "manifest_archive")
    require(clients == set(selected), "manifest_client_coverage")


def job_steps(job, client):
    steps = job["steps"]
    require(isinstance(steps, list) and steps
            and all(step.get("status") == "completed"
                    and step.get("conclusion") in ("success", "skipped") for step in steps),
            "job_failed_or_incomplete_step")
    names = [step["name"] for step in steps]
    require(len(names) == len(set(names)), "duplicate_step")
    mandatory = {
        "Set up job",
        "Run actions/setup-node@820762786026740c76f36085b0efc47a31fe5020",
        "Check out immutable reviewed source-selection validator",
        "Check out exact two-file CI candidate",
        "Verify exact source and unchanged unique preflight coverage",
        "Install real released UAP and native client",
        "Exercise actual signed Marketing Kit and three mandatory dependencies",
        "Preserve factual outcomes including failures",
        "Complete job",
    }
    if client == "codex":
        mandatory |= {
            "Install native Codex sandbox prerequisite",
            "Verify historical npm 0.1.115 launcher abort cleanup",
            "Verify published ChatGPT target safety fences",
        }
    observed = {step["name"]: step["conclusion"] for step in steps}
    require(all(observed.get(name) == "success" for name in mandatory),
            "mandatory_Marketing_step_not_success")


def checkout_log(log, client):
    text = log.decode("utf-8")
    lines, commits = text.splitlines(), []
    for index, line in enumerate(lines[:-1]):
        if "log -1 --format=%H" in line:
            value = re.sub(r"^\d{4}-\d\d-\d\dT\S+Z ", "", lines[index + 1])
            require(re.fullmatch("[0-9a-f]{40}", value), "checkout_log_shape")
            commits.append(value)
    require(commits == [ORIGIN, CHECKOUT], "actual_checkout_log_identity")
    require("npm install --global universal-agent-plugins@0.1.116" in text
            and "TARGET: " + client in text, "released_install_lane")
    if client in NATIVE_PACKAGES:
        require("NATIVE_PACKAGE: " + NATIVE_PACKAGES[client] in text,
                "native_matrix_provisioning_pin")
    if client == "cursor":
        for value in (
            "85296944e4600a83c4b764f578d1502bf9c416db200d33a593e8f3ecabfdc294",
            "8b9198f7dde79f7e27cc83dabf3c66a93ca5303b6919719100c82f29d9498a65",
        ):
            require(value in text, "Cursor_provisioning_pin")
    if client == "opencode":
        require('opencode_version="$(timeout --kill-after=5s 25s opencode --version)"' in text
                and '[[ "$opencode_version" == 1.18.34 ]]' in text,
                "OpenCode_source_version_guard")


    found = []
    for line in lines:
        candidate = re.sub(r"^\ufeff?\d{4}-\d\d-\d\dT\S+Z ", "", line)
        if candidate.startswith("{"):
            try:
                value = decode(candidate.encode("utf-8"))
            except ValueError:
                continue
            if value.get("kind") == "claude_preflight_dedup_source_validation":
                found.append(value)
    require(len(found) == 1, "original_selection_receipt")
    selection = found[0]
    require(selection["status"] == "source-verified"
            and selection["candidate"] == {"head": HEAD, "tree": TREE, "parent": MAIN}
            and selection["manifest_sha256"] == SELECTION_MANIFEST
            and selection["changed_files"] == {
                ".github/workflows/marketing-kit-project-release-e2e.yml": SOURCE_FILES[".github/workflows/marketing-kit-project-release-e2e.yml"],
                "scripts/test_marketing_kit_claude_discovery.py": SOURCE_FILES["scripts/test_marketing_kit_claude_discovery.py"]}
            and selection["unchanged_marketing_pins"] == {
                path: pin for path, pin in SOURCE_FILES.items() if path not in (
                    ".github/workflows/marketing-kit-project-release-e2e.yml",
                    "scripts/test_marketing_kit_claude_discovery.py")}
            and selection["claude_unique_ids"] == 89 and selection["claude_id_bytes"] == 12546
            and selection["claude_id_sha256"] == "1d594ad128a4b1ca4e10eac86ae67811b27d49dd52837931677a2bb428061bcd"
            and selection["old_selected_count"] == 385 and selection["new_selected_count"] == 307
            and selection["all_unique_count"] == 307
            and selection["retirement_tests"] == 78 and selection["discovery_tests"] == 11
            and selection["genuine_fixture_selected_once"] is True
            and selection["other_six_commands_byte_identical"] is True
            and selection["test_methods_executed"] is False
            and selection["native_calls_performed"] is False
            and selection["runtime_pass_qualified"] is False, "source_selection_assertions")
    return selection


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--manifest", required=True)
    parser.add_argument("--manifest-sha256", required=True)
    parser.add_argument("--source", required=True)
    parser.add_argument("--core", required=True)
    args = parser.parse_args()
    body = Path(args.manifest).read_bytes()
    require(len(body) <= 32768 and sha(body) == args.manifest_sha256,
            "manifest_custody")
    manifest = decode(body)
    manifest_checks(manifest)
    source = Path(args.source).resolve()
    require(git(source, "rev-parse", "HEAD") == HEAD
            and git(source, "rev-parse", "HEAD^{tree}") == TREE
            and git(source, "status", "--porcelain=v1", "--untracked-files=all") == "",
            "source_checkout")
    texts = {}
    for path, expected in SOURCE_FILES.items():
        product_body = (source / path).read_bytes()
        require(len(product_body) <= API_LIMIT and blob_hash(product_body) == expected
                and git(source, "rev-parse", "HEAD:" + path) == expected,
                "canonical_source_blob")
        texts[path] = product_body.decode("utf-8")
    core = Path(args.core).resolve()
    core_body = core.read_bytes()
    require(len(core_body) <= 65536 and blob_hash(core_body) == CORE, "core_custody")
    # Import only the independently reviewed core. Product modules stay inert.
    spec = importlib.util.spec_from_file_location("Marketing_retained_core", core)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    token = os.environ.get("GH_TOKEN", "")
    require(bool(token), "read_token")
    prefix = "/repos/" + REPO
    head = api(prefix + "/git/commits/" + HEAD, token)
    synthetic = api(prefix + "/git/commits/" + CHECKOUT, token)
    require(head["sha"] == HEAD and head["tree"]["sha"] == TREE
            and synthetic["sha"] == CHECKOUT and synthetic["tree"]["sha"] == TREE
            and [parent["sha"] for parent in synthetic["parents"]] == [MAIN],
            "authenticated_head_and_synthetic_tree")
    runtime_commit = api(prefix + "/git/commits/" + manifest["runtime_workflow_commit"], token)
    require(runtime_commit["sha"] == manifest["runtime_workflow_commit"]
            and runtime_commit["tree"]["sha"] == manifest["runtime_workflow_tree"],
            "authenticated_runtime_commit_tree")
    runtime_tree = manifest["runtime_workflow_tree"]
    for name, kind in ((".github", "tree"), ("workflows", "tree"),
                       ("uap1130-claude-preflight-validation.yml", "blob")):
        listing = api(prefix + "/git/trees/" + runtime_tree, token)
        require(listing["sha"] == runtime_tree and listing.get("truncated") is False,
                "runtime_workflow_tree")
        entries = [entry for entry in listing["tree"] if entry["path"] == name]
        require(len(entries) == 1 and entries[0]["type"] == kind, "runtime_workflow_entry")
        runtime_tree = entries[0]["sha"]
    require(runtime_tree == WORKFLOW_BLOB, "authenticated_runtime_workflow_blob")
    run = api(prefix + "/actions/runs/" + str(RUN), token)
    require(run["id"] == RUN and run["head_sha"] == manifest["runtime_workflow_commit"]
            and run["repository"]["full_name"] == REPO
            and run["head_repository"]["full_name"] == REPO
            and run["path"] == WORKFLOW
            and run["run_attempt"] == manifest["run_attempt"]
            and run["event"] == manifest["event"]
            and run["head_branch"] == RUNTIME_BRANCH, "run_identity")
    receipts = []
    for lane in manifest["lanes"]:
        client = lane["client"]
        job = api(prefix + "/actions/jobs/" + str(lane["job_id"]), token)
        require(job["id"] == lane["job_id"] and job["run_id"] == RUN
                and job["head_sha"] == manifest["runtime_workflow_commit"] and job["run_attempt"] == run["run_attempt"]
                and job["id"] == JOB
                and job["name"] == "Claude / all unique preflight tests and real Project/User lifecycle (claude, @anthropic-ai/claude..."
                and job["status"] == "completed" and job["conclusion"] == "success",
                "Marketing_job_identity_or_result")
        job_steps(job, client)
        log = redirected(prefix + "/actions/jobs/" + str(lane["job_id"]) + "/logs",
                         token, LOG_LIMIT)
        selection = checkout_log(log, client)
        require(type(lane["job_log_bytes"]) is int and len(log) == lane["job_log_bytes"]
                and sha(log) == lane["job_log_sha256"], "original_log_manifest")
        artifact = api(prefix + "/actions/artifacts/" + str(lane["artifact_id"]), token)
        require(artifact["id"] == lane["artifact_id"] and artifact["expired"] is False
                and artifact["name"] == "marketing-kit-0.1.116-" + client
                and artifact["size_in_bytes"] == lane["archive_size"]
                and artifact["digest"] == "sha256:" + lane["archive_sha256"]
                and artifact["workflow_run"]["id"] == RUN
                and artifact["workflow_run"]["head_sha"] == manifest["runtime_workflow_commit"], "artifact_identity")
        archive = redirected(prefix + "/actions/artifacts/" + str(lane["artifact_id"])
                             + "/zip", token, lane["archive_size"])
        core_manifest = dict(lane, run_id=RUN, job_id=job["id"], sources=texts)
        receipt = module.audit_marketing(
            archive, {"head": HEAD, "checkout": CHECKOUT, "tree": TREE}, RUN, job["id"],
            core_manifest)
        receipt["artifact_id"] = lane["artifact_id"]
        receipt["source_selection"] = selection
        receipt["decoded_job_log_sha256"] = sha(log)
        receipt["decoded_job_log_bytes"] = len(log)
        receipt["job_steps"] = [{"name": step["name"], "conclusion": step["conclusion"]}
                                for step in job["steps"]]
        receipt["installer_authority"] = {
            "kind": "published npm UAP control", "version": "0.1.116",
            "source_CLI_build_used": False,
            "historical_0_1_115_launcher_cleanup": "separate mock-transport test" if client == "codex" else "not_applicable"}
        receipts.append(receipt)
        del archive, log
    require(git(source, "status", "--porcelain=v1", "--untracked-files=all") == "",
            "source_changed_during_audit")
    result = json.dumps({"audit_kind": "selected published Marketing retained-evidence audit batch",
                         "status": "passed", "head": HEAD, "checkout": CHECKOUT,
                         "tree": TREE, "core_blob": CORE, "manifest_sha256": sha(body),
                         "runtime_workflow_commit": manifest["runtime_workflow_commit"],
                         "runtime_workflow_tree": manifest["runtime_workflow_tree"],
                         "runtime_workflow_blob": WORKFLOW_BLOB,
                         "execution_kind": "two-file Claude CI candidate; unique preflight307; not original ee6 replay",
                         "selected_clients": manifest["selected_clients"],
                         "remaining_clients": sorted(CLIENTS - set(manifest["selected_clients"])),
                         "six_client_matrix_qualified": False,
                         "coverage": "Claude candidate only; not combined with five original-ee6 lanes",
                         "lane_count": len(receipts), "receipts": receipts}, sort_keys=True)
    require(len(result.encode("utf-8")) <= 98304, "receipt_bound")
    print(result, flush=True)


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        own_files = {
            str(Path(__file__).resolve()): "wrapper",
            str(Path(__file__).resolve().with_name("core.py")): "core",
        }
        frames = []
        frame = error.__traceback__
        while frame is not None:
            label = own_files.get(str(Path(frame.tb_frame.f_code.co_filename).resolve()))
            if label is not None:
                frames.append({"reader": label, "line": frame.tb_lineno})
            frame = frame.tb_next
        # Only fixed reader labels and line numbers; never exception data or locals.
        print(json.dumps({
            "status": "failed",
            "audit_kind": "selected published Marketing retained-evidence audit batch",
            "reader_frames": frames[-8:],
        }, sort_keys=True), flush=True)
        raise SystemExit(1)
