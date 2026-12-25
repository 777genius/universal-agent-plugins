"""Windows owned file capture and Firebase lifecycle budget contracts."""
import hashlib
import json
import os
import subprocess
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class WindowsFirebaseBudgetContracts(unittest.TestCase):
    """Exercise the real lifecycle oracle with distinct cold and warm bounds."""

    def test_cold_budget_routes_once_and_timeout_never_qualifies_registration(self):
        audit = load_audit()
        pin = {"distribution": "777genius/firebase", "repository": "example/plugins",
               "path": "plugins/firebase", "revision": "a" * 40, "sequence": 1,
               "tree_digest": "sha256:" + "b" * 64, "manifest_digest": "sha256:" + "c" * 64}
        revision = {"distribution_id": pin["distribution"], "resolved_revision": pin["revision"],
                    "release_sequence": 1, "tree_digest": pin["tree_digest"],
                    "manifest_digest": pin["manifest_digest"]}
        matched = {"name": "firebase", "installation_id": "same-firebase-installation",
                   "source": "example/plugins/plugins/firebase", "clients": [{
                       "client_id": "claude", "scope": "user", "materialization": "materialized",
                       "activation": "active", "verification": "installation_verified",
                       "policy": "allowed", "authentication": "not_required", "package_revision": revision}],
                   "directory": {"product_id": "firebase", "recorded_distribution": pin["distribution"],
                                 "recorded_revision": pin["revision"], "recorded_release_sequence": 1}}
        for timeout_at in (None, 1, 2):
            with self.subTest(timeout_at=timeout_at), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                config = root / "plugin-06/home/.claude/firebase.json"
                state = {"installed": False, "adds": 0}
                calls = []

                def fake_call(argv, _env, _cwd, timeout=105, **options):
                    operation = argv[1]
                    calls.append((operation, timeout, options))
                    timed_out = False
                    if operation == "add":
                        state["adds"] += 1
                        config.parent.mkdir(parents=True, exist_ok=True)
                        config.write_text('{"firebase":{"command":"inert"}}', encoding="utf-8")
                        state["installed"] = True
                        timed_out = state["adds"] == timeout_at
                        data = {"actions": [{"component_support": [{"name": "firebase", "support": "native"}]}]}
                    else:
                        if operation == "remove":
                            config.unlink()
                            state["installed"] = False
                        data = {"installations": [matched] if state["installed"] else []}
                    # Even valid success JSON and durable registration cannot
                    # turn an expired command into a qualified installation.
                    return {"exit_code": None if timed_out else 0, "stdout_tail": "", "stderr_tail": "",
                            "timeout": timed_out, "_json": {"result": "success", "data": data}}

                with (patch.object(audit.sys, "platform", "win32"),
                      patch.object(audit, "call", side_effect=fake_call)):
                    row = audit.do_case("/unused/agentplugins", "claude", "plugin", "firebase",
                                        6, root, {}, {"firebase": pin})
                expected = [("add", 900, {"capture_files": True}), ("list", 30, {})]
                if timeout_at != 1:
                    expected += [("add", 180, {"capture_files": True}), ("list", 30, {}),
                                 ("remove", 60, {}), ("list", 30, {})]
                self.assertEqual(calls, expected)
                self.assertTrue(row["sentinels_preserved"])
                if timeout_at is None:
                    self.assertEqual(row["status"], "passed")
                    self.assertTrue(row["repeat_verified"])
                    self.assertTrue(row["removal_verified"])
                elif timeout_at == 1:
                    self.assertEqual(row["status"], "failed-install-residue")
                    self.assertTrue(row["failed_install_registered"])
                    self.assertFalse(row["repeat_verified"])
                    self.assertFalse(row["removal_verified"])
                else:
                    self.assertEqual(row["status"], "repeat-add-unqualified")
                    self.assertFalse(row["repeat_verified"])
                    self.assertTrue(row["removal_verified"])


