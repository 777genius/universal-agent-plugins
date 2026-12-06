#!/usr/bin/env python3
"""Opt-in native Zed lifecycle proof for a source-built agentplugins (macOS).

The real Zed editor observes what agentplugins wrote. Zed runs on a disposable
project with a disposable HOME, reads the owned context_servers entries from
its User settings.json and starts the managed stdio server through the
managed launcher and the user's shell; the native probe records each MCP
initialize it receives with its exact authored argument array; ps is supplementary.
The installer state sits in the macOS default ~/Library/Application
Support/agentplugins and the project path has a space too, so the launcher
path and its package, data and cwd arguments pass the shell with spaces; lsof
shows the server runs in the package directory under that state.
Zed's own log shows it tried the Streamable HTTP server and accepted every
settings.json agentplugins wrote. Zed reloads settings.json while it runs, so
the update and the removal are observed in the same Zed process: the update
restarts the server with the new revision, the removal stops it. A second add
and removal start from Zed's own initial settings.json, which has no
context_servers: the install creates it and the removal takes it out again,
so the file returns to its bytes. No login, model turn or Zed account is used,
and the remote server points at a closed loopback port.

    UAP_ZED_NATIVE_E2E=1 \\
    AGENTPLUGINS_INSTALLER_BIN=/abs/agentplugins \\
    AGENTPLUGINS_ZED_BIN=/Applications/Zed.app/Contents/MacOS/zed \\
    AGENTPLUGINS_NATIVE_PROBE_BIN=/abs/native-probe \\
    python3 scripts/e2e/zed-native.py [evidence-dir]

Build the probe with `go build -o <path> ./repotests/testdata/agentplugins_native_probe`.
Zed opens a window on the current desktop for the length of the run.
"""
import hashlib
import json
import os
import secrets
import shutil
import signal
import subprocess
import sys
import tempfile
import time
from pathlib import Path

PACKAGE = "native-proof"
CLOSED_URL = "http://127.0.0.1:9"
# Zed's own initial file shape: comments and trailing commas. agentplugins must
# keep it byte-for-byte. The settings also keep the run offline and quiet: no
# update check, telemetry or extension auto-install. The foreign server is off,
# so Zed never tries to start it.
FOREIGN_SETTINGS = """// Zed settings
//
// For information on how to configure Zed, see the Zed
// documentation: https://zed.dev/docs/configuring-zed
{
  // foreign comment kept by agentplugins
  "auto_update": false,
  "telemetry": {"diagnostics": false, "metrics": false},
  "auto_install_extensions": {"html": false},
  "context_servers": {
    "foreign": {"enabled": false, "command": "keep-foreign", "args": ["&&", "<x>"]},
  },
  "theme": {
    "mode": "system",
    "light": "One Light",
    "dark": "One Dark",
  },
}
"""
# Zed 1.31.0's assets/settings/initial_user_settings.json with the same three
# offline settings put first: no context_servers, trailing commas in place.
INITIAL_SETTINGS = """// Zed settings
//
// For information on how to configure Zed, see the Zed
// documentation: https://zed.dev/docs/configuring-zed
//
// To see all of Zed's default settings without changing your
// custom settings, run `zed: open default settings` from the
// command palette (cmd-shift-p / ctrl-shift-p)
{
  "auto_update": false,
  "telemetry": {"diagnostics": false, "metrics": false},
  "auto_install_extensions": {"html": false},
  "ui_font_size": 16,
  "buffer_font_size": 15,
  "theme": {
    "mode": "system",
    "light": "One Light",
    "dark": "One Dark",
  },
}
"""
OBSERVE_SECONDS = 120
# The first add downloads and runs the pinned lintai scanner.
COMMAND_SECONDS = 300


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def binary(key):
    path = Path(os.environ.get(key, ""))
    require(path.is_absolute() and path.is_file() and os.access(path, os.X_OK),
            f"{key} must name an absolute executable")
    return path


