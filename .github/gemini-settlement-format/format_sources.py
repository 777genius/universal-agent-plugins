"""Format pinned Go source data without executing candidate product code."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent
EXPECTED_NAMES = {
    "project_observation.go",
    "native_inventory_settlement.go",
    "native_inventory_settlement_unix.go",
    "native_inventory_settlement_windows.go",
    "native_inventory_settlement_test.go",
    "native_inventory_settlement_custody_test.go",
    "native_inventory_settlement_darwin.go",
    "prepared_setup_test.go",
}

def require(condition, message):
    if not condition:
        raise RuntimeError(message)

def git_blob(body):
    return hashlib.sha1(b"blob " + str(len(body)).encode("ascii") + b"\0" + body).hexdigest()

manifest_bytes = (ROOT / "manifest.json").read_bytes()
manifest = json.loads(manifest_bytes)
require(manifest["schema_version"] == 1, "manifest schema")
require(manifest["base_commit"] == "ee6d714f9f684a5baf4b6740e4e8cb0481918be5", "product base")
require(set(manifest["inputs"]) == EXPECTED_NAMES, "exact source file set")
environment = dict(os.environ)
environment["GOTOOLCHAIN"] = "local"
environment["GOWORK"] = "off"
with tempfile.TemporaryDirectory(prefix="uap1130-gemini-format-", dir=os.environ["RUNNER_TEMP"]) as temporary:
    scratch = Path(temporary)
    version = subprocess.check_output(["go", "env", "GOVERSION"], cwd=scratch, env=environment, timeout=15, text=True).strip()
    require(version == "go1.26.11", "pinned formatter toolchain")
    goroot = subprocess.check_output(["go", "env", "GOROOT"], cwd=scratch, env=environment, timeout=15, text=True).strip()
    formatter = Path(goroot) / "bin" / "gofmt"
    receipts = []
    for name in sorted(EXPECTED_NAMES):
        source = ROOT / "input" / name
        require(source.is_file() and not source.is_symlink(), "ordinary input")
        before = source.read_bytes()
        require(len(before) <= 131072 and git_blob(before) == manifest["inputs"][name], "input bytes")
        target = scratch / name
        target.write_bytes(before)
        subprocess.run([str(formatter), "-w", str(target)], cwd=scratch, env=environment, check=True, timeout=30, stdin=subprocess.DEVNULL)
        after = target.read_bytes()
        require(len(after) <= 131072, "bounded formatted source")
        listing = subprocess.check_output([str(formatter), "-l", str(target)], cwd=scratch, env=environment, timeout=30)
        require(not listing, "formatting idempotence")
        receipt = {
            "kind": "gofmt_source",
            "file": name,
            "input_blob": manifest["inputs"][name],
            "formatted_blob": git_blob(after),
            "bytes": len(after),
            "sha256": hashlib.sha256(after).hexdigest(),
            "content": after.decode("utf-8"),
        }
        receipts.append({key: value for key, value in receipt.items() if key != "content"})
        print(json.dumps(receipt, sort_keys=True), flush=True)
    print(json.dumps({
        "kind": "gofmt_summary",
        "status": "formatting-complete",
        "toolchain": version,
        "manifest_sha256": hashlib.sha256(manifest_bytes).hexdigest(),
        "base_commit": manifest["base_commit"],
        "candidate_product_code_executed": False,
        "files": receipts,
    }, sort_keys=True), flush=True)
