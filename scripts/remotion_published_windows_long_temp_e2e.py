"""Real pinned Remotion Skill lifecycle on short and default-long Windows TEMP.

Reuses the existing published/native case auditor with a published npm CLI pinned to release 0.1.116.
The immutable 0.1.102 historical run (45478547843) failed public Ready:
that release always requested native verification after a successful add.
0.1.116 contains Codex completion logic; it must pass the unchanged strict
native and public-Ready oracle. The separate 0.1.101 negative control remains.
No alternate success interpretation, fixture edit or native trust bypass.
"""

import hashlib
import importlib.util
import json
import os
import re
import stat
import traceback
from pathlib import Path
from runpy import run_path
import time
import shutil
import subprocess
import tempfile

from remotion_windows_long_temp_e2e import physical_temp_root_with_authority, temp_root_authority

FIXTURE_SHA256 = "e22cb3b5b23e74a9e03b55e24a684ab93038f89cf18e28fd5d9755175754c0d9"
REMOTION_SHA = "c7cb2fdcacd134fb2ccb9b7a44f9ffa44e467271"


_WINDOWS_CUSTODY = run_path(str(Path(__file__).with_name("gemini_windows_custody.py")))

def acquire_published_cli():
    """Authenticate the installed npm release before creating custody profiles."""
    npm = shutil.which("npm.cmd")
    node = shutil.which("node")
    if not npm or not node:
        raise SystemExit("published npm acquisition tools missing")
    root = subprocess.run([npm, "root", "--global"], capture_output=True, text=True, encoding="utf-8",
                          errors="strict", timeout=30)
    if root.returncode != 0 or root.stderr or len(root.stdout) > 32768:
        raise SystemExit("published npm package root query failed")
    package = Path(root.stdout.strip()) / "universal-agent-plugins"
    if not package.is_absolute():
        raise SystemExit("published npm package root is not absolute")
    script = r"""
const fs = require("node:fs");
const path = require("node:path");
const packageRoot = process.argv[1];
const pkg = JSON.parse(fs.readFileSync(path.join(packageRoot, "package.json"), "utf8"));
if (pkg.name !== "universal-agent-plugins" || pkg.version !== "0.1.116")
  throw new Error("installed npm package identity mismatch");
const bootstrap = require(path.join(packageRoot, "lib", "bootstrap.js"));
const platform = require(path.join(packageRoot, "lib", "platform.js")).detectPlatform();
if (platform.key !== "windows-amd64") throw new Error("published Windows platform mismatch");
const release = bootstrap.loadRelease(packageRoot, platform);
if (release.version !== "0.1.116") throw new Error("published release version mismatch");
bootstrap.ensureBinary({packageRoot}).then(selected => {
  if (selected.version !== release.version || selected.publicAuthoring === true)
    throw new Error("acquired release mismatch");
  process.stdout.write(JSON.stringify({binary_path: selected.binaryPath, version: release.version,
    asset: release.asset, package_name: pkg.name, package_version: pkg.version}));
}).catch(error => { process.stderr.write(String(error.message)); process.exitCode = 1; });
"""
    environment = dict(os.environ)
    for key in ("AGENTPLUGINS_INTERNAL_PROOF_MODE", "AGENTPLUGINS_INTERNAL_PROOF_BINARY"):
        environment.pop(key, None)
    acquired = subprocess.run([node, "-e", script, str(package)], capture_output=True,
                              text=True, encoding="utf-8", errors="strict", timeout=30, env=environment)
    if acquired.returncode != 0 or acquired.stderr or len(acquired.stdout) > 65536:
        raise SystemExit("published npm binary acquisition failed")
    receipt = json.loads(acquired.stdout)
    if (type(receipt) is not dict or receipt.get("version") != "0.1.116"
            or receipt.get("package_name") != "universal-agent-plugins"
            or receipt.get("package_version") != "0.1.116"):
        raise SystemExit("published npm binary identity mismatch")
    asset = receipt.get("asset")
    if (type(asset) is not dict
            or asset.get("file") != "agentplugins_0.1.116_windows_amd64.exe"
            or type(asset.get("size")) is not int or asset["size"] <= 0
            or type(asset.get("sha256")) is not str
            or not re.fullmatch("[0-9a-f]{64}", asset["sha256"])):
        raise SystemExit("published npm Windows asset pin invalid")
    cli = Path(receipt.get("binary_path", ""))
    if not cli.is_absolute() or cli.suffix.lower() != ".exe":
        raise SystemExit("published npm binary path invalid")
    # Reuse the Windows observer's held NTFS parent/member authority.
    # This claim ends when these verification handles close; lifecycle calls
    # retain the existing auditor's own custody and acceptance requirements.
    deadline = time.monotonic() + 7200
    custody = _WINDOWS_CUSTODY["Custody"](lambda: deadline, protect_execution=True)
    try:
        cli = cli.resolve(strict=True)
        custody.hold(cli.parent)
        fd, size = custody.open_file(cli, asset["size"])
        if size != asset["size"]:
            raise SystemExit("published npm binary size mismatch")
        custody.guard()
        digest = hashlib.sha256()
        remaining = asset["size"] + 1
        observed = 0
        while remaining:
            custody.guard()
            chunk = os.read(fd, min(1 << 20, remaining))
            if not chunk:
                break
            observed += len(chunk)
            remaining -= len(chunk)
            digest.update(chunk)
        custody.guard()
        if observed != asset["size"] or digest.hexdigest() != asset["sha256"]:
            raise SystemExit("published npm binary digest or custody mismatch")
    except BaseException:
        custody.close()
        raise
    return cli, {"package_name": receipt["package_name"], "package_version": receipt["package_version"],
                 "asset": asset, "sha256_verified": True,
                 "acquisition_scope": "runner-before-isolated-cases",
                 "binary_verification": "held-ntfs-parents-and-file",
                 "verification_custody_closed_before_lifecycle": False}, custody


