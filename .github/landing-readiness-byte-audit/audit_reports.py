"""Read-only draft: retained Landing readiness archives; never browser/visual qualification."""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import struct
import urllib.error
import urllib.parse
import urllib.request
import zipfile

REPO, API = "777genius/universal-agent-plugins", "https://api.github.com"
API_LIMIT = 4 << 20
RUN, JOB = 46173163981, 141065899912
ORIGIN = "9f1ee7e4d6940576cff441fd8aec591d8a0ca87e"
HEAD = "c02be3588fefa74fe3b89cb6dd23a6c87fd899f0"
TREE = "f2d3f329e23a3a9deb6fef3d2be9cc303b021edf"
BASE = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
BASE_TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
FOCUSED = "v3 detail page opens install advice before installation and explains the metadata badge"
SKILLS = "Skills catalog and detail reuse the plugin scope choice and copy the project command"
SKIP = "staged Skills interface renders every live catalog install command truthfully"
PINS = {
 "landing/tests/browser/skillspector-v3.spec.ts": "ce6a5ef503d0a8cee569e3a4bb8252af6be5f328",
 "landing/tests/browser/restore-team.spec.ts": "0a0a7d76e60ef7924a79381ee4e3ebab7efa086f",
 "landing/tests/browser/skills-catalog.spec.ts": "1bde7c1b767d556a9dec5f9fcaf434ed7e866d0d",
 "landing/tests/browser/skills-live-api.spec.ts": "d07bdc663cfee8b71b29c91ff4b0331509cee286",
 "landing/playwright.config.ts": "4772839cecf373f20351e1e114203787f81663d9"}
PLAYWRIGHT = {
 "version": "1.62.1", "blob_report_version": 2,
 "packages/playwright/src/reporters/blob.ts": "9590a9e1b24892dff05628bb11fa84d87ea2a7af",
 "packages/playwright/src/reporters/teleEmitter.ts": "808239bee5cfc6e6a7f9ab4bbeb591e57afe8293",
 "packages/playwright/src/isomorphic/teleReceiver.ts": "b8a15723b840854ca0e20db2c6478b153db69b1f",
 "packages/playwright/src/worker/testInfo.ts": "7e20abe21e0ba4e943da39c9557e4a84492ad3dc",
 "packages/utils/fileUtils.ts": "327ac6e8028c3d2d3b73145de249a69d70a19821",
 "packages/playwright/src/util.ts": "b5731d0bef15126bdb55972faee9f6ac70f3022b",
 "packages/playwright/src/common/test.ts": "60d1fc2e2156f424dd8aad3677345ba1166caa27"}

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



def safe_zip(body, cap=512 << 20):
    require(len(body) <= cap, "archive_bound")
    files, names, total = {}, set(), 0
    with zipfile.ZipFile(io.BytesIO(body)) as archive:
        require(len(archive.infolist()) <= 12000, "member_count")
        for item in archive.infolist():
            name = item.filename
            require(name == item.orig_filename and name and "\\" not in name
                    and ":" not in name and not any(ord(c) < 32 or ord(c) == 127 for c in name),
                    "member_name")
            directory = name.endswith("/")
            canonical = name[:-1] if directory else name
            parts = canonical.split("/")
            require(not PurePosixPath(canonical).is_absolute()
                    and all(p not in ("", ".", "..") for p in parts)
                    and canonical not in names, "member_path")
            names.add(canonical)
            require(stat.S_IFMT(item.external_attr >> 16) in
                    ((0, stat.S_IFDIR) if directory else (0, stat.S_IFREG))
                    and not item.flag_bits & 1
                    and item.compress_type in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED),
                    "member_type")
            require(0 <= item.file_size <= 128 << 20, "member_bound")
            total += item.file_size
            require(total <= 1 << 30, "expanded_bound")
            data = archive.read(item)
            require(len(data) == item.file_size and (not directory or not data), "member_length")
            if not directory:
                files[canonical] = data
        require(all(not any("/".join(p.split("/")[:i]) in files
                            for i in range(1, len(p.split("/")))) for p in names),
                "member_collision")
    return files

def suffix_member(files, suffix):
    found = [p for p in files if p == suffix or p.endswith("/" + suffix)]
    require(len(found) == 1, "unique_member")
    return found[0], files[found[0]]

