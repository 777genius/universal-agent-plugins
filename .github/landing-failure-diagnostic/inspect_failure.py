"""Inspect one immutable failed Landing archive; never execute product source."""
import hashlib
import io
import json
import os
from pathlib import PurePosixPath
import re
import stat
import sys
import urllib.error
import urllib.parse
import urllib.request
import zipfile

REPO = "777genius/universal-agent-plugins"
API = "https://api.github.com"
API_LIMIT = 4 << 20
HEAD = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
RUN, JOB, ARTIFACT = 46152361244, 141025375235, 15273361997
SIZE = 7229936
DIGEST = "bc15f2f29987d5a877dfd473627216ac258cc418d46bc643dbccbc90357040e8"
LOG_DIGEST = "e8d55c40001c64ce56f8c47d252c095ecc1782039854ba401f245b05a6c0ff38"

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


def files(body, total_limit):
    result, seen, total = {}, set(), 0
    with zipfile.ZipFile(io.BytesIO(body)) as archive:
        entries = archive.infolist()
        require(len(entries) <= 8192, "zip_entry_count")
        for item in entries:
            require(item.orig_filename == item.filename, "zip_original_name")
            name = item.filename
            require(isinstance(name, str) and name and "\\" not in name
                    and ":" not in name and not any(ord(c) < 32 or ord(c) == 127 for c in name),
                    "zip_name")
            directory = item.is_dir()
            canonical = name[:-1] if directory else name
            path = PurePosixPath(canonical)
            require(not path.is_absolute() and all(p not in ("", ".", "..") for p in canonical.split("/"))
                    and canonical not in seen, "zip_unique_safe_path")
            seen.add(canonical)
            require(not item.flag_bits & 1 and item.compress_type in
                    (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED), "zip_encoding")
            kind = stat.S_IFMT(item.external_attr >> 16)
            require(kind in ((0, stat.S_IFDIR) if directory else (0, stat.S_IFREG)),
                    "zip_file_type")
            require(0 <= item.file_size <= 32 << 20, "zip_member_bound")
            total += item.file_size
            require(total <= total_limit, "zip_total_bound")
            member = archive.read(item)  # Verifies the original CRC.
            require(len(member) == item.file_size and (not directory or not member), "zip_size")
            if not directory:
                result[canonical] = member
    for name in result:
        require(all("/".join(name.split("/")[:i]) not in result
                    for i in range(1, len(name.split("/")))), "zip_collision")
    return result


def inspect_trace(body):
    retained = files(body, 96 << 20)
    actions = []
    snapshots = []
    after = {}
    for name, data in retained.items():
        if not name.endswith(".trace"):
            continue
        require(len(data) <= 32 << 20, "trace_bound")
        for line in data.splitlines():
            require(len(line) <= 4 << 20, "trace_line_bound")
            event = decode(line)
            if event.get("type") == "after":
                error = event.get("error")
                after[(name, event.get("callId"))] = {
                    "endTime": event.get("endTime"),
                    "afterSnapshot": event.get("afterSnapshot"),
                    "error": str(error)[:2048] if error is not None else None,
                }
            if event.get("type") == "before":
                params = event.get("params", {})
                selector = params.get("selector", "") if isinstance(params, dict) else ""
                if isinstance(selector, str) and any(key in selector for key in
                    ("skillspector", "plugin-detail__status", "app-tooltip")):
                    actions.append({key: event.get(key) for key in
                                    ("callId", "startTime", "apiName", "method", "beforeSnapshot")})
                    actions[-1]["selector"] = selector[:1024]
                    actions[-1]["trace_member"] = name
            if event.get("type") == "frame-snapshot":
                snapshot = event.get("snapshot", {})
                compact = json.dumps(snapshot.get("html", []), ensure_ascii=True)
                if "plugin-detail__status" in compact:
                    fragments = []
                    for needle in ("plugin-detail__status", "aria-haspopup"):
                        offset = compact.find(needle)
                        if offset >= 0:
                            fragments.append({"needle": needle, "fragment": compact[max(0, offset - 160):offset + 608]})
                    snapshots.append({"trace_member": name, "callId": snapshot.get("callId"),
                                      "snapshotName": snapshot.get("snapshotName"),
                                      "html_fragments": fragments,
                                      "timestamp": snapshot.get("timestamp"),
                                      "tooltip_text_present": "The listing and metadata were reviewed." in compact,
                                      "focus_markers": sorted(set(re.findall(
                                          r"__[A-Za-z_]*(?:active|focus)[A-Za-z_]*__", compact)))[:16]})
    for action in actions:
        action["after"] = after.get((action["trace_member"], action["callId"]))
    return {"members": len(retained), "actions": actions[-60:], "snapshots": snapshots[-10:],
            "interpretation_boundary": "Bounded original before/after events and snapshot fragments; not a complete focus timeline or causal attribution."}