def sanitized_failure_site(error, repo):
    """Report only source basename, line and function; never exception text."""
    scripts = (repo / "scripts").resolve()
    for frame in reversed(traceback.extract_tb(error.__traceback__)):
        filename = Path(frame.filename)
        if (filename.parent.resolve() == scripts
                and re.fullmatch(r"[A-Za-z0-9_-]{1,80}\.py", filename.name)
                and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]{0,79}", frame.name)
                and type(frame.lineno) is int and 0 < frame.lineno < 100000):
            return {"file": filename.name, "line": frame.lineno, "function": frame.name}
    return {"file": "unqualified", "line": 0, "function": "unqualified"}


DIAGNOSTIC_LIMIT = 16


def diagnostic_path(path, root):
    """Lexical labels only: never resolve a failed authority to label it."""
    if not isinstance(path, Path):
        return {"role": "unqualified"}
    case = root / "skill-24"
    known = {
        case: "case", case / "home": "home", case / "project": "project",
        case / "uap-data": "uap-data", case / "tmp": "temporary",
        case / "home/.codex": "codex-profile",
        case / "home/.local": "local",
        case / "home/.local/state": "local-state",
        case / "home/.local/state/codex-sqlite": "sqlite-runtime",
    }
    try:
        relative = path.relative_to(root).as_posix()
    except ValueError:
        return {"role": "outside-disposable-root"}
    if len(relative) > 4096:
        return {"role": "overlong-disposable-key"}
    return {"role": known.get(path, "other-disposable-entry"),
            "key_sha256": hashlib.sha256(relative.encode("utf-8", "surrogatepass")).hexdigest()}


def snapshot_key_area(key):
    """Label an already held key lexically; never authorize or reread a path."""
    if type(key) is not str or len(key) > 4096:
        return "unqualified"
    normalized = key.replace("\\", "/")
    for prefix, area in (
            ("home/.codex/skills/.system/", "codex-system-skills"),
            ("home/.local/state/codex-sqlite/", "sqlite-runtime"),
            ("home/.codex/", "codex-profile"),
            ("home/", "other-home")):
        if normalized.startswith(prefix):
            return area
    return "other-protected-root"