def report(outer, focused):
    reports = [(p, b) for p, b in outer.items()
               if re.fullmatch(r"(?:.*/)?blob-report/[^/]+\.zip", p)]
    require(len(reports) == 1, "one_blob_report")
    nested = safe_zip(reports[0][1], 128 << 20)
    require("report.jsonl" in nested and len(nested["report.jsonl"]) <= 96 << 20,
            "report_jsonl")
    lines = nested["report.jsonl"].splitlines()
    require(len(lines) <= 300000 and all(len(x) <= 2 << 20 for x in lines), "event_bound")
    events = [decode(x) for x in lines]
    require(all(type(e) is dict for e in events), "event_object")
    selected = lambda method: [e["params"] for e in events if e.get("method") == method]
    metadata, config, projects, ends = (selected(x) for x in
        ("onBlobReportMetadata", "onConfigure", "onProject", "onEnd"))
    require(len(metadata) == len(config) == len(projects) == len(ends) == 1
            and metadata[0]["version"] == 2
            and metadata[0]["pathSeparator"] == "/"
            and config[0]["config"]["version"] == "1.62.1"
            and ends[0]["result"]["status"] == "passed", "report_identity")
    require(metadata[0].get("shard") == (None if focused else {"current": 2, "total": 2}),
            "report_shard")
    project = projects[0]["project"]
    require(project["name"] == "" and project["retries"] == 0
            and project["repeatEach"] == (20 if focused else 1), "project_configuration")
    tests = {}
    def walk(suite, parents):
        for entry in suite["entries"]:
            if "testId" in entry:
                require(entry["testId"] not in tests and entry["retries"] == 0,
                        "test_identity")
                tests[entry["testId"]] = {**entry, "parents": parents}
            else:
                walk(entry, parents + ([entry["title"]] if entry["title"] else []))
    for suite in project["suites"]:
        walk(suite, [])  # file-suite title excluded, as TestInfo.titlePath().slice(1)
    begun, results, result_ids = {}, {}, set()
    for event in events:
        method, p = event.get("method"), event.get("params")
        if method == "onError":
            require(False, "report_global_error")
        if method == "onTestBegin":
            tid, start = p["testId"], p["result"]
            require(tid in tests and tid not in begun and start["retry"] == 0
                    and start["id"] not in result_ids, "result_begin")
            begun[tid] = start["id"]
            result_ids.add(start["id"])
        elif method == "onTestEnd":
            tid, end = p["test"]["testId"], p["result"]
            require(tid in begun and tid not in results and end["id"] == begun[tid]
                    and end["errors"] == [], "result_end")
            results[tid] = (p["test"]["expectedStatus"], end["status"])
            tests[tid]["end_annotations"] = end.get("annotations", [])
    require(set(tests) == set(begun) == set(results), "result_coverage")
    passed = [tid for tid in tests if results[tid] == ("passed", "passed")]
    skipped = [tid for tid in tests if results[tid] == ("skipped", "skipped")]
    require(len(passed) + len(skipped) == len(tests), "unexpected_status")
    if focused:
        require(len(tests) == len(passed) == 20 and not skipped
                and {t["repeatEachIndex"] for t in tests.values()} == set(range(20))
                and all(t["title"] == FOCUSED and t["location"]["file"].endswith(
                    "skillspector-v3.spec.ts") for t in tests.values()), "focused_repetitions")
    else:
        require(len(tests) == 246 and len(passed) == 245 and len(skipped) == 1
                and all(t["repeatEachIndex"] == 0 for t in tests.values()), "shard_counts")
        t = tests[skipped[0]]
        require(t["title"] == SKIP and t["location"]["file"].endswith(
                "skills-live-api.spec.ts") and any(a.get("type") == "skip"
                and a.get("description") == "Opt-in real public API E2E"
                for a in t.get("annotations", []) + t["end_annotations"]), "declared_skip")
    return tests, results, {"tests": len(tests), "passed": len(passed), "skipped": len(skipped),
                           "blob_sha256": sha(reports[0][1]),
                           "report_jsonl_sha256": sha(nested["report.jsonl"])}

def sanitize(value):
    return re.sub(r"[\x00-\x2c\x2e-\x2f\x3a-\x40\x5b-\x60\x7b-\x7f]+", "-", value)

def output_directory(test):
    # All required producers have ASCII titles and the unnamed default project.
    full = " ".join(test["parents"] + [test["title"]])
    require(full.isascii(), "ascii_producer")
    stem = re.sub(r"\.(spec|test)\.(js|ts|jsx|tsx|mjs|mts|cjs|cts)$", "",
                  test["location"]["file"].split("/")[-1])
    value = stem + "-" + sanitize(full)
    if len(value) > 60:
        value = value[:26] + "-" + hashlib.sha1(value.encode()).hexdigest()[:5] + "-" + value[-27:]
    return value