class Run:
    def __init__(self, root, installer, zed, probe):
        self.root, self.installer, self.zed = root, installer, zed
        self.home, self.project = root / "home", root / "my project"
        self.package, self.logs = root / "package", root / "evidence"
        self.settings = self.home / ".config" / "zed" / "settings.json"
        # The macOS default state directory, named explicitly: its space reaches
        # the launcher path and every plain launcher argument.
        self.state = self.home / "Library" / "Application Support" / "agentplugins"
        self.events = root / "events.jsonl"
        self.nonce, self.step, self.process = secrets.token_hex(16), 0, None
        for path in (self.home, self.project, self.logs, root / "bin", root / "tmp"):
            path.mkdir(parents=True, exist_ok=True)
        (self.project / "README.md").write_text("Disposable Zed lifecycle project\n")
        # The probe is a bare command on PATH: the installer's content guard
        # refuses compiled binaries inside a package.
        shutil.copy2(probe, root / "bin" / "native-probe")
        # Assembled explicitly: no inherited credentials, proxies, profile or
        # PATH. Zed starts stdio servers through $SHELL, here plain /bin/sh.
        # ZED_STATELESS keeps Zed's databases in memory and skips its
        # single-instance check, so the owner's running Zed is neither reached
        # nor able to swallow this launch with "zed is already running".
        self.env = {
            "HOME": str(self.home), "TMPDIR": str(root / "tmp"), "LANG": "en_US.UTF-8", "SHELL": "/bin/sh",
            "ZED_STATELESS": "1", "AGENTPLUGINS_HOME": str(self.state), "UAP_TEST_REPORT_ARGV": "1",
            "PATH": os.pathsep.join([str(root / "bin"), "/usr/bin", "/bin"]),
        }
        self.throwaway_keychain()

    def throwaway_keychain(self):
        # A fake HOME without a keychain makes macOS prompt the owner. Every
        # call names the disposable HOME, so the real keychain is never touched.
        keychain = self.home / "Library" / "Keychains" / "login.keychain-db"
        keychain.parent.mkdir(parents=True)
        env = {"HOME": str(self.home), "PATH": "/usr/bin:/bin"}
        for args in (["create-keychain", "-p", ""], ["default-keychain", "-d", "user", "-s"],
                     ["list-keychains", "-d", "user", "-s"], ["set-keychain-settings"], ["unlock-keychain", "-p", ""]):
            subprocess.run(["security", *args, str(keychain)], env=env, check=True, timeout=30, capture_output=True)

    def exec(self, label, argv):
        self.step += 1
        name = f"{self.step:02d}-{label}"
        try:
            result = subprocess.run(argv, cwd=self.project, env=self.env, capture_output=True, timeout=COMMAND_SECONDS,
                                    stdin=subprocess.DEVNULL)
        except subprocess.TimeoutExpired as timeout:
            (self.logs / f"{name}.stdout").write_bytes(timeout.stdout or b"")
            (self.logs / f"{name}.stderr").write_bytes(timeout.stderr or b"")
            raise RuntimeError(f"{label} ran past {COMMAND_SECONDS}s; see {name}.stderr in the evidence") from None
        (self.logs / f"{name}.stdout").write_bytes(result.stdout)
        (self.logs / f"{name}.stderr").write_bytes(result.stderr)
        require(result.returncode == 0, f"{label} exited {result.returncode}; see {name}.stderr in the evidence")
        return result.stdout.decode()

    def agentplugins(self, label, *args):
        envelope = json.loads(self.exec(label, [str(self.installer), *args, "--format", "json"]))
        require(envelope.get("result") == "success", f"{label} did not succeed: {envelope}")
        (self.logs / f"{self.step:02d}-{label}-settings.json").write_bytes(self.settings.read_bytes())
        return envelope

    def write_package(self, revision, version):
        if self.package.exists():
            shutil.rmtree(self.package)
        # A Skill Zed must not receive: Zed reads Skills only from the shared
        # ~/.agents/skills, which this adapter does not own.
        skill = self.package / "skills" / PACKAGE / "SKILL.md"
        skill.parent.mkdir(parents=True)
        skill.write_text(f"---\nname: {PACKAGE}\ndescription: Disposable Zed lifecycle fixture\n---\n\nUAP_SKILL_{revision}\n")
        (self.package / "plugin.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
            "name": PACKAGE, "version": version, "description": "Disposable Zed lifecycle fixture"}))
        # The revision rides in the nonce the probe reports on initialize, so
        # each restart shows which settings Zed started it from.
        probe_env = {"UAP_TEST_ROOT": str(self.root), "UAP_TEST_EVENTS": str(self.events),
                     "UAP_TEST_NONCE": f"{self.nonce}-{revision}", "UAP_TEST_REVISION": revision}
        (self.package / "mcp.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
            "mcpServers": {
                "default": {"type": "stdio", "command": "native-probe", "args": ["&&", "$HOME", "<x>"], "env": probe_env},
                "remote": {"type": "streamable-http", "url": CLOSED_URL + "/mcp"},
                "events": {"type": "sse", "url": CLOSED_URL + "/sse"},
            }}))
        return revision

    def probe_events(self, revision):
        lines = self.events.read_text().splitlines() if self.events.exists() else []
        events = [json.loads(line) for line in lines]
        return [event for event in events if event.get("nonce") == f"{self.nonce}-{revision}"]

    def wait_initialize(self, revision, seen=()):
        deadline = time.monotonic() + OBSERVE_SECONDS
        while time.monotonic() < deadline:
            require(self.process.poll() is None, f"Zed exited {self.process.returncode}")
            started = [event for event in self.probe_events(revision)
                       if event["method"] == "initialize" and event["pid"] not in seen]
            if started:
                return started[-1]["pid"]
            time.sleep(1)
        raise RuntimeError(f"Zed did not start the managed server of revision {revision}")

    def literal_argv(self, pid, revision):
        # Zed starts the server through $SHELL. The launcher carries the
        # authored argv base64-encoded, so the running probe must see "&&",
        # "$HOME" and "<x>" unexpanded.
        initialized = [event for event in self.probe_events(revision)
                       if event["method"] == "initialize" and event["pid"] == pid]
        expected = ["&&", "$HOME", "<x>"]
        require(initialized and all(event.get("argv") == expected for event in initialized),
                f"the managed probe reported another argument array: {initialized}")
        command = subprocess.run(["ps", "-o", "command=", "-p", str(pid)], env=self.env, capture_output=True,
                                 text=True, timeout=30).stdout.strip()
        # ps flattens argument separators, so it is supplementary evidence only.
        return command

    def server_cwd(self, pid):
        # The launcher enters the package directory under the state directory,
        # a path with a space it got as a plain argument through the shell.
        fields = subprocess.run(["/usr/sbin/lsof", "-a", "-p", str(pid), "-d", "cwd", "-Fn"], env=self.env,
                                capture_output=True, text=True, timeout=30).stdout.splitlines()
        cwd = next((field[1:] for field in fields if field.startswith("n")), "")
        require(cwd.startswith(str(self.state.resolve()) + os.sep), f"the managed server runs outside the state: {cwd!r}")
        return cwd

    def wait_stopped(self, pid):
        deadline = time.monotonic() + OBSERVE_SECONDS
        while time.monotonic() < deadline:
            try:
                os.kill(pid, 0)
            except ProcessLookupError:
                return
            time.sleep(1)
        raise RuntimeError(f"Zed did not stop the removed managed server (pid {pid})")

    def zed_log(self):
        log = self.home / "Library" / "Logs" / "Zed" / "Zed.log"
        return log.read_text(errors="replace") if log.exists() else ""

    def start_zed(self):
        self.step += 1
        name = f"{self.step:02d}-zed"
        self.zed_out = open(self.logs / f"{name}.stdout", "wb")
        self.zed_err = open(self.logs / f"{name}.stderr", "wb")
        self.process = subprocess.Popen([str(self.zed), str(self.project)], cwd=self.project, env=self.env,
                                        stdin=subprocess.DEVNULL, stdout=self.zed_out, stderr=self.zed_err,
                                        start_new_session=True)

    def stop_zed(self):
        if self.process is None:
            return
        if self.process.poll() is None:
            os.killpg(self.process.pid, signal.SIGTERM)
            try:
                self.process.wait(timeout=15)
            except subprocess.TimeoutExpired:
                os.killpg(self.process.pid, signal.SIGKILL)
                self.process.wait(timeout=15)
        self.zed_out.close()
        self.zed_err.close()
        (self.logs / "Zed.log").write_text(self.zed_log())


