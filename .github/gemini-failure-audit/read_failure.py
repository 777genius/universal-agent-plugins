"""Inspect one failed original Gemini archive; never grant runtime PASS."""
import argparse
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import stat
import sys
import zipfile

sys.dont_write_bytecode = True
TRANSPORT_BLOB = "608ef50842bce97b3305e3d7ced680f82ef869af"
PHASE = "arguments"


def require(value, label):
    if not value:
        raise ValueError(label)


def exact_json(body):
    def pairs(items):
        result = {}
        for key, value in items:
            require(key not in result, "duplicate_json_key")
            result[key] = value
        return result
    return json.loads(body, object_pairs_hook=pairs)


def git_blob(body):
    return hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()


def bounded(value, depth=0):
    require(depth <= 14, "diagnostic_depth")
    if isinstance(value, str):
        body = value.encode("utf-8")
        if len(body) <= 4096:
            return value
        return {"truncated": True, "original_utf8_bytes": len(body),
                "original_sha256": hashlib.sha256(body).hexdigest(),
                "first_characters": value[:1536], "last_characters": value[-1536:]}
    if isinstance(value, dict):
        require(len(value) <= 100, "diagnostic_mapping")
        return {key: bounded(item, depth + 1) for key, item in value.items()}
    if isinstance(value, list):
        require(len(value) <= 100, "diagnostic_list")
        return [bounded(item, depth + 1) for item in value]
    require(value is None or type(value) in (int, float, bool), "diagnostic_value")
    return value