def screenshots(files, tests, results):
    expected = []
    for theme in ("dark", "light"):
        for locale, width in (("en", 1440), ("en", 390), ("en", 280), ("ar", 390)):
            title = f"marketing-kit restore {locale} {theme} at {width}px"
            for mode in ("project", "global"):
                expected.append(("restore-team.spec.ts", title,
                                 f"marketing-kit-{mode}-{theme}-{locale}-{width}.png"))
    expected += [("restore-team.spec.ts",
        "manifest morph keeps highlighted TOML lossless, accessible and dismissible",
        "marketing-kit-manifest-expanded.png"),
        ("skills-catalog.spec.ts", SKILLS, "skills-card-project-mobile.png"),
        ("skills-catalog.spec.ts", SKILLS, "skills-detail-project-mobile.png")]
    inventory = []
    for file, title, basename in expected:
        matches = [(tid, t) for tid, t in tests.items() if t["title"] == title
                   and t["location"]["file"].split("/")[-1] == file]
        require(len(matches) == 1 and results[matches[0][0]] == ("passed", "passed"),
                "screenshot_producer")
        directory = output_directory(matches[0][1])
        require(sum(p.split("/")[-1] == basename for p in files) == 1,
                "unique_screenshot_basename")
        path, body = suffix_member(files, "test-results/" + directory + "/" + basename)
        require(33 <= len(body) <= 32 << 20 and body[:8] == b"\x89PNG\r\n\x1a\n"
                and body[8:16] == b"\x00\x00\x00\x0dIHDR", "png_header")
        width, height = struct.unpack(">II", body[16:24])
        require(0 < width <= 16384 and 0 < height <= 65536, "png_dimensions")
        inventory.append({"path": path, "bytes": len(body), "sha256": sha(body),
                          "width": width, "height": height, "producer_title": title})
    require(len(inventory) == 19, "screenshot_count")
    return inventory

