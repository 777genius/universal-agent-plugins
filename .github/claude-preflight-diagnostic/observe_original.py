"""Observe exact ee6d genuine Claude fixture; preserve its native and custody behavior."""
import argparse
import hashlib
from itertools import islice
import json
import os
from pathlib import Path
import re
import runpy
import stat
import subprocess
import sys
import time
import unittest

HEAD = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
PINS = {
    "scripts/test_marketing_kit_claude_retirement.py": "0ad598ed18ba88f3e0589b191b380461c866c7b2",
    "scripts/marketing_kit_claude_retirement.py": "c96774600899745327892d6e24e9a47c68c0ee2a",
    "scripts/claude_cache_retirement_audit.py": "ecb56574b3e892be42cb6c79c3df346268c522c6",
    "scripts/native_client_research.py": "c28e5f88dc26fa58efd45492b41ad899e6335605",
}
TEMP = re.compile(r"\.claude\.json\.tmp\.[1-9][0-9]{0,9}\.[0-9a-f]{12}")
METHOD = "test_real_native_four_plugin_initialize_retains_only_bound_passive_usage"
MAX_OUTPUT = 2 << 20
emitted = 0

def require(value, reason):
    if not value:
        raise ValueError(reason)

def emit(value):
    global emitted
    body = json.dumps(value, sort_keys=True, allow_nan=False)
    emitted += len(body.encode()) + 1
    require(emitted <= MAX_OUTPUT, "diagnostic_output_bound")
    print(body, flush=True)

def git(source, *args):
    return subprocess.check_output(["git", "-C", str(source), *args],
                                   stderr=subprocess.DEVNULL, timeout=30, text=True).strip()

def metadata(profile, case):
    """No file contents, symlink resolution or following candidate aliases."""
    try:
        require(profile.is_absolute() and case.is_absolute()
                and profile.is_relative_to(case), "profile_authority")
        for ancestor in (profile, *profile.parents):
            if ancestor == case.parent:
                break
            info = ancestor.lstat()
            require(stat.S_ISDIR(info.st_mode) and not stat.S_ISLNK(info.st_mode),
                    "profile_ancestor")
        rows = []
        entries = list(islice(profile.iterdir(), 257))
        require(len(entries) <= 256, "profile_entry_bound")
        for path in sorted(entries):
            if path.name != ".claude.json" and not TEMP.fullmatch(path.name):
                continue
            info = path.lstat()
            rows.append({"name": path.name, "type": stat.S_IFMT(info.st_mode),
                         "mode": oct(stat.S_IMODE(info.st_mode)), "dev": info.st_dev,
                         "inode": info.st_ino, "nlink": info.st_nlink,
                         "uid": info.st_uid, "gid": info.st_gid,
                         "size": info.st_size, "mtime_ns": info.st_mtime_ns,
                         "ctime_ns": info.st_ctime_ns})
        return {"files": rows}
    except Exception as error:
        return {"observation_error_type": type(error).__name__}

def group_observation(process):
    try:
        os.killpg(process.pid, 0)
        existence = "exists"
    except ProcessLookupError:
        existence = "absent"
    except PermissionError:
        existence = "permission_denied"
    except OSError as error:
        existence = "os_error_" + str(error.errno)
    # Do not call poll/wait: those would add reaping beyond the original code.
    return {"leader_pid": process.pid, "leader_returncode_observed": process.returncode,
            "group_zero_signal": existence,
            "boundary": "Group existence is not proof of a live writer; zombies may exist."}

