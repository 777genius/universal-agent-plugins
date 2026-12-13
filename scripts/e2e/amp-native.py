#!/usr/bin/env python3
"""Opt-in native Amp CLI lifecycle proof for a source-built agentplugins.

The real Amp CLI observes what agentplugins wrote: `amp mcp doctor` starts the
configured servers and reports their status, `amp mcp list --json` shows the
entries Amp read, and `amp skill list --json` lists the discovered Skills. No
login, thread or model turn is used: amp.url is a closed loopback port, the API
key is a placeholder and update checks are off.

The stdio fixture starts through sh, which records the working directory
and its first argument before it execs the native probe. Amp ignores a stdio
cwd, so the recorded directory proves the managed launcher entered the
package, and the argument proves Amp still expanded ${NAME} in it.

    UAP_AMP_NATIVE_E2E=1 \\
    AGENTPLUGINS_INSTALLER_BIN=/abs/agentplugins \\
    AGENTPLUGINS_AMP_BIN=/abs/amp \\
    AGENTPLUGINS_NATIVE_PROBE_BIN=/abs/native-probe \\
    python3 scripts/e2e/amp-native.py [evidence-dir]

Build the probe with `go build -o <path> ./repotests/testdata/agentplugins_native_probe`.
"""
import hashlib
import json
import os
import re
import secrets
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

PACKAGE = "native-proof"
SERVERS = ("default", "remote", "events")
CLOSED_URL = "http://127.0.0.1:9"
# Foreign settings agentplugins must keep byte-for-byte. They also point Amp
# at a closed loopback server and switch off update checks, so the run stays
# offline. Amp reads this file with comments and trailing commas.
FOREIGN_SETTINGS = """{
  // foreign comment kept by agentplugins
  "amp.url": "http://127.0.0.1:9",
  "amp.updates.mode": "disabled",
  "amp.mcpServers": {
    "foreign": {"command": "keep-foreign", "args": ["&&", "<x>"]}
  },
}
"""
# One status line per server and attempt; the last line per server wins.
DOCTOR_LINE = re.compile(r"^(\S+) \(([^)]*)\): (.+)$")
STARTUP = 'pwd > "$UAP_TEST_ROOT/cwd-$UAP_TEST_REVISION.txt"; printf %s "$1" > "$UAP_TEST_ROOT/arg-$UAP_TEST_REVISION.txt"; exec native-probe'


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def binary(key):
    path = Path(os.environ.get(key, ""))
    require(path.is_absolute() and path.is_file() and os.access(path, os.X_OK),
            f"{key} must name an absolute executable")
    return path