def main():
    global PHASE
    parser = argparse.ArgumentParser()
    parser.add_argument("--manifest", required=True)
    parser.add_argument("--manifest-sha256", required=True)
    parser.add_argument("--source", required=True)
    args = parser.parse_args()
    manifest_body = Path(args.manifest).read_bytes()
    require(len(manifest_body) <= 16384, "manifest_bound")
    require(hashlib.sha256(manifest_body).hexdigest() == args.manifest_sha256, "manifest_digest")
    m = exact_json(manifest_body)
    require(m["repo"] == "777genius/universal-agent-plugins", "manifest_repo")

    PHASE = "pinned_readonly_transport"
    transport_path = Path(__file__).resolve().parents[1] / "r39-pm-audit" / "pm_readonly_runner.py"
    transport_body = transport_path.read_bytes()
    require(git_blob(transport_body) == TRANSPORT_BLOB, "transport_blob")
    spec = importlib.util.spec_from_file_location("pinned_readonly_transport", transport_path)
    transport = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(transport)
    source = Path(args.source).resolve()
    require(transport.git(source, "rev-parse", "HEAD") == m["head"], "source_head")
    require(transport.git(source, "rev-parse", "HEAD^{tree}") == m["tree"], "source_tree")
    require(transport.git(source, "status", "--porcelain=v1", "--untracked-files=normal") == "", "source_clean")
    for path, pin in m["source_pins"].items():
        require(transport.git(source, "rev-parse", "HEAD:" + path) == pin, "source_blob")
    fixture_body = (source / "tests/live-install/fixtures.json").read_bytes()
    fixtures = exact_json(fixture_body)

    PHASE = "original_run_job_artifact_identity"
    token = os.environ.get("GH_TOKEN", "")
    require(bool(token), "read_token")
    prefix = "/repos/" + m["repo"]
    run = transport.api(prefix + "/actions/runs/" + str(m["run_id"]), token)
    job = transport.api(prefix + "/actions/jobs/" + str(m["job_id"]), token)
    artifact = transport.api(prefix + "/actions/artifacts/" + str(m["artifact_id"]), token)
    checkout = transport.api(prefix + "/git/commits/" + m["checkout"], token)
    require(checkout["sha"] == m["checkout"] and checkout["tree"]["sha"] == m["tree"]
            and [p["sha"] for p in checkout["parents"]] == m["parents"], "synthetic_identity")
    require(run["id"] == m["run_id"] and run["head_sha"] == m["head"]
            and run["repository"]["full_name"] == m["repo"]
            and run["head_repository"]["full_name"] == m["repo"]
            and run["path"] == m["workflow_path"]
            and run["event"] == m["event"] and run["run_attempt"] == m["run_attempt"], "run_identity")
    require(job["id"] == m["job_id"] and job["run_id"] == m["run_id"]
            and job["head_sha"] == m["head"] and job["run_attempt"] == m["run_attempt"]
            and job["name"] == m["job_name"] and job["status"] == "completed"
            and job["conclusion"] == "failure", "failed_job_identity")
    failed_steps = [s["name"] for s in job["steps"] if s["conclusion"] == "failure"]
    require(failed_steps == ["Attempt all 30 independent pinned sources in isolated profiles"], "failure_step")
    require(artifact["id"] == m["artifact_id"] and artifact["name"] == m["artifact_name"]
            and artifact["expired"] is False and artifact["size_in_bytes"] == m["size"]
            and artifact["digest"] == "sha256:" + m["sha256"]
            and artifact["workflow_run"]["id"] == m["run_id"]
            and artifact["workflow_run"]["head_sha"] == m["head"], "artifact_identity")

    PHASE = "original_zip_bytes"
    require(type(m["size"]) is int and 0 < m["size"] <= 1024 * 1024, "zip_bound")
    blob = transport.download(m["artifact_id"], token, m["size"])
    require(hashlib.sha256(blob).hexdigest() == m["sha256"], "zip_digest")
    with zipfile.ZipFile(io.BytesIO(blob)) as archive:
        infos = archive.infolist()
        require(len(infos) == 1 and infos[0].filename == "gemini-skill.json", "exact_member")
        info = infos[0]
        mode = info.external_attr >> 16
        require(not info.is_dir() and not stat.S_ISLNK(mode)
                and not (info.flag_bits & 1)
                and info.compress_type in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED)
                and 0 < info.file_size <= 8 * 1024 * 1024, "member_bounds")
        report_body = archive.read(info)
        require(len(report_body) == info.file_size and archive.testzip() is None, "zip_crc")
    report = exact_json(report_body)

    PHASE = "exact_failed_report"
    require(report["target"] == "gemini" and report["kind"] == "skill"
            and report["canonical_client_id"] == "gemini"
            and report["github_sha"] == m["checkout"] and report["pr_head_sha"] == m["head"]
            and report["github_run_id"] == str(m["run_id"])
            and report["fixture_sha256"] == hashlib.sha256(fixture_body).hexdigest(), "report_source")
    require(report["fixture_count"] == 30 and report["cases_attempted"] == 30
            and report["source_selection_complete"] is True and report["full_coverage"] is True
            and report["passed"] == 29 and report["verified_negative_coverage"] == 0, "cohort_summary")
    rows = report["results"]
    require(len(rows) == 30 and [r["index"] for r in rows] == list(range(30)), "ordered_rows")
    require(all(r["target"] == "gemini" and r["kind"] == "skill"
                and r["source"] == fixtures["skills"][i]["source"] for i, r in enumerate(rows)), "row_sources")
    failed = [r for r in rows if r["status"] != "passed"]
    require(len(failed) == 1 and failed[0]["index"] == 19
            and failed[0]["status"] == "repeat-add-unqualified", "original_failure")
    selected_keys = (
        "source", "identity", "status", "install", "list", "repeat_add", "repeat_list",
        "native_uninstall", "cleanup", "post_remove_list", "gemini_native_baseline",
        "gemini_runtime_proof", "gemini_repeat_evidence", "repeat_native_changes",
        "repeat_native_phases", "repeat_native_unchanged", "repeat_native_runtime_only",
        "repeat_lock_unchanged", "repeat_project_unchanged", "repeat_verified",
        "removal_verified", "sentinels_preserved", "native_residuals",
        "public_target_states", "public_skill_ready", "failed_install_registered",
        "failed_install_residue", "post_removal_leftovers", "post_remove_identity_registered")
    receipt = {
        "status": "diagnostic-complete", "audit_kind": "failed original archive inspection only",
        "runtime_pass_qualified": False, "original_job_conclusion": job["conclusion"],
        "run_id": m["run_id"], "job_id": m["job_id"], "head": m["head"],
        "checkout": m["checkout"], "tree": m["tree"], "manifest_sha256": args.manifest_sha256,
        "artifact_id": m["artifact_id"], "zip_bytes": len(blob),
        "zip_sha256": hashlib.sha256(blob).hexdigest(), "zip_crc": "pass",
        "report_bytes": len(report_body), "report_sha256": hashlib.sha256(report_body).hexdigest(),
        "report_keys": sorted(report), "failed_row_keys": sorted(failed[0]),
        "client_version": report["client_version"], "cli_version": report["cli_version"],
        "fixture_sha256": report["fixture_sha256"], "native_pass": 29,
        "attempted": 30, "verified_negative": 0, "failed_index": 19,
        "failed_case": bounded({key: failed[0][key] for key in selected_keys if key in failed[0]}),
        "cohort_runtime_statuses": [
            {"index": r["index"], "status": r["status"],
             "runtime_status": (r.get("gemini_runtime_proof") or {}).get("status"),
             "runtime_reason": (r.get("gemini_runtime_proof") or {}).get("reason"),
             "registry_lease": (r.get("gemini_runtime_proof") or {}).get("registry_lease")}
            for r in rows],
        "boundaries": [
            "The original Gemini Skill job remains failed; successful inspection is not runtime PASS.",
            "Retained command results are reported observations; no unretained native process or writer timeline is invented.",
            "No product or vendor source code is imported or executed; no archive member is extracted.",
            "No lock mutation, retry, oracle relaxation or authentication/model execution is performed."]}
    result = json.dumps(receipt, sort_keys=True)
    require(len(result.encode()) <= 120000, "receipt_bound")
    print(result, flush=True)


if __name__ == "__main__":
    try:
        main()
    except Exception:
        print(json.dumps({"status": "diagnostic-failed", "phase": PHASE,
                          "runtime_pass_qualified": False}), flush=True)
        raise SystemExit(1)