class RecordingResult(unittest.TestResult):
    def __init__(self):
        super().__init__()
        self.details = []
    def addError(self, test, error):
        super().addError(test, error)
        self.record("error", error)
    def addFailure(self, test, error):
        super().addFailure(test, error)
        self.record("failure", error)
    def record(self, kind, error):
        detail = {"kind": kind, "exception_type": error[0].__name__}
        diagnostic = getattr(error[1], "passive_file_custody_diagnostics", None)
        if isinstance(diagnostic, dict):
            detail["passive_file_custody"] = diagnostic
        self.details.append(detail)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--repetitions", type=int, default=5)
    args = parser.parse_args()
    require(os.name == "posix" and sys.platform == "linux", "linux_fixture")
    require(1 <= args.repetitions <= 5, "repetition_bound")
    source = args.source.resolve(strict=True)
    require(git(source, "rev-parse", "HEAD") == HEAD
            and git(source, "rev-parse", "HEAD^{tree}") == TREE, "source_identity")
    require(not git(source, "status", "--porcelain", "--untracked-files=all"), "clean_source")
    for path, blob in PINS.items():
        require(git(source, "rev-parse", "HEAD:" + path) == blob
                and git(source, "hash-object", path) == blob, "source_blob")
    sys.dont_write_bytecode = True
    sys.path.insert(0, str(source / "scripts"))
    original_run_path = runpy.run_path
    active_case = [0]
    sequence = [0]
    observed_calls = []
    def instrumented_run_path(path, *positional, **keywords):
        namespace = original_run_path(path, *positional, **keywords)
        if Path(path).resolve() != source / "scripts/native_client_research.py":
            return namespace
        original_probe = namespace["run_probe"]
        globals_ = original_probe.__globals__
        original_kill = globals_["kill_group"]
        original_subprocess = globals_["subprocess"]
        active = [None]
        def observed_kill(process):
            if active[0] is not None:
                active[0]["cleanup_calls"].append(
                    {"monotonic_ns": time.monotonic_ns(), **group_observation(process)})
            return original_kill(process)
        class SubprocessProxy:
            def __getattr__(self, name):
                return getattr(original_subprocess, name)
            def Popen(self, *a, **kw):
                process = original_subprocess.Popen(*a, **kw)
                if active[0] is not None:
                    active[0]["leader_pid"] = process.pid
                return process
        globals_["kill_group"] = observed_kill
        globals_["subprocess"] = SubprocessProxy()
        def observed_probe(argv, cwd, env, output, label, *a, **kw):
            sequence[0] += 1
            case = Path(output)
            profile = Path(env["CLAUDE_CONFIG_DIR"])
            require(kw.get("timeout") == 60 and kw.get("memory_only") is True
                    and kw.get("umask") == 0o077 and not a, "original_probe_contract")
            category = ("initialize" if "-p" in argv else
                        "version" if argv[1:] == ["--version"] else
                        " ".join(argv[1:4]) if argv[1:3] == ["plugin", "marketplace"] else
                        " ".join(argv[1:3]))
            row = {"kind": "native_probe_observation", "case": active_case[0],
                   "sequence": sequence[0], "label": label, "argv_category": category,
                   "start_monotonic_ns": time.monotonic_ns(),
                   "before": metadata(profile, case), "cleanup_calls": []}
            active[0] = row
            try:
                result = original_probe(argv, cwd, env, output, label, *a, **kw)
                record = result[0]
                row["probe"] = {key: record.get(key) for key in
                    ("exit", "elapsed_seconds", "stdout_bytes", "stderr_bytes",
                     "stdout_sha256", "stderr_sha256", "stdin_written",
                     "stdin_response_confirmed")}
                row["probe"]["error_present"] = record.get("error") is not None
                return result
            except BaseException as error:
                row["probe_exception_type"] = type(error).__name__
                raise
            finally:
                row["end_monotonic_ns"] = time.monotonic_ns()
                row["after"] = metadata(profile, case)
                active[0] = None
                observed_calls.append(row)
                emit(row)
        namespace["run_probe"] = observed_probe
        return namespace
    outcomes = []
    runpy.run_path = instrumented_run_path
    try:
        suite_namespace = original_run_path(str(source / "scripts/test_marketing_kit_claude_retirement.py"))
        for repetition in range(1, args.repetitions + 1):
            active_case[0] = repetition
            result = RecordingResult()
            suite_namespace["SignedClosureRetirementContracts"](METHOD).run(result)
            outcome = {"case": repetition, "tests_run": result.testsRun,
                       "errors": result.details, "skips": len(result.skipped),
                       "fixture_success": result.wasSuccessful() and not result.skipped}
            outcomes.append(outcome)
            emit({"kind": "fixture_diagnostic_case", **outcome})
            if not outcome["fixture_success"]:
                break
    finally:
        runpy.run_path = original_run_path
    require(all(outcome["tests_run"] == 1 for outcome in outcomes), "fixture_execution")
    require(not git(source, "diff", "--name-only"), "tracked_source_unchanged")
    emit({"kind": "claude_native_fixture_diagnostic", "status": "diagnostic-complete",
          "source": HEAD, "tree": TREE, "pins": PINS, "cases": outcomes,
          "native_probe_count": len(observed_calls), "runtime_pass_qualified": False,
          "original_timeout_argv_eof_kill_and_oracles_unchanged": True,
          "boundary": "Metadata and original process-group cleanup observations only; sampling can perturb scheduling and miss intermediate states. No config contents, no writer-closure or Marketing lifecycle qualification."})

if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        print(json.dumps({"status": "diagnostic-error", "exception_type": type(error).__name__,
                          "runtime_pass_qualified": False}), flush=True)
        raise SystemExit(1)