@unittest.skipUnless(sys.platform == "win32", "owned file capture requires Windows jobs")
class WindowsOwnedFileCaptureContracts(unittest.TestCase):
    def test_copilot_repeat_log_private_windows_case(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve() / "case"
            audit.CLAUDE_RETIREMENT_AUDIT["_WINDOWS"]["fresh_case"](case)
            home = case / "home"
            logs = home / ".copilot" / "logs"
            logs.mkdir(parents=True)
            foreign = logs / "foreign.log"
            foreign.write_bytes(b"unchanged")
            roots = [home / ".copilot"]
            before = audit.snapshot(roots, include_directories=True)
            def admits():
                return audit.copilot_skill_repeat_log_only(
                    before, audit.snapshot(roots, include_directories=True), home, case)
            first, second, third = [logs / f"process-{index}-456.log" for index in (123, 789, 222)]
            first.write_bytes(b"")
            self.assertIn(r".copilot/logs\process-123-456.log", audit.snapshot(roots))
            self.assertTrue(admits())
            second.write_bytes(b"")
            self.assertTrue(admits())
            third.write_bytes(b"")
            extra = [logs / f"process-{index}-789.log" for index in range(5)]
            for path in extra:
                path.write_bytes(b"")
            self.assertTrue(admits())
            over = logs / "process-999-789.log"
            over.write_bytes(b"")
            self.assertFalse(admits())
            for path in (*extra, over, third):
                path.unlink()
            nested = logs / "unexpected-directory"
            nested.mkdir()
            self.assertFalse(admits())
            nested.rmdir()
            first.write_bytes(b"changed")
            self.assertFalse(admits())
            first.write_bytes(b"")
            foreign.write_bytes(b"changed")
            self.assertFalse(admits())
            foreign.write_bytes(b"unchanged")
            link = case / "second-name"
            os.link(first, link)
            self.assertFalse(admits())
            link.unlink()
            self.assertTrue(admits())

    def test_native_snapshot_reads_filename_execute_shims_and_readonly_files(self):
        import stat
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            runtime = root / "plugin-data/playwright/npm-runtime/locked/node_modules/.bin"
            runtime.mkdir(parents=True)
            body = b"inert Windows snapshot fixture\r\n"
            paths = []
            try:
                for suffix in ("cmd", "exe", "bat", "com", "json"):
                    for readonly in (False, True):
                        path = runtime / (str(readonly) + "." + suffix)
                        path.write_bytes(body)
                        paths.append(path)
                        path.chmod(0o444 if readonly else 0o666)
                        named = path.lstat()
                        fd = audit.NATIVE_ARTIFACTS["open_member"](path)
                        try:
                            opened = os.fstat(fd)
                            self.assertTrue(audit.NATIVE_ARTIFACTS["same_opened"](named, opened, path=path))
                            if suffix != "json":
                                self.assertEqual(named.st_mode, opened.st_mode | 0o111)
                                self.assertFalse(opened.st_mode & 0o111)
                                self.assertFalse(audit.NATIVE_ARTIFACTS["same_opened"](named, opened))
                            self.assertEqual(stat.S_IMODE(opened.st_mode), 0o444 if readonly else 0o666)
                        finally:
                            os.close(fd)
                        self.assertEqual(audit.native_file_digest(path), hashlib.sha256(body).hexdigest())
                snapshot = audit.scoped_snapshot([root])
                self.assertEqual(sum(value == hashlib.sha256(body).hexdigest() for value in snapshot.values()), 10)
            finally:
                for path in paths:
                    path.chmod(0o666)

    def environment(self, root):
        env = {key: value for key, value in os.environ.items()
               if key.upper() in {"PATH", "SYSTEMROOT", "WINDIR"}}
        env.update(HOME=str(root), USERPROFILE=str(root), TEMP=str(root), TMP=str(root))
        return env

    def test_timeout_and_exited_launcher_reap_only_owned_descendants(self):
        import ctypes as C
        from ctypes import wintypes as W
        from concurrent.futures import ThreadPoolExecutor
        import time

        # The capture deadline includes cold Python/bootstrap startup. Keep
        # fixture readiness in a smaller, independently enforced budget so an
        # explicit launcher exit cannot race the command timeout after release.
        startup_timeout, command_timeout = 10, 20
        api = C.WinDLL("kernel32", use_last_error=True)
        api.OpenProcess.argtypes, api.OpenProcess.restype = [W.DWORD, W.BOOL, W.DWORD], W.HANDLE
        api.WaitForSingleObject.argtypes, api.WaitForSingleObject.restype = [W.HANDLE, W.DWORD], W.DWORD
        api.CloseHandle.argtypes, api.CloseHandle.restype = [W.HANDLE], W.BOOL
        for capture_full, exit_leader in ((False, False), (False, True), (True, False), (True, True)):
            with self.subTest(capture_full=capture_full, exit_leader=exit_leader), TemporaryDirectory() as temporary:
                root = Path(temporary).resolve()
                audit = load_audit()
                gate, ready = root / "release-owned", root / "owned-ready"
                ambient = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(120)"],
                                           stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                                           stderr=subprocess.DEVNULL)
                child = "import time; time.sleep(120)"
                body = ("import json,os,subprocess,sys,time; from pathlib import Path; "
                        f"child=subprocess.Popen([sys.executable,'-c',{child!r}],stdin=subprocess.DEVNULL); "
                        f"pending=Path({str(root / 'owned-pids.pending')!r}); "
                        "pending.write_text(json.dumps([os.getpid(),child.pid])); "
                        f"pending.replace({str(root / 'owned-pids.json')!r}); "
                        f"Path({str(ready)!r}).write_text('ready'); "
                        "print('{\"result\":\"success\",\"private\":\"timeout-owned-bytes\"}',flush=True)\n"
                        f"deadline=time.monotonic()+{startup_timeout}\n"
                        f"while not Path({str(gate)!r}).exists():\n"
                        "    if time.monotonic() >= deadline: raise RuntimeError('inert owner gate expired')\n"
                        "    time.sleep(.01)\n"
                        + ("os._exit(0)\n" if exit_leader else "time.sleep(120)\n"))
                handles = {}
                try:
                    with ThreadPoolExecutor(max_workers=1) as worker:
                        future = worker.submit(audit.call, [sys.executable, "-c", body],
                                               self.environment(root), root, timeout=command_timeout,
                                               capture_files=True, capture_full=capture_full)
                        try:
                            deadline = time.monotonic() + startup_timeout
                            while not ready.exists():
                                self.assertLess(time.monotonic(), deadline, "owned fixture startup deadline")
                                self.assertFalse(future.done(), "owned fixture exited before its startup gate")
                                time.sleep(.01)
                            pids = json.loads((root / "owned-pids.json").read_text())
                            self.assertEqual(len(pids), 2)
                            for role, pid in zip(("launcher", "descendant"), pids):
                                handle = api.OpenProcess(0x00100000, False, pid)
                                self.assertTrue(handle, {"role": role, "winerror": C.get_last_error()})
                                handles[role] = handle
                                self.assertEqual(api.WaitForSingleObject(handle, 0), 258, {"role": role})
                            self.assertLess(time.monotonic(), deadline,
                                            "owned fixture readiness/handle capture deadline")
                        finally:
                            gate.write_text("release")
                        result = future.result(timeout=command_timeout + 10)
                    waits = {role: int(api.WaitForSingleObject(handle, 0))
                             for role, handle in handles.items()}
                    refusal = result.get("stderr_tail") == "owned Windows command descendants remained after launcher exit"
                    error = result.get("stderr_tail", "")
                    token = error[10:].partition("]")[0] if error.startswith("[WinError ") else ""
                    winerror = int(token) if token.isascii() and token.isdigit() and len(token) <= 10 else None
                    winerror = winerror if winerror is None or winerror <= 0xffffffff else None
                    facts = {"owned_waits": waits, "intended_refusal": refusal,
                             "timeout": result["timeout"], "exit_code": result["exit_code"],
                             "winerror": winerror}
                    self.assertIsNone(result["exit_code"], facts)
                    self.assertIsNone(result.get("_json"), facts)
                    self.assertEqual(result["timeout"], not exit_leader, facts)
                    if exit_leader:
                        self.assertTrue(refusal, facts)
                    elif not capture_full:
                        self.assertIn("timeout-owned-bytes", result["stdout_tail"])
                        diagnostic = result["owned_timeout_diagnostic"]
                        self.assertEqual(diagnostic["status"], "observed-unqualified")
                        self.assertIs(diagnostic["qualified"], False)
                        self.assertEqual(diagnostic["stage"], "timeout-before-owned-termination")
                        self.assertEqual(diagnostic["bootstrap_state"], "running")
                        self.assertEqual(diagnostic["active"], 3)
                        self.assertEqual(len(diagnostic["members"]), 3)
                        self.assertTrue(all(member["state"] == "running" for member in diagnostic["members"]))
                        self.assertNotIn(str(root), json.dumps(diagnostic))
                    self.assertEqual(waits, {"launcher": 0, "descendant": 0}, facts)
                    self.assertIsNone(ambient.poll())
                finally:
                    try:
                        gate.write_text("release")
                    finally:
                        failures = []
                        for role, handle in handles.items():
                            if not api.CloseHandle(handle):
                                failures.append({"role": role, "winerror": C.get_last_error()})
                        try:
                            self.assertEqual(failures, [])
                        finally:
                            ambient.terminate()
                            ambient.wait(timeout=5)

    def test_assignment_refusal_does_not_release_command_gate(self):
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            audit = load_audit()
            attempted = []
            def refused_job(process):
                attempted.append(process)
                raise OSError("inert assignment refusal")
            marker = root / "must-not-start"
            command = [sys.executable, "-c",
                       f"from pathlib import Path; Path({str(marker)!r}).write_text('started')"]
            with patch.object(audit, "run_path", return_value={"WindowsJob": refused_job}):
                result = audit.call(command, self.environment(root), root, timeout=3, capture_files=True)
            self.assertEqual(len(attempted), 1)
            self.assertFalse(marker.exists())
            self.assertIsNotNone(attempted[0].poll())
            self.assertIsNone(result["exit_code"])
            self.assertFalse(result["timeout"])

    def test_owned_job_closer_refuses_unknown_members_generation_and_unsignaled_handles(self):
        import ctypes as C
        import time
        from types import SimpleNamespace

        class Accounting(C.Structure):
            _fields_ = [("times", C.c_int64 * 4), ("faults", C.c_uint32),
                        ("total", C.c_uint32), ("active", C.c_uint32), ("terminated", C.c_uint32)]
        for mutation in ("clean", "capture-generation", "termination-generation", "after-wait-generation",
                         "wait", "foreign", "open", "partial-open", "short-list", "oversized-list",
                         "deadline", "terminate"):
            with self.subTest(mutation=mutation):
                audit = load_audit()
                queries, terminated, closed, waited = [], [], [], []
                def query(_job, kind, output, _size, _result):
                    info = output._obj
                    if kind == 1:
                        queries.append(kind)
                        threshold = {"capture-generation": 2, "termination-generation": 3,
                                     "after-wait-generation": 4}.get(mutation, 100)
                        info.total, info.active = (3 if len(queries) >= threshold else 2), 0
                    else:
                        self.assertEqual(kind, 3)
                        info.assigned = 65 if mutation == "oversized-list" else 2 if mutation in (
                            "short-list", "partial-open") else 1
                        info.listed = 65 if mutation == "oversized-list" else 2 if mutation == "partial-open" else 1
                        info.pids[0], info.pids[1] = 101, 102
                    return 1
                def opened(_rights, inherit, pid):
                    self.assertEqual(_rights, 0x00101000)
                    self.assertFalse(inherit)
                    return 0 if mutation == "open" or mutation == "partial-open" and pid == 102 else pid + 100
                def membership(handle, job, result):
                    self.assertEqual((handle, job), (201, 100))
                    result._obj.value = mutation != "foreign"
                    return 1
                def wait(handle, milliseconds):
                    waited.append((handle, milliseconds))
                    return 258 if mutation == "wait" else 0
                def close(handle):
                    closed.append(handle)
                    return 1
                def terminate(handle, code):
                    terminated.append((handle, code))
                    return 0 if mutation == "terminate" else 1
                def check(value):
                    if not value:
                        raise OSError("inert API refusal")
                api = SimpleNamespace(QueryInformationJobObject=query, OpenProcess=opened,
                                      IsProcessInJob=membership, WaitForSingleObject=wait,
                                      TerminateJobObject=terminate, CloseHandle=close)
                job = SimpleNamespace(C=C, api=api, Accounting=Accounting, handle=100, check=check)
                if mutation == "clean":
                    self.assertTrue(audit._windows_file_close(job, time.monotonic() + 5))
                else:
                    expected_error = ("membership changed during capture" if mutation == "capture-generation"
                                      else "membership changed during termination" if mutation in (
                                          "termination-generation", "after-wait-generation")
                                      else "did not signal exit" if mutation == "wait"
                                      else "not in the owned Windows job" if mutation == "foreign"
                                      else "member list is incomplete" if mutation in ("short-list", "oversized-list")
                                      else "cleanup deadline" if mutation == "deadline"
                                      else "inert API refusal")
                    with self.assertRaisesRegex(OSError, expected_error):
                        audit._windows_file_close(job, time.monotonic() + (-1 if mutation == "deadline" else 5))
                self.assertEqual(terminated, [(100, 97)])
                self.assertEqual(closed[-1], 100)
                self.assertEqual(len(closed), len(set(closed)))
                expected = [100] if mutation in ("open", "short-list", "oversized-list", "deadline") else [201, 100]
                self.assertEqual(closed, expected)
                self.assertTrue(all(0 <= milliseconds <= 5000 for _, milliseconds in waited))

    def test_closed_success_keeps_exact_json_in_both_owned_capture_modes(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            command = [sys.executable, "-c", "print('{\"result\":\"success\"}')"]
            for capture_full in (False, True):
                with self.subTest(capture_full=capture_full):
                    result = audit.call(command, self.environment(root), root, timeout=5,
                                        capture_files=True, capture_full=capture_full)
                    self.assertEqual(result["_json"], {"result": "success"})
                    self.assertEqual(result["exit_code"], 0)
                    self.assertFalse(result["timeout"])
                    if capture_full:
                        self.assertEqual(result["stdout_full"], '{"result":"success"}' + os.linesep)