def held_snapshot_read_failures(local, retained_entries):
    """Project only source-enumerated causes bound to retained unreadable keys."""
    try:
        held = local.get("snapshot_failures")
        if type(held) is not dict or type(held.get("entries")) is not list:
            return []
        keys = {entry["key_sha256"]: {candidate["root_index"]
                                     for candidate in entry["root_candidates"]}
                for entry in retained_entries}
        operations = {"initial-lstat", "open", "opened-fstat", "read",
                      "final-fstat", "final-lstat", "close", "walk"}
        reasons = {"opened-identity-changed", "read-size-changed", "held-identity-changed",
                   "name-identity-changed", "os-error", "value-error", "walk-error"}
        result = []
        for entry in held["entries"][:DIAGNOSTIC_LIMIT]:
            if type(entry) is not dict:
                continue
            key, index = entry.get("key_sha256"), entry.get("root_index")
            if (type(key) is not str or key not in keys
                    or type(index) is not int or index not in keys[key]):
                continue
            operation, reason = entry.get("operation"), entry.get("reason")
            record = {
                "key_sha256": key, "root_index": index,
                "operation": operation if type(operation) is str and operation in operations else "unavailable",
                "reason": reason if type(reason) is str and reason in reasons else "unavailable",
            }
            for name in ("errno", "winerror"):
                value = entry.get(name)
                record[name] = value if type(value) is int and 0 <= value <= 65535 else None
            result.append(record)
        return result
    except Exception:
        return []


def snapshot_failure_facts(local, root):
    state, roots = local.get("state"), local.get("roots")
    if type(state) is not dict or type(roots) is not tuple:
        return {"category": "snapshot-context-unavailable"}
    entries, count, overlong = [], 0, 0
    for key, value in state.items():
        if type(key) is not str or type(value) is not str or value != "unreadable":
            continue
        count += 1
        if len(key) > 4096:
            overlong += 1
            continue
        if len(entries) >= DIAGNOSTIC_LIMIT:
            continue
        roles = []
        for index, protected in enumerate(roots[:DIAGNOSTIC_LIMIT]):
            if isinstance(protected, Path) and key.startswith(protected.name + "/"):
                roles.append({"root_index": index, **diagnostic_path(protected, root)})
        entries.append({"key_sha256": hashlib.sha256(key.encode("utf-8", "surrogatepass")).hexdigest(),
                        "root_candidates": roles, "area": snapshot_key_area(key)})
    return {"category": "protected-snapshot-unreadable", "unreadable_count": count,
            "entries": entries, "entries_omitted": max(0, count - len(entries)),
            "overlong_keys": overlong,
            "read_failures": held_snapshot_read_failures(local, entries)}


def directory_failure_facts(local, root):
    path, info = local.get("path"), local.get("info")
    if not isinstance(path, Path) or not isinstance(info, os.stat_result):
        return {"category": "directory-context-unavailable"}
    attributes = getattr(info, "st_file_attributes", None)
    return {"category": "directory-guard-refused", **diagnostic_path(path, root),
            "held_directory": stat.S_ISDIR(info.st_mode),
            "held_symlink": stat.S_ISLNK(info.st_mode),
            "held_reparse": bool(attributes & 0x400) if type(attributes) is int else None,
            "canonical_relation": "not-retained-by-guard"}


def sanitized_failure_diagnostics(error, repo, root):
    """Project held guard facts; no native bytes, paths, or error messages."""
    scripts = (repo / "scripts").resolve()
    chain, guards = [], []
    cursor = error.__traceback__
    while cursor is not None:
        frame = cursor.tb_frame
        filename = Path(frame.f_code.co_filename)
        function = frame.f_code.co_name
        if (filename.parent.resolve() == scripts
                and re.fullmatch(r"[A-Za-z0-9_-]{1,80}\.py", filename.name)
                and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]{0,79}", function)
                and 0 < cursor.tb_lineno < 100000):
            chain.append({"file": filename.name, "line": cursor.tb_lineno, "function": function})
            guard = None
            if (filename.name, function) == ("live-install-audit.py", "scoped_snapshot"):
                guard = snapshot_failure_facts(frame.f_locals, root)
            elif (filename.name, function) == ("codex_runtime_audit.py", "_real_directory"):
                guard = directory_failure_facts(frame.f_locals, root)
            if guard is not None:
                guards.append(guard)
        cursor = cursor.tb_next
    return {"source_chain": chain[-DIAGNOSTIC_LIMIT:],
            "source_chain_omitted": max(0, len(chain) - DIAGNOSTIC_LIMIT),
            "guards": guards[-DIAGNOSTIC_LIMIT:],
            "guards_omitted": max(0, len(guards) - DIAGNOSTIC_LIMIT)}


def emit_failure_diagnostics(error, repo, root, cohort):
    """Publish only bounded sanitized facts; preserve the original refusal."""
    label = cohort if cohort in ("runner-temp", "default-windows-temp") else "unqualified"
    try:
        diagnostic = sanitized_failure_diagnostics(error, repo, root)
        encoded = json.dumps(diagnostic, ensure_ascii=True, allow_nan=False, sort_keys=True)
        if len(encoded) > 64 << 10:
            raise ValueError("diagnostic bound exceeded")
    except Exception:
        diagnostic = {"category": "diagnostic-unavailable"}
        encoded = '{"category":"diagnostic-unavailable"}'
    try:
        print(f"Remotion failure diagnostics [{label}]: {encoded}", flush=True)
    except OSError:
        pass
    return diagnostic