def main():
    token = os.environ.get("GH_TOKEN", "")
    require(bool(token), "token_required")
    prefix = "/repos/" + REPO
    commit = api(prefix + "/git/commits/" + HEAD, token)
    require(commit["sha"] == HEAD and commit["tree"]["sha"] == TREE, "source_identity")
    run = api(prefix + "/actions/runs/" + str(RUN), token)
    require(run["head_sha"] == HEAD and run["run_attempt"] == 1 and run["event"] == "push"
            and run["path"] == ".github/workflows/landing.yml", "run_identity")
    job = api(prefix + "/actions/jobs/" + str(JOB), token)
    require(job["id"] == JOB and job["run_id"] == RUN and job["head_sha"] == HEAD
            and job["run_attempt"] == 1 and job["name"] == "landing-shard (2/2)"
            and job["status"] == "completed" and job["conclusion"] == "failure", "job_identity")
    failed = [x["name"] for x in job["steps"] if x["conclusion"] == "failure"]
    require(failed == ["Run browser E2E shard"], "original_failure_step")
    original_log = redirected(prefix + "/actions/jobs/" + str(JOB) + "/logs", token, 1 << 20)
    require(len(original_log) == 95130 and sha(original_log) == LOG_DIGEST, "original_log_identity")
    artifact = api(prefix + "/actions/artifacts/" + str(ARTIFACT), token)
    require(artifact["id"] == ARTIFACT and artifact["name"] == "landing-browser-failure-2"
            and artifact["expired"] is False and artifact["size_in_bytes"] == SIZE
            and artifact["digest"] == "sha256:" + DIGEST
            and artifact["workflow_run"]["id"] == RUN
            and artifact["workflow_run"]["head_sha"] == HEAD, "artifact_identity")
    archive = redirected(prefix + "/actions/artifacts/" + str(ARTIFACT) + "/zip", token, SIZE)
    require(len(archive) == SIZE and sha(archive) == DIGEST, "archive_identity")
    retained = files(archive, 128 << 20)
    contexts = [name for name in retained if name.endswith("/error-context.md")
                and "skillspector-v3-v3-detail--90425-explains-the-metadata-badge/" in name]
    require(len(contexts) == 1, "exact_failure_context")
    context = contexts[0]
    trace = context.rsplit("/", 1)[0] + "/trace.zip"
    require(trace in retained and len(retained[context]) <= 32768, "failure_payload_bound")
    receipt = {"kind": "original_landing_failure_diagnostic_only",
               "status": "diagnostic-complete", "runtime_pass_qualified": False,
               "source": HEAD, "tree": TREE,
               "run_id": RUN, "job_id": JOB, "artifact_id": ARTIFACT,
               "archive_bytes": SIZE, "archive_sha256": DIGEST,
               "original_log_sha256": LOG_DIGEST,
               "member_inventory": [{"path": name, "bytes": len(data), "sha256": sha(data)}
                                    for name, data in sorted(retained.items())],
               "error_context_member": context, "error_context": retained[context].decode("utf-8"),
               "trace_member": trace, "trace_summary": inspect_trace(retained[trace]),
               "boundary": "Original failure bytes only; no rerun or product execution."}
    result = json.dumps(receipt, sort_keys=True)
    require(len(result.encode()) <= 98304, "receipt_bound")
    print(result, flush=True)


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        candidate = error.args[0] if error.args else ""
        reason = candidate if isinstance(candidate, str) and re.fullmatch("[A-Za-z][A-Za-z0-9_]{0,95}", candidate) else "redacted"
        print(json.dumps({"status": "failed", "reason": reason, "error_type": type(error).__name__}), flush=True)
        raise SystemExit(1)