class Run:
    def __init__(self, root, installer, amp, probe):
        self.root, self.installer, self.amp = root, installer, amp
        self.home, self.project = root / "home", root / "project"
        self.package, self.logs = root / "package", root / "evidence"
        self.settings = self.home / ".config" / "amp" / "settings.json"
        self.nonce, self.step = secrets.token_hex(16), 0
        for path in (self.home, self.project, self.logs, root / "bin", root / "tmp", *(root / f"xdg-{n}" for n in ("data", "cache", "state"))):
            path.mkdir(parents=True, exist_ok=True)
        # The probe is a bare command on PATH, like node or uvx: the installer's
        # content guard refuses compiled binaries inside a package.
        shutil.copy2(probe, root / "bin" / "native-probe")
        # Assembled explicitly: no inherited credentials, proxies, profile or PATH.
        # XDG_CONFIG_HOME is the default ~/.config: Amp would read settings
        # from another one while keeping its Skills here, which UAP refuses.
        self.env = {
            "HOME": str(self.home), "TMPDIR": str(root / "tmp"), "LANG": "en_US.UTF-8", "TERM": "dumb", "NO_COLOR": "1",
            "XDG_CONFIG_HOME": str(self.home / ".config"), "XDG_DATA_HOME": str(root / "xdg-data"),
            "XDG_CACHE_HOME": str(root / "xdg-cache"), "XDG_STATE_HOME": str(root / "xdg-state"),
            "AGENTPLUGINS_HOME": str(root / "installer-state"),
            "AMP_API_KEY": "offline-fixture", "AMP_SKIP_UPDATE_CHECK": "1", "UAP_E2E_TOKEN": "token-" + self.nonce,
            "PATH": os.pathsep.join([str(root / "bin"), str(amp.parent), "/usr/bin", "/bin"]),
        }
        if sys.platform == "darwin":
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
        result = subprocess.run(argv, cwd=self.project, env=self.env, capture_output=True, timeout=180, stdin=subprocess.DEVNULL)
        name = f"{self.step:02d}-{label}"
        (self.logs / f"{name}.stdout").write_bytes(result.stdout)
        (self.logs / f"{name}.stderr").write_bytes(result.stderr)
        require(result.returncode == 0, f"{label} exited {result.returncode}; see {name}.stderr in the evidence")
        return result.stdout.decode()

    def agentplugins(self, label, *args):
        envelope = json.loads(self.exec(label, [str(self.installer), *args, "--format", "json"]))
        require(envelope.get("result") == "success", f"{label} did not succeed: {envelope}")
        return envelope

    def write_package(self, revision, version):
        if self.package.exists():
            shutil.rmtree(self.package)
        skill = self.package / "skills" / PACKAGE / "SKILL.md"
        skill.parent.mkdir(parents=True)
        skill.write_text(f"---\nname: {PACKAGE}\ndescription: Disposable Amp lifecycle fixture\n---\n\nUAP_SKILL_{revision}_{self.nonce}\n")
        (self.package / "plugin.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
            "name": PACKAGE, "version": version, "description": "Disposable Amp lifecycle fixture"}))
        probe_env = {"UAP_TEST_ROOT": str(self.root), "UAP_TEST_EVENTS": str(self.root / "events.jsonl"),
                     "UAP_TEST_NONCE": self.nonce, "UAP_TEST_REVISION": revision}
        (self.package / "mcp.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
            "mcpServers": {
                "default": {"type": "stdio", "command": "sh", "args": ["-c", STARTUP, "probe", "${UAP_E2E_TOKEN}"], "env": probe_env},
                "remote": {"type": "streamable-http", "url": CLOSED_URL + "/mcp"},
                "events": {"type": "sse", "url": CLOSED_URL + "/sse"},
            }}))
        return revision

    def observe(self, label):
        """What the real Amp CLI sees from the project directory."""
        configured = {entry["name"]: entry for entry in json.loads(self.exec(label + "-mcp-list", [str(self.amp), "mcp", "list", "--json"]))}
        # Startup records must come from this observation's server start.
        for record in (*self.root.glob("cwd-*.txt"), *self.root.glob("arg-*.txt")):
            record.unlink()
        status = {}
        for line in self.exec(label + "-mcp-doctor", [str(self.amp), "mcp", "doctor"]).splitlines():
            match = DOCTOR_LINE.match(line.strip())
            if match:
                status[match[1]] = {"source": match[2], "status": match[3]}
        skills = json.loads(self.exec(label + "-skill-list", [str(self.amp), "skill", "list", "--json"]))
        observed = {"configured": configured, "doctor": status,
                    "skills": {skill["name"]: skill["source"] for skill in skills.get("skills", [])}}
        (self.logs / f"{self.step:02d}-{label}-observed.json").write_text(json.dumps(observed, indent=2) + "\n")
        return observed

    def probe_methods(self):
        path = self.root / "events.jsonl"
        lines = path.read_text().splitlines() if path.exists() else []
        return [json.loads(line)["method"] for line in lines if json.loads(line).get("nonce") == self.nonce]

    def assert_installed(self, observed, revision, project):
        configured, doctor = observed["configured"], observed["doctor"]
        require(set(SERVERS) <= set(configured), f"Amp did not read every server: {sorted(configured)}")
        spec = configured["default"]["spec"]
        require(spec.get("command", "").endswith("/agentplugins") and "cwd" not in spec,
                f"the stdio entry does not start through the managed launcher: {spec}")
        for name, path in (("remote", "/mcp"), ("events", "/sse")):
            require(configured[name]["spec"] == {"url": CLOSED_URL + path}, f"{name} is not a bare url entry: {configured[name]}")
        want = "awaiting approval" if project else "connected"
        require(doctor.get("default", {}).get("status", "").startswith(want), f"Amp does not report the stdio server as {want}: {doctor}")
        if not project:
            require(observed["skills"].get(PACKAGE) == "user-amp", f"Amp did not discover the managed Skill: {observed['skills']}")
            body = (self.home / ".config" / "amp" / "skills" / PACKAGE / "SKILL.md").read_text()
            require(f"UAP_SKILL_{revision}_{self.nonce}" in body, f"installed Skill is not revision {revision}")
            self.assert_started(spec, revision)

    def assert_started(self, spec, revision):
        """The launcher entered the package it lives in, and Amp expanded ${NAME}."""
        cwd, arg = self.root / f"cwd-{revision}.txt", self.root / f"arg-{revision}.txt"
        require(cwd.exists() and arg.exists(), f"the stdio server of revision {revision} never started")
        package = Path(spec["command"]).parents[2].resolve()
        require(Path(cwd.read_text().strip()).resolve() == package and Path(spec["command"]).is_file(),
                f"the stdio server did not start in its package {package}: {cwd.read_text()}")
        require(arg.read_text() == self.env["UAP_E2E_TOKEN"], f"Amp did not expand ${{UAP_E2E_TOKEN}}: {arg.read_text()!r}")
        return {"cwd": str(package), "token_expanded": True}

    def assert_absent(self, observed):
        require(not set(SERVERS) & set(observed["configured"]) and not set(SERVERS) & set(observed["doctor"]),
                f"removed MCP servers are still configured: {observed}")
        require(PACKAGE not in observed["skills"], "removed Skill is still discoverable")


