"""Trusted one-shot POSIX command custody for the live audit."""
import os
import signal
import subprocess
import time
import tempfile
from contextlib import contextmanager

CLEANUP_SECONDS = 5


class AuditCustodyError(RuntimeError):
    """Stop the harness when native command custody cannot be closed."""


@contextmanager
def retained_directory(*, prefix, dir=None):
    """Keep only an unclosed audit's private files for its still-owned work."""
    owner = tempfile.TemporaryDirectory(prefix=prefix, dir=dir)
    # Python 3.10 lacks the public delete=False option. Retention therefore
    # requires its existing cleanup finalizer; ordinary cleanup stays stdlib's.
    detach = getattr(getattr(owner, "_finalizer", None), "detach", None)
    if not callable(detach):
        owner.cleanup()
        raise OSError("audit directory retention unavailable")
    state = {"path": owner.name, "retain": False}
    try:
        yield state
    except AuditCustodyError:
        state["retain"] = True
        raise
    finally:
        if state["retain"]:
            detach()
        else:
            owner.cleanup()


def _exited(child):
    try:
        status = os.waitid(os.P_PID, child.pid, os.WEXITED | os.WNOHANG | os.WNOWAIT)
    except ChildProcessError as error:
        raise AuditCustodyError("POSIX command lost unreaped leader authority") from error
    return status is not None and status.si_pid == child.pid


def _await_exit(child, deadline):
    while not _exited(child):
        if time.monotonic() >= deadline:
            return False
        time.sleep(0.01)
    return True


def _session_members(leader, *, deadline=None):
    while True:
        timeout = 2
        if deadline is not None:
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise AuditCustodyError("POSIX command session census deadline expired")
            timeout = min(timeout, remaining)
        found, dirty = [], False
        try:
            with tempfile.TemporaryFile(mode="w+b") as output, tempfile.TemporaryFile(mode="w+b") as errors:
                census = None
                try:
                    census = subprocess.Popen(["/bin/ps", "-axo", "uid=,pid=,stat="],
                                              stdout=output, stderr=errors, stdin=subprocess.DEVNULL)
                    census_deadline = time.monotonic() + 2
                    if deadline is not None:
                        census_deadline = min(census_deadline, deadline)
                    if not _await_exit(census, census_deadline):
                        raise subprocess.TimeoutExpired(["/bin/ps"], timeout)
                    output.seek(0)
                    body = output.read((1 << 20) + 1)
                    if len(body) > 1 << 20:
                        raise AuditCustodyError("POSIX command session census unavailable")
                    for line in body.decode("utf-8").splitlines():
                        uid, pid, state = line.split()
                        pid = int(pid)
                        # The census child stays unreaped through all identity
                        # queries; only this held PID is excluded without reuse.
                        if (int(uid) != os.getuid() or pid in (leader, census.pid)
                                or state.startswith("Z")):
                            continue
                        try:
                            if os.getsid(pid) == leader:
                                found.append((pid, os.getpgid(pid)))
                        except ProcessLookupError:
                            dirty = True
                            break
                finally:
                    if census is not None:
                        if not _exited(census):
                            _signal_owner(census, signal.SIGKILL)
                        cleanup = 2 if deadline is None else max(0, min(2, deadline - time.monotonic()))
                        code = census.wait(timeout=cleanup)
        except (OSError, subprocess.TimeoutExpired, ValueError) as error:
            raise AuditCustodyError("POSIX command session census unavailable") from error
        if code:
            raise AuditCustodyError("POSIX command session census unavailable")
        if not dirty:
            if deadline is not None and time.monotonic() >= deadline:
                raise AuditCustodyError("POSIX command session census deadline expired")
            return tuple(found)
        if deadline is None or time.monotonic() >= deadline:
            raise AuditCustodyError("POSIX command session census incomplete")
        time.sleep(0.01)


def _signal_owner(child, sig, *, group=False):
    # No poll()/wait() until cleanup: the unreaped leader pins its PGID.
    try:
        (os.killpg if group else os.kill)(child.pid, sig)
    except ProcessLookupError:
        if not _exited(child):
            raise AuditCustodyError("POSIX command owner disappeared before cleanup")
    except PermissionError as error:
        if not (group and _exited(child) and not _session_members(child.pid)):
            raise AuditCustodyError("POSIX command cancellation was refused") from error
    except OSError as error:
        raise AuditCustodyError("POSIX command cancellation was refused") from error


def _settle(child, *, cancel=False):
    if cancel and not _exited(child):
        _signal_owner(child, signal.SIGINT)
        if not _await_exit(child, time.monotonic() + CLEANUP_SECONDS):
            _signal_owner(child, signal.SIGKILL, group=True)
    if not _await_exit(child, time.monotonic() + CLEANUP_SECONDS):
        raise AuditCustodyError("POSIX command leader remained after cancellation")
    deadline = time.monotonic() + CLEANUP_SECONDS
    members = _session_members(child.pid, deadline=deadline)
    forced = bool(members)
    if any(group == child.pid for _, group in members):
        _signal_owner(child, signal.SIGKILL, group=True)
    while members:
        if time.monotonic() >= deadline:
            raise AuditCustodyError("POSIX command descendants remained outside closed custody")
        time.sleep(0.01)
        members = _session_members(child.pid, deadline=deadline)
    code = child.wait(timeout=0)
    if forced and not cancel:
        raise OSError("owned POSIX command descendants remained after launcher exit")
    return code


def run_file(argv, *, cwd, env, stdout, stderr, stdin, timeout, check=False):
    if os.name != "posix" or not all(hasattr(os, name) for name in ("waitid", "WNOWAIT", "getsid")):
        raise OSError("safe POSIX command observation unavailable")
    child = subprocess.Popen(argv, cwd=cwd, env=env, stdout=stdout, stderr=stderr,
                             stdin=stdin, start_new_session=True)
    try:
        timed_out = not _await_exit(child, time.monotonic() + timeout)
        code = _settle(child, cancel=timed_out)
        if timed_out:
            raise subprocess.TimeoutExpired(argv, timeout)
        result = subprocess.CompletedProcess(argv, code)
        if check:
            result.check_returncode()
        return result
    except BaseException as error:
        if child.returncode is None:
            if not isinstance(error, AuditCustodyError):
                _settle(child, cancel=True)
            elif _exited(child):
                child.wait(timeout=0)
        raise