def main():
    if os.name != "nt":
        raise SystemExit("genuine Windows runner required")
    repo = Path(__file__).resolve().parent.parent
    fixture_path = repo / "tests/live-install/fixtures.json"
    report = Path(os.environ["RUNNER_TEMP"]) / "remotion-windows-published-0.1.116.json"
    # Windows checkout may convert LF to CRLF. Bind the immutable fixture to
    # Git's committed object, then accept only that exact platform conversion
    # in the disposable worktree; never invent or rewrite fixture bytes.
    fixture_bytes = subprocess.check_output(
        ["git", "show", "HEAD:tests/live-install/fixtures.json"], cwd=repo)
    checkout_bytes = fixture_path.read_bytes()
    if hashlib.sha256(fixture_bytes).hexdigest() != FIXTURE_SHA256:
        report.write_text(json.dumps({"stage": "fixture", "reason": "git-blob-digest"}) + "\n")
        raise SystemExit("immutable Git fixture SHA-256 mismatch")
    if checkout_bytes not in (fixture_bytes, fixture_bytes.replace(b"\n", b"\r\n")):
        report.write_text(json.dumps({"stage": "fixture", "reason": "unexpected-worktree-bytes"}) + "\n")
        raise SystemExit("checkout modified immutable fixture beyond Windows EOL conversion")
    fixtures = json.loads(fixture_bytes)
    item = fixtures["skills"][24]
    if item["name"] != "remotion-best-practices" or REMOTION_SHA not in item["source"]:
        raise SystemExit("wrong immutable Remotion skill source")

    module_path = repo / "scripts/live-install-audit.py"
    spec = importlib.util.spec_from_file_location("uap_remotion_audit", module_path)
    audit = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(audit)
    audit.validate_fixtures(fixtures)

    shim = shutil.which("agentplugins")
    if not shim:
        raise SystemExit("published npm CLI shim missing")
    launcher = Path(shim).resolve(strict=True)
    if not launcher.is_file() or launcher.suffix.lower() not in (".cmd", ".exe"):
        raise SystemExit("published Windows CLI shim invalid")
    launcher_version = subprocess.run([str(launcher), "version"], capture_output=True, text=True,
                                     encoding="utf-8", errors="strict", timeout=30)
    if launcher_version.returncode != 0 or launcher_version.stdout.strip() != "agentplugins 0.1.116":
        raise SystemExit("published npm CLI version does not match 0.1.116")
    # Acquisition refusal is bounded and never supplies a native result.
    report.write_text(json.dumps({"stage": "acquisition", "status": "incomplete"}) + "\n", encoding="utf-8")
    cli, acquisition, execution_lease = acquire_published_cli()
    close_attempted = False
    def close_execution_lease():
        nonlocal close_attempted
        if not close_attempted:
            close_attempted = True
            execution_lease.close()
    try:
        try:
            execution_lease.guard()
            version = subprocess.run([str(cli), "version"], capture_output=True, text=True,
                                     encoding="utf-8", errors="strict", timeout=30)
            execution_lease.guard()
            if version.returncode != 0 or version.stdout.strip() != "agentplugins 0.1.116":
                raise SystemExit("published executable version does not match 0.1.116")
        except BaseException as primary:
            try:
                close_execution_lease()
            except BaseException as secondary:
                primary.add_note("custody close also failed: " + type(secondary).__name__)
            raise
        evidence = {
            "source_checkout_sha": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=repo, text=True).strip(),
            "fixture_sha256": FIXTURE_SHA256,
            "fixture_worktree_eol": ("unchanged" if checkout_bytes == fixture_bytes else "crlf-only"),
            "remotion_commit": REMOTION_SHA,
            "cli_path_kind": "published-npm-acquired-windows-executable",
            "npm_acquisition": acquisition,
            "lifecycle_execution": "held-verified-published-binary-direct",
            "published_version": version.stdout.strip(),
            "published_tag": "agentplugins-v0.1.116",
            "results": {},
            "temp_roots": {},
        }
        failures = []
        created_roots, physical_roots, physical_authorities = {}, {}, {}
        try:
            for label, options in (
                    ("runner-temp", {"prefix": "uap-remotion-short-", "dir": os.environ["RUNNER_TEMP"]}),
                    ("default-windows-temp", {"prefix": "uap-live-30x30-"})):
                created = Path(tempfile.mkdtemp(**options))
                created_roots[label] = (created, None)
                evidence["temp_roots"][label] = {
                    "created_root_chars": len(str(created / "skill-24")),
                    "cleanup": "retained-unverified",
                }
                authority = temp_root_authority(created)
                created_roots[label] = (created, authority)
                physical_roots[label], physical_authorities[label] = physical_temp_root_with_authority(created, authority)
                evidence["temp_roots"][label]["root_chars"] = len(str(physical_roots[label] / "skill-24"))
            short, long = physical_roots["runner-temp"], physical_roots["default-windows-temp"]
            created_lengths = {label: row["created_root_chars"]
                               for label, row in evidence["temp_roots"].items()}
            for shorter, longer in (
                    (created_lengths["runner-temp"], created_lengths["default-windows-temp"]),
                    (len(str(short / "skill-24")), len(str(long / "skill-24")))):
                if longer < 65 or longer <= shorter:
                    raise RuntimeError("default Windows TEMP is not longer than runner TEMP")
            for label, root in (("runner-temp", short), ("default-windows-temp", long)):
                try:
                    execution_lease.guard()
                    if temp_root_authority(root) != physical_authorities[label]:
                        raise RuntimeError("TEMP handoff authority changed")
                    row = audit.do_case(str(cli), "codex", "skill", item, 24, root,
                                        fixtures["plugin_declared_names"], fixtures["signed_release_pins"])
                    execution_lease.guard()
                    if temp_root_authority(root) != physical_authorities[label]:
                        raise RuntimeError("TEMP handoff authority changed")
                    evidence["results"][label] = {"root_chars": len(str(root / "skill-24")), "case": row}
                    if not row.get("codex_runtime_proof"):
                        raise RuntimeError("strict native Codex runtime proof is missing")
                    if row.get("status") != "passed":
                        failures.append(f"{label}: native E2E case did not PASS")
                except Exception as error:
                    site = sanitized_failure_site(error, repo)
                    diagnostic = emit_failure_diagnostics(error, repo, root, label)
                    # The workflow log and artifact identify only an allowed source
                    # coordinate, never exception text, paths or native profile data.
                    failures.append(f"{label}: {type(error).__name__} at "
                                    f"{site['file']}:{site['line']}:{site['function']}")
                    evidence["results"].setdefault(label, {"root_chars": len(str(root / "skill-24"))}).update({
                        "error_type": type(error).__name__,
                        "source_site": site,
                        "failure_diagnostics": diagnostic,
                    })
        except Exception as error:
            failures.append(f"TEMP setup: {type(error).__name__}")
            evidence["setup_error"] = {"error_type": type(error).__name__,
                                       "source_site": sanitized_failure_site(error, repo)}
        finally:
            # Retain disposable roots; a pathname check cannot authorize a later
            # recursive deletion. Product removal remains inside audit.do_case.
            for label, (created, authority) in created_roots.items():
                try:
                    if authority is None or temp_root_authority(created) != authority:
                        raise ValueError("created TEMP root authority is unverified or changed")
                    evidence["temp_roots"][label]["cleanup"] = "retained-for-evidence"
                except Exception as error:
                    failures.append(f"{label}: TEMP ownership {type(error).__name__}")
                    evidence["temp_roots"][label].update({
                        "cleanup": "retained-unverified",
                        "cleanup_error_type": type(error).__name__,
                        "cleanup_source_site": sanitized_failure_site(error, repo),
                    })
            try:
                execution_lease.guard()
            except Exception:
                failures.append("published executable custody changed")
            finally:
                try:
                    close_execution_lease()
                except Exception as error:
                    failures.append("published executable custody close failed")
                    evidence["cleanup_error_type"] = type(error).__name__
            evidence["failures"] = list(failures)
            report.write_text(json.dumps(evidence, indent=2) + "\n", encoding="utf-8")
        if failures:
            raise SystemExit("; ".join(failures))
        print("Published npm 0.1.116 Codex Remotion lifecycle PASS in both Windows TEMP profiles")

    finally:
        close_execution_lease()


if __name__ == "__main__":
    main()