def lifecycle(run):
    proof = {"installer_version": run.exec("installer-version", [str(run.installer), "version"]).strip(),
             "zed_version": run.exec("zed-version", [str(run.zed.parent / "cli"), "--version"]).strip()}
    for key, path in (("installer_sha256", run.installer), ("zed_sha256", run.zed)):
        proof[key] = hashlib.sha256(path.read_bytes()).hexdigest()
    run.settings.parent.mkdir(parents=True)
    run.settings.write_text(FOREIGN_SETTINGS)
    before = run.settings.read_bytes()
    shared_skills = run.home / ".agents" / "skills"
    run.start_zed()

    revision = run.write_package("A", "1.0.0")
    added = run.agentplugins("user-add", "add", str(run.package), "--target", "zed", "--yes")
    body = run.settings.read_text()
    require("foreign comment kept" in body and '"dark": "One Dark",' in body, "user settings lost foreign content")
    require('"remote":{"url":"' + CLOSED_URL + '/mcp"}' in body, "the Streamable HTTP server is not in context_servers")
    require('"events"' not in body and '"cwd"' not in body, "an SSE server or a cwd field reached Zed settings")
    require(not shared_skills.exists(), "a Skill was written although Zed takes none")
    require('"command":"' + str(run.state) + "/" in body, "the launcher is not under the state directory with a space")
    first = run.wait_initialize(revision)
    argv = run.literal_argv(first, revision)
    cwd = run.server_cwd(first)

    revision = run.write_package("B", "1.1.0")
    run.agentplugins("user-update", "update", PACKAGE, "--yes")
    second = run.wait_initialize(revision)
    require(second != first, "the update did not restart the managed server")
    run.wait_stopped(first)

    run.agentplugins("user-remove", "remove", PACKAGE, "--target", "zed", "--yes")
    run.wait_stopped(second)
    require(run.settings.read_bytes() == before, "removal did not restore the foreign settings byte-for-byte")
    fresh = fresh_settings_lifecycle(run, revision)
    require(run.process.poll() is None, "Zed exited during the run")
    # Zed names the server in its log when it tries the closed remote URL, so
    # the log shows it read the url entry as a Streamable HTTP server, and it
    # reports any settings.json it could not load.
    log = run.zed_log()
    require(f"remote context server failed to start: error sending request for url ({CLOSED_URL}/mcp)" in log,
            "Zed did not try the Streamable HTTP server")
    require("Failed to load user settings" not in log, "Zed could not load the settings agentplugins wrote")
    proof["user"] = {"stages": ["add", "update", "remove"], "initialize_pids": {"A": first, "B": second}, "argv": argv,
                     "server_cwd": cwd, "state_directory": str(run.state),
                     "add_plan": added.get("data", {}).get("plan", added.get("data")),
                     "probe_events": len(run.probe_events("A")) + len(run.probe_events("B"))}
    proof["fresh_settings"] = fresh
    proof.update(model_turn=False, login=False,
                 network_controls="closed loopback remote server; auto-update, telemetry and extension auto-install off")
    (run.logs / "summary.json").write_text(json.dumps(proof, indent=2, default=str) + "\n")
    return proof


