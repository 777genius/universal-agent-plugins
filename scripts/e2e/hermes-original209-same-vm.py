#!/usr/bin/env python3
"""PRIVATE diagnostic: one frozen-vs-observed comparison, never release proof.

Both lanes use the unchanged original-209 lifecycle, the same filtered base
environment and genuine pinned Hermes runtime, with separate equal-length
fresh profile/cache prefixes. Each binary is run once; failures remain failures.
No asset, manifest, receipt, tag, or production source is modified.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import traceback

SOURCE = "209153163d93b3e5db9542079f86e79e7704ab18"
TAG = "agentplugins-v0.1.117"
CHECKSUMS = "9f977d965e2a914ff6ccde0093439b34b3a31380e37ce4d5342c84aa84c90e81"
WINDOWS_ASSET = "agentplugins_0.1.117_windows_amd64.exe"
WINDOWS_SHA = "8454416bbf116e6421a791f3877ec11924fb309fe112f6030c9d7c18fdb6f75e"


def require(value, message):
    if not value:
        raise ValueError(message)


def sha(path):
    digest = hashlib.sha256()
    with Path(path).open("rb") as stream:
        for block in iter(lambda: stream.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()


def run_output(argv, env, cwd=None):
    return subprocess.check_output(argv, env=env, cwd=cwd, timeout=120,
                                   text=True, encoding="utf-8", errors="replace").strip()


def lane_environment(base, temp, label, binary, source_sha):
    # release/observe are equally long to avoid changing profile-path capacity.
    home = temp / ("hermes-same-vm-" + label)
    require(not home.exists(), "refusing a reused lane profile")
    home.mkdir()
    # Isolate mutable client state; retain the installer's pinned bootstrap/cache.
    env = dict(base, UAP_BIN=str(binary), HERMES_NATIVE_UAP_HEAD=source_sha)
    directories = {
        "HOME": home, "USERPROFILE": home, "HERMES_HOME": home / "selected-profile",
        "APPDATA": home / "AppData/Roaming", "LOCALAPPDATA": home / "AppData/Local",
        "XDG_CONFIG_HOME": home / "config", "XDG_CACHE_HOME": home / "cache",
        "TEMP": home / "tmp", "TMP": home / "tmp",
    }
    for key, directory in directories.items():
        directory.mkdir(parents=True, exist_ok=True)
        env[key] = str(directory)
    return env


def compare_lane(proof, source, temp, output, base, label, binary, expected_version, source_sha):
    env = lane_environment(base, temp, label, binary, source_sha)
    before = sha(binary)
    row = {"lane": label, "binary": str(binary), "sha256_before": before,
           "expected_version": expected_version, "binary_source": source_sha,
           "harness_source": SOURCE, "qualification": False}
    transcript = output / (label + "-lifecycle.log")
    try:
        version = run_output([str(binary), "version"], env)
        row["version"] = version
        require(version == expected_version, "actual binary version differs")
        metadata = run_output(["go", "version", "-m", str(binary)], env)
        (output / (label + "-go-buildinfo.txt")).write_text(metadata + "\n", encoding="utf-8")
        require(metadata.splitlines()[0].endswith("go1.26.11"), "binary compiler differs")
        # Workflow preflight already settled the installed launcher. Settling
        # after HERMES_HOME isolation cold-installs another Hermes runtime.
        # Only the original lifecycle receives the isolated client environment;
        # it invokes the installer's already pinned runtime argv.
        vendor = proof.vendor_identity("hermes", base)
        row["vendor_before"] = vendor
        evidence_before = set(temp.glob("hermes-native-evidence-*"))
        command = [sys.executable, str(source / "scripts/e2e/hermes-native.py"), "run",
                   str(source / "scripts/e2e/hermes-native-lifecycle.py")]
        # This is the original release wrapper's owned-tree watchdog and
        # transcript capture, invoking the ORIGINAL full lifecycle unchanged.
        code = proof.execute(command, env, source, transcript)
        row["exit_code"] = code
        row["new_evidence_directories"] = [
            str(path) for path in sorted(set(temp.glob("hermes-native-evidence-*")) - evidence_before)]
        vendor_after = proof.vendor_identity("hermes", base)
        row["vendor_after"] = vendor_after
        row["vendor_unchanged"] = (proof.vendor_comparison("hermes", vendor_after)
                                   == proof.vendor_comparison("hermes", vendor))
        require(row["vendor_unchanged"], "pinned Hermes identity changed during lane")
        row["status"] = "passed" if code == 0 else "failed-original-lifecycle"
    except Exception as error:
        row["status"] = "diagnostic-error"
        row["error"] = str(error)
        (output / (label + "-diagnostic-error.txt")).write_text(traceback.format_exc(), encoding="utf-8")
    finally:
        row["sha256_after"] = sha(binary)
        row["binary_unchanged"] = row["sha256_after"] == before
        if not row["binary_unchanged"]:
            row["status"] = "binary-changed"
        (output / (label + "-result.json")).write_text(json.dumps(row, indent=2) + "\n", encoding="utf-8")
    return row


def main():
    parser = argparse.ArgumentParser()
    for name in ("frozen-source", "assets", "diagnostic", "diagnostic-source", "output"):
        parser.add_argument("--" + name, required=True)
    args = parser.parse_args()
    require(os.name == "nt", "comparison requires native Windows")
    source = Path(args.frozen_source).resolve(strict=True)
    output = Path(args.output).resolve()
    require(not output.exists(), "refusing existing comparison output")
    output.mkdir()
    spec = importlib.util.spec_from_file_location("frozen_release_proof", source / "scripts/e2e/released-native-proof.py")
    proof = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(proof)
    base = proof.client_environment()
    require(run_output(["git", "-C", str(source), "rev-parse", "HEAD"], base) == SOURCE,
            "harness checkout is not original209")
    require(not run_output(["git", "-C", str(source), "status", "--porcelain", "--untracked-files=no"], base),
            "original harness checkout is dirty")
    assets = Path(args.assets).resolve(strict=True)
    require(len(list(assets.iterdir())) == 9 and sha(assets / "checksums.txt") == CHECKSUMS,
            "complete frozen asset bundle differs")
    verification = json.loads(run_output(
        ["node", str(source / "npm/agentplugins/scripts/release-assets.js"), "verify",
         str(assets), TAG, SOURCE], base))
    require(verification.get("gate_eligible") is True, "frozen bundle failed its original verifier")
    original = assets / WINDOWS_ASSET
    require(sha(original) == WINDOWS_SHA, "frozen Windows binary differs")
    initial_assets = {path.name: sha(path) for path in assets.iterdir()}
    diagnostic = Path(args.diagnostic).resolve(strict=True)
    require(diagnostic != original and sha(diagnostic) != WINDOWS_SHA,
            "diagnostic must be a distinct explicitly private binary")
    temp = Path(base["RUNNER_TEMP"]).resolve(strict=True)
    results = []
    # Do not abort the comparison after the first actual lifecycle failure.
    for label, binary, version, source_sha in (
            ("release", original, "agentplugins 0.1.117", SOURCE),
            ("observe", diagnostic, "agentplugins 0.1.117-diagnostic-original209", args.diagnostic_source)):
        results.append(compare_lane(proof, source, temp, output, base, label, binary, version, source_sha))
    unchanged = initial_assets == {path.name: sha(path) for path in assets.iterdir()}
    same_vendor = (all("vendor_before" in row for row in results)
                   and proof.vendor_comparison("hermes", results[0]["vendor_before"])
                   == proof.vendor_comparison("hermes", results[1]["vendor_before"]))
    report = {"schema": "private-hermes-same-vm/v1", "qualification": False,
              "frozen_source": SOURCE, "diagnostic_source": args.diagnostic_source,
              "frozen_assets_unchanged": unchanged, "same_vendor_identity": same_vendor, "lanes": results}
    (output / "comparison.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    require(unchanged, "frozen asset bytes changed")
    require(same_vendor, "vendor identity differed between lanes")
    require(all(row["status"] == "passed" for row in results),
            "one or both original lifecycles failed; inspect preserved comparison evidence")


if __name__ == "__main__":
    main()
