"""Reuse one immutable original static build for a test-only Landing candidate."""
import argparse
import hashlib
import io
import json
import os
import re
from pathlib import Path, PurePosixPath
import stat
import subprocess
import urllib.error
import urllib.parse
import urllib.request
import zipfile

REPO, API = "777genius/universal-agent-plugins", "https://api.github.com"
API_LIMIT = 4 << 20
BASE = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
BASE_TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
CANDIDATE, CANDIDATE_TREE = "c02be3588fefa74fe3b89cb6dd23a6c87fd899f0", "f2d3f329e23a3a9deb6fef3d2be9cc303b021edf"
TEST = "landing/tests/browser/skillspector-v3.spec.ts"
TEST_BLOB = "ce6a5ef503d0a8cee569e3a4bb8252af6be5f328"
RUN, JOB, ARTIFACT, SIZE = 46152361244, 141001562986, 15268369573, 119394384
DIGEST = "cf7c280dc00691c03c2194e3ff392b3a65f98f07931fe95fd99a34f588cb1226"
LOG_DIGEST = "1fcde7c3c3c536379d79ba9bcb8d18b0f20a70fcacc96c15f76213dd85306237"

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
    result = subprocess.run(["git", "-C", str(source), *args], check=True,
                            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, timeout=30)
    require(len(result.stdout) <= API_LIMIT, "git_bound")
    return result.stdout.decode("utf-8").strip()