def fresh_settings_lifecycle(run, revision):
    # Zed's initial settings.json has no context_servers. The install creates
    # it inside the trailing comma layout, and the removal takes it out again.
    # The user record keeps the removed package's bytes, and add accepts only
    # those, so the same revision comes back and a new server pid proves the
    # restart.
    run.settings.write_text(INITIAL_SETTINGS)
    before = run.settings.read_bytes()
    seen = {event["pid"] for event in run.probe_events(revision)}
    run.agentplugins("fresh-add", "add", str(run.package), "--target", "zed", "--yes")
    body = run.settings.read_text()
    require('"context_servers":{' in body and '"dark": "One Dark",' in body,
            "the install did not add context_servers or lost Zed's trailing comma")
    pid = run.wait_initialize(revision, seen)
    argv = run.literal_argv(pid, revision)
    run.agentplugins("fresh-remove", "remove", PACKAGE, "--target", "zed", "--yes")
    run.wait_stopped(pid)
    require(run.settings.read_bytes() == before, "removal did not restore Zed's initial settings byte-for-byte")
    return {"stages": ["add", "remove"], "initialize_pid": pid, "argv": argv, "restored_bytes": len(before)}


def main():
    if os.environ.get("UAP_ZED_NATIVE_E2E") != "1":
        raise SystemExit("opt-in native Zed execution: set UAP_ZED_NATIVE_E2E=1")
    if sys.platform != "darwin":
        raise SystemExit("this proof drives the macOS Zed app")
    installer, zed = binary("AGENTPLUGINS_INSTALLER_BIN"), binary("AGENTPLUGINS_ZED_BIN")
    probe = binary("AGENTPLUGINS_NATIVE_PROBE_BIN")
    root = Path(tempfile.mkdtemp(prefix="uap-zed-native-")).resolve()
    try:
        run = Run(root, installer, zed, probe)
        try:
            proof = lifecycle(run)
        finally:
            run.stop_zed()
            if len(sys.argv) > 1:
                shutil.copytree(run.logs, Path(sys.argv[1]).resolve(), dirs_exist_ok=True)
        print(json.dumps(proof, indent=2, default=str))
    finally:
        # Installed package trees are read-only.
        subprocess.run(["chmod", "-R", "u+rwX", str(root)], capture_output=True, timeout=60)
        shutil.rmtree(root, ignore_errors=True)


if __name__ == "__main__":
    main()