def user_lifecycle(run, proof):
    run.settings.parent.mkdir(parents=True)
    run.settings.write_text(FOREIGN_SETTINGS)
    baseline = run.observe("baseline")
    require("foreign" in baseline["configured"], "Amp did not read the foreign settings")
    run.assert_absent(baseline)
    before = run.settings.read_bytes()
    user_skills = run.home / ".config" / "amp" / "skills"

    revision = run.write_package("A", "1.0.0")
    run.agentplugins("user-add", "add", str(run.package), "--target", "amp", "--yes")
    require("foreign comment kept" in run.settings.read_text(), "user settings lost a foreign comment")
    run.assert_installed(run.observe("user-add"), revision, False)

    revision = run.write_package("B", "1.1.0")
    run.agentplugins("user-update", "update", PACKAGE, "--yes")
    run.assert_installed(run.observe("user-update"), revision, False)

    shutil.rmtree(user_skills / PACKAGE)
    run.agentplugins("user-repair", "repair", PACKAGE, "--target", "amp", "--yes")
    run.assert_installed(run.observe("user-repair"), revision, False)

    run.agentplugins("user-remove", "remove", PACKAGE, "--target", "amp", "--yes")
    run.assert_absent(run.observe("user-remove"))
    require(run.settings.read_bytes() == before, "user removal did not restore the foreign settings byte-for-byte")
    methods = run.probe_methods()
    require(methods.count("initialize") >= 3 and methods.count("tools/list") >= 3 and "tools/call" not in methods,
            f"Amp did not start the managed server at every user stage: {methods}")
    proof["user"] = {"stages": ["add", "update", "repair", "remove"], "probe_methods": methods}


def project_lifecycle(run, proof):
    project_root = ["--scope", "project", "--project-root", str(run.project)]
    before = run.settings.read_bytes()
    revision = run.write_package("C", "1.2.0")
    run.agentplugins("project-add", "add", str(run.package), "--target", "amp", "--yes", *project_root)
    require(not (run.project / ".agents").exists() and not (run.project / ".amp" / "skills").exists(),
            "a project Skill was written although Amp project Skills are not delivered")
    run.assert_installed(run.observe("project-add"), revision, True)
    require(run.settings.read_bytes() == before, "project add changed the user settings")
    # Approval stays with the user; Amp records it in the user settings.
    run.exec("project-approve", [str(run.amp), "mcp", "approve", "default"])
    approved = run.observe("project-approved")
    require(approved["doctor"]["default"]["status"].startswith("connected"), f"approved project server: {approved['doctor']}")
    started = run.assert_started(approved["configured"]["default"]["spec"], revision)
    require(Path(started["cwd"]).is_relative_to(run.project.resolve()), f"project package outside the project: {started}")
    after_approval = run.settings.read_bytes()
    run.agentplugins("project-remove", "remove", PACKAGE, "--target", "amp", "--yes", *project_root)
    run.assert_absent(run.observe("project-remove"))
    require(run.settings.read_bytes() == after_approval, "project removal changed the user settings")
    proof["project"] = {"stages": ["add", "approve", "remove"], "approval": "user via amp mcp approve",
                        "startup": started, "user_settings_rewritten_by_amp_on_approve": after_approval != before}


def lifecycle(run):
    proof = {"amp_version": run.exec("amp-version", [str(run.amp), "--version"]).strip(),
             "installer_version": run.exec("installer-version", [str(run.installer), "version"]).strip()}
    for key, path in (("installer_sha256", run.installer), ("amp_sha256", run.amp.resolve())):
        proof[key] = hashlib.sha256(path.read_bytes()).hexdigest()
    user_lifecycle(run, proof)
    project_lifecycle(run, proof)
    # Network is controlled, not monitored: closed loopback amp.url, placeholder
    # API key, update checks off.
    proof.update(model_turn=False, login=False, tools_call=False,
                 network_controls="closed loopback amp.url; placeholder AMP_API_KEY; update checks off")
    (run.logs / "summary.json").write_text(json.dumps(proof, indent=2) + "\n")
    return proof


def main():
    if os.environ.get("UAP_AMP_NATIVE_E2E") != "1":
        raise SystemExit("opt-in native Amp execution: set UAP_AMP_NATIVE_E2E=1")
    installer, amp = binary("AGENTPLUGINS_INSTALLER_BIN"), binary("AGENTPLUGINS_AMP_BIN")
    probe = binary("AGENTPLUGINS_NATIVE_PROBE_BIN")
    root = Path(tempfile.mkdtemp(prefix="uap-amp-native-")).resolve()
    try:
        run = Run(root, installer, amp, probe)
        try:
            proof = lifecycle(run)
        finally:
            if len(sys.argv) > 1:
                shutil.copytree(run.logs, Path(sys.argv[1]).resolve(), dirs_exist_ok=True)
        print(json.dumps(proof, indent=2))
    finally:
        shutil.rmtree(root, ignore_errors=True)


if __name__ == "__main__":
    main()
