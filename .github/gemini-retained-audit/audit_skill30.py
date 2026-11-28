"""Audit retained genuine Gemini Skill30 reports; never execute source or archive contents."""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import urllib.error
import urllib.parse
import urllib.request
import zipfile

REPO, API = "777genius/universal-agent-plugins", "https://api.github.com"
API_LIMIT = 4 << 20
BASE = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
ORACLES = {
 ".github/workflows/live-install-audit.yml": "f1cec48991179933910e026195372ab8c5a0d5e8",
 "scripts/gemini_runtime_audit.py": "829026ab529d1008ad9717f7c4251b8b96c730ba",
 "scripts/live-install-audit.py": "ceab34554b6851be09fae9dbc5345fdd753bd0f8",
 "tests/live-install/fixtures.json": "6c8ed47be814d45629b0dee2b98d58e283486d32"}
PHASES = ["after-public-repeat-add", "after-public-repeat-list"]
STEPS = [
 "Verify candidate identity before any genuine execution",
 "Install real pinned Gemini binary, no login or model call",
 "Build candidate source CLI with current signed Registry eligibility version",
 "Attempt all 30 original independent Skill sources with the unchanged strict oracle",
 "Preserve original per-source proof even after native installation or oracle failure"]
HEX40, HEX64 = r"[0-9a-f]{40}", r"[0-9a-f]{64}"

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
        require(len(archive.infolist()) <= 200, "member_count")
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
            require(0 <= item.file_size <= 8 << 20, "member_bound")
            total += item.file_size
            require(total <= 32 << 20, "expanded_bound")
            data = archive.read(item)
            require(len(data) == item.file_size and (not directory or not data), "member_length")
            if not directory:
                files[canonical] = data
        require(all(not any("/".join(p.split("/")[:i]) in files
                            for i in range(1, len(p.split("/")))) for p in names),
                "member_collision")
    return files


def exact_hex(value, pattern):
    return type(value) is str and re.fullmatch(pattern, value) is not None

def git_blob(body):
    return hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()

def member(files, basename):
    found = [name for name in files if name.split("/")[-1] == basename]
    require(len(found) == 1, "unique_required_member")
    return files[found[0]]

def tree_entry(tree, path, token, cache):
    parts = path.split("/")
    for index, part in enumerate(parts):
        if tree not in cache:
            cache[tree] = api("/repos/" + REPO + "/git/trees/" + tree, token)
            require(cache[tree].get("truncated") is False, "complete_tree")
        entries = [e for e in cache[tree]["tree"] if e["path"] == part]
        require(len(entries) == 1, "source_entry")
        entry = entries[0]
        require(entry["mode"] == ("100644" if index == len(parts)-1 else "040000"),
                "ordinary_source_entry")
        if index == len(parts)-1:
            require(entry["type"] == "blob", "source_blob")
            return entry["sha"]
        require(entry["type"] == "tree", "source_tree")
        tree = entry["sha"]

def clean_command(value):
    require(type(value) is dict and type(value.get("exit_code")) is int
            and value["exit_code"] == 0 and value.get("timeout") is False, "clean_original_command")

def digest(value):
    require(exact_hex(value, HEX64), "retained_digest")