def source_receipt(files):
    _, body = suffix_member(files, "source-and-static-build.json")
    receipt = decode(body)
    require(receipt["candidate"] == {"head": HEAD, "tree": TREE, "parent": BASE,
            "test_path": "landing/tests/browser/skillspector-v3.spec.ts",
            "test_blob": PINS["landing/tests/browser/skillspector-v3.spec.ts"]}
            and receipt["same_run_build_claimed"] is False
            and receipt["browser_runtime_pass_claimed"] is False, "source_receipt")
    original = receipt["original_static_build"]
    require(original == {"head": BASE, "tree": BASE_TREE, "run_id": 46152361244,
            "run_attempt": 1, "job_id": 141001562986, "artifact_id": 15268369573,
            "archive_size": 119394384,
            "archive_sha256": "cf7c280dc00691c03c2194e3ff392b3a65f98f07931fe95fd99a34f588cb1226",
            "decoded_job_log_sha256": "1fcde7c3c3c536379d79ba9bcb8d18b0f20a70fcacc96c15f76213dd85306237"},
            "static_build_receipt")
    return {"bytes": len(body), "sha256": sha(body), "candidate": HEAD,
            "tree": TREE, "static_build_artifact": 15268369573}

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--manifest", required=True, type=Path)
    args = parser.parse_args()
    manifest_body = args.manifest.read_bytes()
    require(len(manifest_body) <= 16384, "manifest_bound")
    m = decode(manifest_body)
    require(m["schema_version"] == 1 and set(m["artifacts"]) == {"focused", "shard2", "source"},
            "manifest_schema")
    token = os.environ.get("GH_TOKEN", "")
    require(bool(token), "token_required")
    prefix = "/repos/" + REPO
    run = api(prefix + "/actions/runs/" + str(RUN), token)
    require(run["id"] == RUN and run["head_sha"] == ORIGIN and run["event"] == "push" and run["run_attempt"] == 1
            and run["path"] == ".github/workflows/uap1130-landing-readiness-validation.yml",
            "validation_run")
    job = api(prefix + "/actions/jobs/" + str(JOB), token)
    require(job["id"] == JOB and job["run_id"] == RUN and job["head_sha"] == ORIGIN and job["run_attempt"] == 1
            and job["conclusion"] == "success" and job["status"] == "completed",
            "validation_job")
    for name in ("Verify test-only source and reuse exact original static-build bytes",
                 "Repeat exact readiness regression twenty times without retries",
                 "Replay exact original failed full shard 2 of 2"):
        require(sum(s["name"] == name and s["conclusion"] == "success"
                    for s in job["steps"]) == 1, "validation_step")
    commit = api(prefix + "/git/commits/" + HEAD, token)
    require(commit["tree"]["sha"] == TREE and [p["sha"] for p in commit["parents"]] == [BASE],
            "candidate_commit")
    trees = {}
    for path, pin in PINS.items():
        tree_sha = TREE
        parts = path.split("/")
        for index, part in enumerate(parts):
            if tree_sha not in trees:
                trees[tree_sha] = api(prefix + "/git/trees/" + tree_sha, token)
                require(trees[tree_sha].get("truncated") is False, "source_tree_complete")
            entries = [x for x in trees[tree_sha]["tree"] if x["path"] == part]
            require(len(entries) == 1, "source_tree_entry")
            entry = entries[0]
            if index == len(parts) - 1:
                require(entry["type"] == "blob" and entry["sha"] == pin, "source_pin")
            else:
                require(entry["type"] == "tree", "source_parent_tree")
                tree_sha = entry["sha"]
    log_pin = m["job_log"]
    require(type(log_pin["size"]) is int and 0 < log_pin["size"] <= 8 << 20
            and re.fullmatch("[0-9a-f]{64}", log_pin["sha256"]), "job_log_manifest")
    log = redirected(prefix + "/actions/jobs/" + str(JOB) + "/logs", token, log_pin["size"])
    require(len(log) == log_pin["size"] and sha(log) == log_pin["sha256"], "job_log_bytes")
    inventories, archives = {}, {}
    ids = set()
    for lane in ("focused", "shard2", "source"):
        item = m["artifacts"][lane]
        require(type(item["id"]) is int and item["id"] > 0 and item["id"] not in ids
                and type(item["size"]) is int and 0 < item["size"] <= 512 << 20
                and re.fullmatch("[0-9a-f]{64}", item["sha256"]), "artifact_manifest")
        ids.add(item["id"])
        a = api(prefix + "/actions/artifacts/" + str(item["id"]), token)
        require(a["id"] == item["id"] and a["name"] == f"landing-readiness-{lane}-{RUN}-1"
                and a["size_in_bytes"] == item["size"]
                and a["digest"] == "sha256:" + item["sha256"] and a["expired"] is False
                and a["workflow_run"]["id"] == RUN and a["workflow_run"]["head_sha"] == ORIGIN,
                "artifact_metadata")
        body = redirected(prefix + "/actions/artifacts/" + str(item["id"]) + "/zip",
                          token, item["size"])
        require(len(body) == item["size"] and sha(body) == item["sha256"], "archive_bytes")
        archives[lane] = safe_zip(body)
        inventories[lane] = {"id": item["id"], "archive_bytes": len(body),
                            "archive_sha256": sha(body), "files": len(archives[lane]),
                            "file_inventory_sha256": sha(json.dumps([
                                {"path": p, "bytes": len(b), "sha256": sha(b)}
                                for p, b in sorted(archives[lane].items())],
                                sort_keys=True, separators=(",", ":")).encode())}
    _, _, focused = report(archives["focused"], True)
    tests, results, shard = report(archives["shard2"], False)
    pngs = screenshots(archives["shard2"], tests, results)
    source = source_receipt(archives["source"])
    print(json.dumps({"kind": "landing_readiness_retained_archive_audit", "status": "passed",
        "run_id": RUN, "job_id": JOB, "origin": ORIGIN, "source": HEAD, "tree": TREE,
        "manifest_sha256": sha(manifest_body), "decoded_job_log_sha256": sha(log),
        "source_pins": PINS, "playwright_schema": PLAYWRIGHT,
        "artifacts": inventories, "focused": focused, "shard2": shard, "screenshots": pngs,
        "source_receipt": source, "visual_quality_qualified": False,
        "original_aggregate_pass_claimed": False,
        "boundary": "Retained report events and PNG custody only; historical static build is ee6, candidate changes one test. No screenshot visual-quality or original aggregate PASS claim."},
        sort_keys=True))

if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        reason = error.args[0] if error.args else ""
        print(json.dumps({"status": "failed", "reason": reason if isinstance(reason, str)
              and re.fullmatch("[A-Za-z][A-Za-z0-9_]{0,95}", reason) else "redacted",
              "error_type": type(error).__name__}), flush=True)
        raise SystemExit(1)
