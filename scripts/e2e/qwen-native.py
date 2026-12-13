#!/usr/bin/env python3
"""Opt-in native Qwen Code lifecycle proof for a source-built agentplugins.

The real Qwen Code CLI observes what agentplugins wrote: `qwen mcp list`
starts the configured servers, and the local `/context` command reports the
MCP status and the discovered Skills. No login or model turn is used: the
provider URL is a closed loopback port and /context never calls it.

    UAP_QWEN_NATIVE_E2E=1 \\
    AGENTPLUGINS_INSTALLER_BIN=/abs/agentplugins \\
    AGENTPLUGINS_QWEN_BIN=/abs/node_modules/.bin/qwen \\
    AGENTPLUGINS_NATIVE_PROBE_BIN=/abs/native-probe \\
    python3 scripts/e2e/qwen-native.py [evidence-dir]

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
# Foreign settings agentplugins must keep byte-for-byte. They also switch off
# Qwen Code usage statistics, update checks and model catalog refresh, so the
# run stays offline; $version stops Qwen Code from migrating the file.
FOREIGN_SETTINGS = """{
  // foreign comment kept by agentplugins
  "privacy": {"usageStatisticsEnabled": false},
  "general": {"enableAutoUpdate": false},
  "model": {"catalogRefresh": false},
  "mcpServers": {
    "foreign": {"command": "keep-foreign", "args": ["&&", "<x>"]}
  },
  "$version": 4
}
"""
MCP_LINE = re.compile(r"^\S+\s+([^:\s]+): (.*) \((stdio|http|sse)\) - (.+)$")


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def binary(key):
    path = Path(os.environ.get(key, ""))
    require(path.is_absolute() and path.is_file() and os.access(path, os.X_OK),
            f"{key} must name an absolute executable")
    return path


class Run:
    def __init__(self, root, installer, qwen, probe):
        self.root, self.installer, self.qwen = root, installer, qwen
        self.home, self.project = root / "home", root / "project"
        self.package, self.logs = root / "package", root / "evidence"
        self.settings = self.home / ".qwen" / "settings.json"
        self.nonce, self.step = secrets.token_hex(16), 0
        for path in (self.home, self.project, self.logs, root / "bin", root / "tmp", *(root / f"xdg-{n}" for n in ("config", "data", "cache", "state"))):
            path.mkdir(parents=True, exist_ok=True)
        # The probe is a bare command on PATH, like node or uvx: the installer's
        # content guard refuses compiled binaries inside a package.
        shutil.copy2(probe, root / "bin" / "native-probe")
        node = shutil.which("node")
        require(node is not None, "node is required by the Qwen Code launcher")
        # Assembled explicitly: no inherited credentials, proxies, profile or PATH.
        self.env = {
            "HOME": str(self.home), "TMPDIR": str(root / "tmp"), "LANG": "en_US.UTF-8", "TERM": "dumb", "NO_COLOR": "1",
            "XDG_CONFIG_HOME": str(root / "xdg-config"), "XDG_DATA_HOME": str(root / "xdg-data"),
            "XDG_CACHE_HOME": str(root / "xdg-cache"), "XDG_STATE_HOME": str(root / "xdg-state"),
            "AGENTPLUGINS_HOME": str(root / "installer-state"), "QWEN_CODE_FORCE_FILE_STORAGE": "true",
            "PATH": os.pathsep.join([str(root / "bin"), str(qwen.parent), str(Path(node).parent), "/usr/bin", "/bin"]),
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
        skill.write_text(f"---\nname: {PACKAGE}\ndescription: Disposable Qwen Code lifecycle fixture\n---\n\nUAP_SKILL_{revision}_{self.nonce}\n")
        (self.package / "plugin.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
            "name": PACKAGE, "version": version, "description": "Disposable Qwen Code lifecycle fixture"}))
        probe_env = {"UAP_TEST_ROOT": str(self.root), "UAP_TEST_EVENTS": str(self.root / "events.jsonl"),
                     "UAP_TEST_NONCE": self.nonce, "UAP_TEST_REVISION": revision}
        (self.package / "mcp.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
            "mcpServers": {
                "default": {"type": "stdio", "command": "native-probe", "env": probe_env},
                "remote": {"type": "streamable-http", "url": CLOSED_URL + "/mcp"},
                "events": {"type": "sse", "url": CLOSED_URL + "/sse"},
            }}))
        return revision

    def observe(self, label):
        """What the real Qwen Code sees from the project directory."""
        servers = {}
        for line in self.exec(label + "-mcp-list", [str(self.qwen), "mcp", "list"]).splitlines():
            match = MCP_LINE.match(line.strip())
            if match:
                servers[match[1]] = {"target": match[2], "transport": match[3], "status": match[4]}
        events = json.loads(self.exec(label + "-context", [
            str(self.qwen), "--auth-type", "openai", "--openai-api-key", "offline-fixture",
            "--openai-base-url", CLOSED_URL + "/v1", "-m", "offline-fixture", "-o", "json", "/context"]))
        init = next(event for event in events if event.get("subtype") == "init")
        require(not any(event.get("type") == "assistant" and event.get("message", {}).get("usage", {}).get("output_tokens")
                        for event in events), "/context unexpectedly produced a model turn")
        observed = {"mcp_list": servers, "context_mcp": {s["name"]: s["status"] for s in init["mcp_servers"]},
                    "skill_listed": PACKAGE in init["slash_commands"], "qwen_code_version": init.get("qwen_code_version")}
        (self.logs / f"{self.step:02d}-{label}-observed.json").write_text(json.dumps(observed, indent=2) + "\n")
        return observed

    def probe_methods(self):
        path = self.root / "events.jsonl"
        lines = path.read_text().splitlines() if path.exists() else []
        return [json.loads(line)["method"] for line in lines if json.loads(line).get("nonce") == self.nonce]

    def assert_installed(self, observed, skill_root, revision, project):
        servers = observed["mcp_list"]
        status = "Pending approval" if project else "Connected"
        require(servers.get("default", {}).get("status") == status and servers["default"]["transport"] == "stdio",
                f"Qwen Code does not report the managed stdio server as {status}: {servers}")
        require(servers.get("remote", {}).get("transport") == "http" and servers.get("events", {}).get("transport") == "sse",
                f"Qwen Code did not read the remote transports: {servers}")
        require(project or observed["context_mcp"].get("default") == "connected", f"/context MCP status: {observed['context_mcp']}")
        require(observed["skill_listed"], "Qwen Code did not discover the managed Skill")
        body = (skill_root / PACKAGE / "SKILL.md").read_text()
        require(f"UAP_SKILL_{revision}_{self.nonce}" in body, f"installed Skill is not revision {revision}")

    def assert_absent(self, observed, skill_root):
        require(not set(SERVERS) & set(observed["mcp_list"]) and not set(SERVERS) & set(observed["context_mcp"]),
                f"removed MCP servers are still configured: {observed}")
        require(not observed["skill_listed"] and not (skill_root / PACKAGE).exists(), "removed Skill is still discoverable")


def lifecycle(run):
    proof = {"qwen_version": run.exec("qwen-version", [str(run.qwen), "--version"]).strip(),
             "installer_version": run.exec("installer-version", [str(run.installer), "version"]).strip()}
    for key, path in (("installer_sha256", run.installer), ("qwen_entry_sha256", run.qwen.resolve())):
        proof[key] = hashlib.sha256(path.read_bytes()).hexdigest()
    run.settings.parent.mkdir(parents=True)
    run.settings.write_text(FOREIGN_SETTINGS)
    baseline = run.observe("baseline")
    require(baseline["mcp_list"].get("foreign", {}).get("transport") == "stdio", "Qwen Code did not read the foreign settings")
    run.assert_absent(baseline, run.home / ".qwen" / "skills")
    before = run.settings.read_bytes()
    user_skills = run.home / ".qwen" / "skills"

    revision = run.write_package("A", "1.0.0")
    run.agentplugins("user-add", "add", str(run.package), "--target", "qwen", "--yes")
    require("foreign comment kept" in run.settings.read_text(), "user settings lost a foreign comment")
    run.assert_installed(run.observe("user-add"), user_skills, revision, project=False)

    revision = run.write_package("B", "1.1.0")
    run.agentplugins("user-update", "update", PACKAGE, "--yes")
    run.assert_installed(run.observe("user-update"), user_skills, revision, project=False)

    shutil.rmtree(user_skills / PACKAGE)
    run.agentplugins("user-repair", "repair", PACKAGE, "--target", "qwen", "--yes")
    run.assert_installed(run.observe("user-repair"), user_skills, revision, project=False)

    run.agentplugins("user-remove", "remove", PACKAGE, "--target", "qwen", "--yes")
    run.assert_absent(run.observe("user-remove"), user_skills)
    require(run.settings.read_bytes() == before, "user removal did not restore the foreign settings byte-for-byte")
    methods = run.probe_methods()
    # Per installed stage, `mcp list` initializes the server and /context also lists its tools.
    require(methods.count("initialize") >= 6 and methods.count("tools/list") >= 3 and "tools/call" not in methods,
            f"Qwen Code did not start the managed server at every user stage: {methods}")
    proof["user"] = {"stages": ["add", "update", "repair", "remove"], "probe_methods": methods}

    project_root = ["--scope", "project", "--project-root", str(run.project)]
    project_skills = run.project / ".qwen" / "skills"
    revision = run.write_package("C", "1.2.0")
    run.agentplugins("project-add", "add", str(run.package), "--target", "qwen", "--yes", *project_root)
    run.assert_installed(run.observe("project-add"), project_skills, revision, project=True)
    # Approval stays with the user and lands in Qwen Code's own home.
    run.exec("project-approve", [str(run.qwen), "mcp", "approve", "default"])
    approved = run.observe("project-approved")
    require(approved["mcp_list"]["default"]["status"] == "Connected", f"approved project server: {approved['mcp_list']}")
    run.agentplugins("project-remove", "remove", PACKAGE, "--target", "qwen", "--yes", *project_root)
    run.assert_absent(run.observe("project-remove"), project_skills)
    require(run.settings.read_bytes() == before, "project lifecycle changed the user settings")
    proof["project"] = {"stages": ["add", "approve", "remove"], "approval": "user via qwen mcp approve"}
    # Network is controlled, not monitored: closed loopback provider, statistics,
    # update checks and catalog refresh switched off in the foreign settings.
    proof.update(model_turn=False, login=False,
                 network_controls="closed loopback provider; usage statistics, auto-update and catalog refresh off")
    (run.logs / "summary.json").write_text(json.dumps(proof, indent=2) + "\n")
    return proof


def main():
    if os.environ.get("UAP_QWEN_NATIVE_E2E") != "1":
        raise SystemExit("opt-in native Qwen Code execution: set UAP_QWEN_NATIVE_E2E=1")
    installer, qwen = binary("AGENTPLUGINS_INSTALLER_BIN"), binary("AGENTPLUGINS_QWEN_BIN")
    probe = binary("AGENTPLUGINS_NATIVE_PROBE_BIN")
    root = Path(tempfile.mkdtemp(prefix="uap-qwen-native-")).resolve()
    try:
        run = Run(root, installer, qwen, probe)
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