def runtime_proof(row, client_binary):
    proof = row["gemini_runtime_proof"]
    require(type(proof) is dict and type(proof["schema_version"]) is int
            and proof["schema_version"] == 1
            and proof["status"] in ("unchanged", "metadata-only-new-records", "startup-environment-new-records")
            and proof["reason"] is None and proof["phases"] == PHASES
            and proof["client_version"] == "0.66.0" and proof["platform"] == "linux"
            and proof["producer_attribution"] is False and proof["writer_closure"] is False
            and proof["source_reference"] == "google-gemini/gemini-cli@970413207732f5d4d8c50540c7fc359c44fdaaf2",
            "original_strict_observer_result")
    files = proof["files"]
    require(type(files) is list and len(files) <= 16
            and len({f["path"] for f in files}) == len(files), "observer_file_inventory")
    for file in files:
        require(type(file["bytes"]) is int and 0 < file["bytes"] <= 4096
                and file["records"] in (1, 3) and file["conversation_records"] == 0,
                "observer_file_facts")
        digest(file["sha256"])
    baseline = row["gemini_native_baseline"]
    require(baseline["operation"] == "native-skills-list-baseline"
            and baseline["selected_skill_discovery_claimed"] is False, "native_baseline_scope")
    clean_command(baseline["observation"])
    command = baseline["command"]
    require(set(command) == {"argv", "cwd", "exit_code", "timeout", "stdout_bytes",
                            "stdout_sha256", "stderr_bytes", "stderr_sha256"}
            and command["argv"] == [client_binary, "skills", "list", "--all"]
            and type(command["cwd"]) is str and command["cwd"].startswith("/"), "native_baseline_command")
    clean_command(command)
    for stream in ("stdout", "stderr"):
        require(type(command[stream + "_bytes"]) is int
                and 0 <= command[stream + "_bytes"] <= 1 << 20, "native_stream_size")
        digest(command[stream + "_sha256"])
    if "registry_lease" in proof:
        lease = proof["registry_lease"]
        require(lease["initially_absent"] is True and lease["final_absence_verified"] is True
                and lease["audit_mutated_lease"] is False and lease["producer_attribution"] is False
                and lease["writer_closure"] is False
                and lease["native_baseline_command"] == command
                and [v["phase"] for v in lease["transitions"]] == ["native-skills-list-baseline", *PHASES],
                "original_lease_observer_result")
    return {"status": proof["status"], "files": len(files),
            "registry_lease_observed": "registry_lease" in proof}

