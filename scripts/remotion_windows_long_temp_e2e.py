"""Real pinned Remotion Skill lifecycle on short and default-long Windows TEMP.

Reuses the existing published/native case auditor with a source-built CLI.
No alternate success interpretation, fixture edit or native trust bypass.
"""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import stat
import subprocess
import tempfile

FIXTURE_SHA256 = "e22cb3b5b23e74a9e03b55e24a684ab93038f89cf18e28fd5d9755175754c0d9"
REMOTION_SHA = "c7cb2fdcacd134fb2ccb9b7a44f9ffa44e467271"

def temp_root_authority(path):
    """Capture only real directory identities, including every named ancestor."""
    def identity(info):
        if (not stat.S_ISDIR(info.st_mode)
                or getattr(info, "st_file_attributes", 0) & 0x400
                or getattr(info, "st_reparse_tag", 0) != 0):
            raise ValueError("created TEMP root or ancestor is redirected")
        return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
                getattr(info, "st_file_attributes", None), getattr(info, "st_reparse_tag", None))

    return tuple((member, identity(member.lstat())) for member in (path, *path.parents))


def physical_temp_root_with_authority(path, original=None):
    """Hand off the same freshly created directory before any case baseline."""
    original = temp_root_authority(path) if original is None else original
    physical = path.resolve(strict=True)
    if temp_root_authority(path) != original:
        raise ValueError("created TEMP directory authority changed during handoff")
    resolved = temp_root_authority(physical)
    if resolved[0][1] != original[0][1] or resolved[1][1] != original[1][1]:
        raise ValueError("physical TEMP directory differs from the created original")
    return physical, resolved


def physical_temp_root(path, original=None):
    """Preserve the existing Path-only handoff for source-native callers."""
    return physical_temp_root_with_authority(path, original)[0]


def main():
    if os.name != "nt":
        raise SystemExit("genuine Windows runner required")
    repo = Path(__file__).resolve().parent.parent
    fixture_path = repo / "tests/live-install/fixtures.json"
    report = Path(os.environ["RUNNER_TEMP"]) / "remotion-windows-source-longtemp.json"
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

    cli = Path(os.environ["UAP_SOURCE_CLI"]).resolve(strict=True)
    if not cli.is_file() or cli.suffix.lower() != ".exe":
        raise SystemExit("source-built Windows CLI executable missing")
    evidence = {
        "source_checkout_sha": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=repo, text=True).strip(),
        "fixture_sha256": FIXTURE_SHA256,
        "fixture_worktree_eol": ("unchanged" if checkout_bytes == fixture_bytes else "crlf-only"),
        "remotion_commit": REMOTION_SHA,
        "cli_path_kind": "source-built-windows",
        "results": {},
        "temp_roots": {},
    }
    failures = []
    created_roots, physical_roots = {}, {}
    try:
        for label, options in (
                ("runner-temp", {"prefix": "uap-remotion-short-", "dir": os.environ["RUNNER_TEMP"]}),
                ("default-windows-temp", {"prefix": "uap-live-30x30-"})):
            created = Path(tempfile.mkdtemp(**options))
            created_roots[label] = (created, None)
            evidence["temp_roots"][label] = {
                "created_path": str(created), "created_root_chars": len(str(created / "skill-24")),
                "cleanup": "retained-unverified",
            }
            authority = temp_root_authority(created)
            created_roots[label] = (created, authority)
            physical_roots[label] = physical_temp_root(created, authority)
            evidence["temp_roots"][label]["root_chars"] = len(str(physical_roots[label] / "skill-24"))
        short, long = physical_roots["runner-temp"], physical_roots["default-windows-temp"]
        created_lengths = {label: row["created_root_chars"]
                           for label, row in evidence["temp_roots"].items()}
        short_length = len(str(short / "skill-24"))
        long_length = len(str(long / "skill-24"))
        for shorter, longer in ((created_lengths["runner-temp"], created_lengths["default-windows-temp"]),
                                (short_length, long_length)):
            if longer < 65 or longer <= shorter:
                raise RuntimeError("default Windows TEMP is not longer than runner TEMP")
        for label, root in (("runner-temp", short), ("default-windows-temp", long)):
            try:
                stage = "native-case"
                row = audit.do_case(str(cli), "codex", "skill", item, 24, root,
                                    fixtures["plugin_declared_names"], fixtures["signed_release_pins"])
                evidence["results"][label] = {"root_chars": len(str(root / "skill-24")),
                                              "created_root_chars": created_lengths[label],
                                              "case": row}
                stage = "native-proof"
                if not row.get("codex_runtime_proof"):
                    raise RuntimeError("strict native Codex runtime proof is missing")
                stage = "case-result"
                if row.get("status") != "passed":
                    print(json.dumps({"case": label, "status": row.get("status"),
                                      **audit.failed_case_diagnostics(row)}), flush=True)
                    failures.append(f"{label}: native E2E case did not PASS")
            except Exception as error:
                diagnostics = {"stage": stage, "error_type": type(error).__name__,
                               "error": repr(error)[:1800],
                               "error_traceback": audit.bounded_error_traceback(error)}
                print(json.dumps({"case": label, "status": "harness-error",
                                  **diagnostics}), flush=True)
                failures.append(f"{label}: {type(error).__name__}")
                evidence["results"].setdefault(label, {
                    "root_chars": len(str(root / "skill-24")),
                    "created_root_chars": created_lengths[label]}).update(diagnostics)
    except Exception as error:
        failures.append(f"TEMP setup: {type(error).__name__}")
        evidence["setup_error"] = {"error_type": type(error).__name__, "error": str(error)[:1800]}
    finally:
        # Retain these two ephemeral fixture roots for evidence. Even a final
        # identity check cannot authorize a later recursive pathname deletion.
        # Product uninstall inside each case remains part of audit.do_case.
        for label, (created, authority) in created_roots.items():
            try:
                if authority is None or temp_root_authority(created) != authority:
                    raise ValueError("created TEMP root authority is unverified or changed")
                evidence["temp_roots"][label]["cleanup"] = "retained-for-evidence"
            except Exception as error:
                failures.append(f"{label}: TEMP ownership {type(error).__name__}")
                evidence["temp_roots"][label].update({
                    "cleanup": "retained-unverified", "cleanup_error_type": type(error).__name__,
                    "cleanup_error": str(error)[:1800],
                })
        report.write_text(json.dumps(evidence, indent=2) + "\n", encoding="utf-8")
    if failures:
        raise SystemExit("; ".join(failures))
    print("Real Codex Remotion native lifecycle PASS in both short and default-long Windows TEMP")


if __name__ == "__main__":
    main()