def verify_source(source):
    require(git(source, "rev-parse", "HEAD") == CANDIDATE
            and git(source, "rev-parse", "HEAD^{tree}") == CANDIDATE_TREE
            and git(source, "show", "-s", "--format=%P", "HEAD") == BASE,
            "candidate_identity")
    require(not git(source, "status", "--porcelain=v1", "--untracked-files=all"),
            "initial_source_clean")
    require(git(source, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD").splitlines()
            == [TEST] and git(source, "rev-parse", "HEAD:" + TEST) == TEST_BLOB
            and git(source, "hash-object", TEST) == TEST_BLOB, "single_test_only_delta")
    require(not (source / "landing/.e2e-pages").exists(), "fresh_staged_destination")


def stage(archive_body, destination):
    inventory, seen, total = [], set(), 0
    with zipfile.ZipFile(io.BytesIO(archive_body)) as archive:
        require(len(archive.infolist()) <= 7000, "member_count_bound")
        for item in archive.infolist():
            require(item.orig_filename == item.filename, "zip_original_name")
            name = item.filename
            require(name and "\\" not in name and ":" not in name
                    and not any(ord(c) < 32 or ord(c) == 127 for c in name), "safe_member_name")
            directory = item.is_dir()
            canonical = name[:-1] if directory else name
            parts = canonical.split("/")
            require(not PurePosixPath(canonical).is_absolute()
                    and all(p not in ("", ".", "..") for p in parts)
                    and parts[0] in (".e2e-pages", "public") and canonical not in seen,
                    "member_layout")
            seen.add(canonical)
            kind = stat.S_IFMT(item.external_attr >> 16)
            require(kind in ((0, stat.S_IFDIR) if directory else (0, stat.S_IFREG))
                    and not item.flag_bits & 1
                    and item.compress_type in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED),
                    "member_type")
            require(0 <= item.file_size <= 128 << 20, "member_size_bound")
            total += item.file_size
            require(total <= 1 << 30, "expanded_size_bound")
            member = archive.read(item)  # CRC checked by zipfile.
            require(len(member) == item.file_size and (not directory or not member), "member_size")
            target = destination.joinpath(*parts)
            for parent in [destination, *list(target.parents)[:-1]]:
                if parent == destination or destination in parent.parents:
                    require(not parent.is_symlink(), "destination_parent_alias")
            if directory:
                require(not target.is_symlink(), "destination_directory_alias")
                target.mkdir(parents=True, exist_ok=True)
            else:
                target.parent.mkdir(parents=True, exist_ok=True)
                if target.exists() or target.is_symlink():
                    info = target.lstat()
                    require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1, "destination_file")
                flags = os.O_WRONLY | os.O_CREAT | os.O_TRUNC | getattr(os, "O_NOFOLLOW", 0)
                descriptor = os.open(target, flags, 0o600)
                with os.fdopen(descriptor, "wb") as stream:
                    require(stream.write(member) == len(member), "stage_write")
                inventory.append({"path": canonical, "bytes": len(member), "sha256": sha(member)})
    for name in seen:
        require(all(not (destination / "/".join(name.split("/")[:i])).is_file()
                    for i in range(1, len(name.split("/")))), "file_directory_collision")
    for relative in (".e2e-pages/universal-agent-plugins/index.html",
                     "public/registry/schemas/1/latest.json"):
        path = destination / relative
        require(path.is_file() and path.stat().st_size > 0, "original_staged_input")
    return {"files": len(inventory), "expanded_bytes": total,
            "member_inventory_sha256": sha(json.dumps(sorted(inventory, key=lambda x: x["path"]),
                                                     sort_keys=True, separators=(",", ":")).encode())}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--receipt", required=True, type=Path)
    args = parser.parse_args()
    source = args.source.resolve()
    verify_source(source)
    token = os.environ.get("GH_TOKEN", "")
    require(bool(token), "token_required")
    prefix = "/repos/" + REPO
    commit = api(prefix + "/git/commits/" + BASE, token)
    require(commit["sha"] == BASE and commit["tree"]["sha"] == BASE_TREE, "build_source_tree")
    run = api(prefix + "/actions/runs/" + str(RUN), token)
    require(run["id"] == RUN and run["head_sha"] == BASE and run["event"] == "push"
            and run["run_attempt"] == 1 and run["path"] == ".github/workflows/landing.yml",
            "original_build_run")
    job = api(prefix + "/actions/jobs/" + str(JOB), token)
    require(job["id"] == JOB and job["run_id"] == RUN and job["head_sha"] == BASE
            and job["run_attempt"] == 1 and job["name"] == "landing-prepare"
            and job["status"] == "completed" and job["conclusion"] == "success",
            "original_build_job")
    critical = {"Verify and stage signed registry feeds", "Check registry, lint, and generate",
                "Stage the GitHub Pages base path",
                "Upload verified site and registry inputs for browser shards"}
    passed = {step["name"] for step in job["steps"] if step["conclusion"] == "success"}
    require(critical <= passed, "original_build_steps")
    log = redirected(prefix + "/actions/jobs/" + str(JOB) + "/logs", token, 1 << 20)
    require(len(log) == 451004 and sha(log) == LOG_DIGEST, "original_build_log")
    artifact = api(prefix + "/actions/artifacts/" + str(ARTIFACT), token)
    require(artifact["id"] == ARTIFACT and artifact["name"] == "landing-static-46152361244-1"
            and artifact["size_in_bytes"] == SIZE and artifact["digest"] == "sha256:" + DIGEST
            and artifact["expired"] is False and artifact["workflow_run"]["id"] == RUN
            and artifact["workflow_run"]["head_sha"] == BASE, "original_build_artifact")
    body = redirected(prefix + "/actions/artifacts/" + str(ARTIFACT) + "/zip", token, SIZE)
    require(len(body) == SIZE and sha(body) == DIGEST, "original_archive_bytes")
    staged = stage(body, source / "landing")
    receipt = {"kind": "historical_static_build_reused_for_test_only_candidate",
               "candidate": {"head": CANDIDATE, "tree": CANDIDATE_TREE, "parent": BASE,
                             "test_path": TEST, "test_blob": TEST_BLOB},
               "original_static_build": {"head": BASE, "tree": BASE_TREE, "run_id": RUN,
                                         "run_attempt": 1, "job_id": JOB, "artifact_id": ARTIFACT,
                                         "archive_size": SIZE, "archive_sha256": DIGEST,
                                         "decoded_job_log_sha256": LOG_DIGEST},
               "staged": staged, "same_run_build_claimed": False,
               "browser_runtime_pass_claimed": False}
    args.receipt.parent.mkdir(parents=True, exist_ok=True)
    args.receipt.write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(receipt, sort_keys=True), flush=True)


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        candidate = error.args[0] if error.args else ""
        reason = candidate if isinstance(candidate, str) and re.fullmatch("[A-Za-z][A-Za-z0-9_]{0,95}", candidate) else "redacted"
        print(json.dumps({"status": "failed", "reason": reason, "error_type": type(error).__name__}), flush=True)
        raise SystemExit(1)