def audit_report(report, fixture_bytes, source_receipt, m):
    fixture = decode(fixture_bytes)
    canonical = fixture["skills"]
    require(type(canonical) is list and len(canonical) == 30
            and canonical[19]["name"] == "workers-best-practices", "canonical_thirty")
    require(report["target"] == "gemini" and report["kind"] == "skill"
            and report["github_sha"] == m["workflow_commit"] and report["pr_head_sha"] is None
            and report["github_run_id"] == str(m["run_id"])
            and report["fixture_sha256"] == sha(fixture_bytes)
            and report["platform"] == "linux" and report["architecture"] == "x86_64",
            "report_source_and_host")
    require(report["client_version"] == {"status":"reported","value":"0.66.0","exit_code":0}
            and report["cli_version"] == {"status":"reported","value":"agentplugins 0.1.115","exit_code":0},
            "original_version_observations")
    require(all(type(report[key]) is int and report[key] == expected for key, expected in
                (("fixture_count",30),("cases_attempted",30),("passed",30),
                 ("prepared_lifecycle_passed",0),("verified_negative_coverage",0)))
            and report["source_selection_complete"] is True and report["full_coverage"] is True,
            "complete_native_summary")
    rows = report["results"]
    require(type(rows) is list and len(rows) == 30, "all_thirty_rows")
    observations = []
    for index, (row, expected) in enumerate(zip(rows, canonical)):
        require(type(row["index"]) is int and row["index"] == index
                and (row["target"],row["canonical_client_id"],row["kind"],row["source"],row["identity"],row["status"])
                == ("gemini","gemini","skill",expected["source"],expected["name"],"passed"),
                "exact_fixture_order")
        for key in ("listed_identity","lock_written","lock_contains_identity","lock_exact_source_pinned",
                    "skill_bytes_match","repeat_verified","repeat_lock_unchanged",
                    "removal_verified","sentinels_preserved","post_list_schema_valid"):
            require(row[key] is True, "original_positive_gate_" + key)
        for key in ("prepared_binding","failed_install_registered","failed_install_residue",
                    "post_remove_identity_registered","post_lock_pinned"):
            require(row[key] is False, "original_negative_gate_" + key)
        require(row["post_removal_skill"] is None and row["post_removal_leftovers"] == []
                and not row["post_skill_tree_delta"] and row["native_residuals"] == [],
                "original_final_absence")
        ids = row["matched_installation_ids"]
        require(type(ids) is list and len(ids) == 1 and type(ids[0]) is str and bool(ids[0])
                and row["repeat_installation_ids"] == ids, "stable_installation_identity")
        require(row["public_skill_ready"] == {"after-add":True,"repeat-add":True},
                "original_public_readiness")
        for key in ("install","list","repeat_add","repeat_list","cleanup","post_remove_list"):
            clean_command(row[key])
        require(row["repeat_native_unchanged"] is True or row["repeat_native_runtime_only"] is True,
                "original_repeat_scope")
        require([phase["phase"] for phase in row["repeat_native_phases"]] == PHASES,
                "original_repeat_phase_order")
        observations.append(runtime_proof(row, report["client_binary"]))
    require(source_receipt["kind"] == "gemini_settlement_source"
            and source_receipt["status"] == "source-verified"
            and source_receipt["source"] == {"head":m["source_commit"],"tree":m["source_tree"],"parent":BASE}
            and source_receipt["workflow_origin_commit"] == m["workflow_commit"]
            and source_receipt["workflow_run_id"] == str(m["run_id"])
            and source_receipt["workflow_run_attempt"] == str(m["run_attempt"])
            and source_receipt["runner_os"] == "Linux" and source_receipt["runner_arch"] == "X64"
            and source_receipt["runner_environment"] == "github-hosted"
            and source_receipt["e2e_oracle_modified"] is False
            and source_receipt["unchanged_e2e_files"] == ORACLES
            and source_receipt["files"] == m["candidate_files"]
            and source_receipt["manifest_sha256"] == m["candidate_manifest_sha256"],
            "candidate_source_receipt")
    return observations

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--manifest", required=True, type=Path)
    parser.add_argument("--manifest-sha256", required=True)
    args = parser.parse_args()
    body = args.manifest.read_bytes()
    require(len(body) <= 32768 and exact_hex(args.manifest_sha256,HEX64)
            and sha(body) == args.manifest_sha256, "immutable_manifest")
    m = decode(body)
    require(m["schema_version"] == 1 and m["repository"] == REPO
            and m["base_commit"] == BASE, "manifest_scope")
    for field in ("source_commit","source_tree","workflow_commit","workflow_tree","workflow_blob"):
        require(exact_hex(m[field],HEX40), "immutable_source_field")
    for field in ("run_id","run_attempt","job_id"):
        require(type(m[field]) is int and m[field] > 0, "actual_runtime_id")
    require(m["workflow_path"] == ".github/workflows/uap1130-gemini-settlement-validation.yml"
            and m["workflow_branch"] == "codex/uap1130-r35-artifact-audit"
            and len(m["candidate_files"]) == 8
            and all(p.startswith("install/integrationctl/agentplugins/clients/gemini/")
                    and exact_hex(v,HEX40) for p,v in m["candidate_files"].items())
            and exact_hex(m["candidate_manifest_sha256"],HEX64), "candidate_scope")
    token = os.environ.get("GH_TOKEN","")
    require(bool(token), "token_required")
    prefix = "/repos/" + REPO
    commit = api(prefix + "/git/commits/" + m["source_commit"],token)
    require(commit["sha"] == m["source_commit"] and commit["tree"]["sha"] == m["source_tree"]
            and [p["sha"] for p in commit["parents"]] == [BASE], "source_identity")
    origin = api(prefix + "/git/commits/" + m["workflow_commit"],token)
    require(origin["sha"] == m["workflow_commit"] and origin["tree"]["sha"] == m["workflow_tree"],
            "workflow_origin")
    cache = {}
    require(tree_entry(m["workflow_tree"],m["workflow_path"],token,cache) == m["workflow_blob"],
            "workflow_blob")
    for path,pin in {**ORACLES,**m["candidate_files"]}.items():
        require(tree_entry(m["source_tree"],path,token,cache) == pin, "source_pin")
    fixture = api(prefix + "/git/blobs/" + ORACLES["tests/live-install/fixtures.json"],token)
    require(fixture["encoding"] == "base64", "fixture_encoding")
    fixture_bytes = base64.b64decode(fixture["content"],validate=False)
    require(git_blob(fixture_bytes) == ORACLES["tests/live-install/fixtures.json"], "fixture_bytes")
    run = api(prefix + "/actions/runs/" + str(m["run_id"]),token)
    require(run["id"] == m["run_id"] and run["head_sha"] == m["workflow_commit"]
            and run["run_attempt"] == m["run_attempt"] and run["event"] == "push"
            and run["path"] == m["workflow_path"] and run["head_branch"] == m["workflow_branch"],
            "run_identity")
    job = api(prefix + "/actions/jobs/" + str(m["job_id"]),token)
    require(job["id"] == m["job_id"] and job["run_id"] == m["run_id"]
            and job["head_sha"] == m["workflow_commit"] and job["run_attempt"] == m["run_attempt"]
            and job["name"] == "genuine-gemini-skills"
            and job["status"] == "completed" and job["conclusion"] == "success"
            and all(s["conclusion"] == "success" for s in job["steps"]), "native_job")
    require(all(sum(s["name"] == name and s["conclusion"] == "success" for s in job["steps"]) == 1
                for name in STEPS), "native_steps")
    lp = m["job_log"]
    require(type(lp["size"]) is int and 0 < lp["size"] <= 8 << 20
            and exact_hex(lp["sha256"],HEX64), "log_manifest")
    log = redirected(prefix + "/actions/jobs/" + str(m["job_id"]) + "/logs",token,lp["size"])
    require(len(log) == lp["size"] and sha(log) == lp["sha256"]
            and m["source_commit"].encode() in log
            and b"0.66.0" in log
            and b"go build -trimpath -ldflags='-X main.version=0.1.115'" in log,
            "original_log")
    item = m["artifact"]
    require(type(item["id"]) is int and item["id"] > 0 and type(item["size"]) is int
            and 0 < item["size"] <= 32 << 20 and exact_hex(item["sha256"],HEX64), "artifact_manifest")
    a = api(prefix + "/actions/artifacts/" + str(item["id"]),token)
    require(a["id"] == item["id"] and a["name"] ==
            "gemini-settlement-full30-skill-" + str(m["run_id"]) + "-" + str(m["run_attempt"])
            and a["size_in_bytes"] == item["size"] and a["digest"] == "sha256:" + item["sha256"]
            and a["expired"] is False and a["workflow_run"]["id"] == m["run_id"]
            and a["workflow_run"]["head_sha"] == m["workflow_commit"], "artifact_identity")
    archive = redirected(prefix + "/actions/artifacts/" + str(item["id"]) + "/zip",token,item["size"])
    require(len(archive) == item["size"] and sha(archive) == item["sha256"], "archive_bytes")
    retained = safe_zip(archive,32 << 20)
    report_body, identity_body = member(retained,"gemini-skill.json"),member(retained,"candidate-source.json")
    require(len(report_body) <= 8 << 20 and len(identity_body) <= 32768, "report_bound")
    observations = audit_report(decode(report_body),fixture_bytes,decode(identity_body),m)
    receipt = {"kind":"gemini_candidate_skill30_retained_archive_audit","status":"passed",
        "source":m["source_commit"],"tree":m["source_tree"],"workflow_origin":m["workflow_commit"],
        "run_id":m["run_id"],"job_id":m["job_id"],"artifact":item,
        "manifest_sha256":sha(body),"original_log":lp,"unchanged_oracle_pins":ORACLES,
        "members":[{"path":p,"bytes":len(b),"sha256":sha(b)} for p,b in sorted(retained.items())],
        "native_passed":30,"verified_negatives":0,"case19_passed":True,
        "observer_status_counts":{key:sum(o["status"]==key for o in observations)
             for key in ("unchanged","metadata-only-new-records","startup-environment-new-records")},
        "boundaries":["Original retained report/source receipt, ZIP CRC/size/SHA and all member hashes audited.",
          "Native repeat/remove/sentinel/custody are the unchanged pinned producer and observer's executed assertions.",
          "Original whole filesystem snapshots, native executable bytes and complete public/native streams are not retained.",
          "Journal/lease metadata and hashes do not reconstruct original file contents or prove writer attribution.",
          "No vendor-authentication, real-model, GUI, full filesystem or all-platform qualification."]}
    output = json.dumps(receipt,sort_keys=True)
    require(len(output.encode()) <= 32768,"receipt_bound")
    print(output,flush=True)

if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        reason = error.args[0] if error.args else ""
        print(json.dumps({"status":"failed","reason":reason if isinstance(reason,str)
             and re.fullmatch("[A-Za-z][A-Za-z0-9_]{0,95}",reason) else "redacted",
             "error_type":type(error).__name__}),flush=True)
        raise SystemExit(1)
