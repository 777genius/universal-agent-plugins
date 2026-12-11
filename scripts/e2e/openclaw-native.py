#!/usr/bin/env python3
"""Opt-in native OpenClaw lifecycle proof for a source-built agentplugins.

The real OpenClaw CLI observes what agentplugins wrote to ~/.openclaw:
`openclaw config validate` accepts the file against OpenClaw's strict schema,
`openclaw mcp list --json` shows the servers it read (with ${NAME} already
expanded), `openclaw mcp probe` starts the stdio server and lists its tools,
and `openclaw skills list --json` lists the managed Skill. No login, Gateway,
channel or model turn is used, and update checks, telemetry and helper
downloads are off.

The stdio fixture starts through sh, which records the working directory and
its first argument before it execs the native probe, so the run shows that
OpenClaw honours the written cwd and expands ${NAME} in an argument.

    UAP_OPENCLAW_NATIVE_E2E=1 \\
    AGENTPLUGINS_INSTALLER_BIN=/abs/agentplugins \\
    AGENTPLUGINS_OPENCLAW_BIN=/abs/node_modules/.bin/openclaw \\
    AGENTPLUGINS_NATIVE_PROBE_BIN=/abs/native-probe \\
    python3 scripts/e2e/openclaw-native.py [evidence-dir]

Build the probe with `go build -o <path> ./repotests/testdata/agentplugins_native_probe`.
OpenClaw needs Node.js on PATH; AGENTPLUGINS_NODE_BIN may name it explicitly.
"""
import hashlib
import json
import os
import secrets
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

PACKAGE = "native-proof"
SERVERS = ("default", "remote", "events")
CLOSED_URL = "http://127.0.0.1:9"
# Foreign settings agentplugins must keep byte-for-byte: a comment, a trailing
# comma, a foreign server and settings that keep the run offline. OpenClaw
# reads this file as JSON5 and validates it against its strict schema.
FOREIGN_CONFIG = """{
  // foreign comment kept by agentplugins
  "update": {"checkOnStart": false},
  "mcp": {
    "servers": {
      "foreign": {"command": "keep-foreign", "args": ["&&", "<x>",],}
    }
  },
}
"""
STARTUP = 'pwd > "$UAP_TEST_ROOT/cwd-$UAP_TEST_REVISION.txt"; printf %s "$1" > "$UAP_TEST_ROOT/arg-$UAP_TEST_REVISION.txt"; exec native-probe'


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def binary(key, fallback=""):
    path = Path(os.environ.get(key) or fallback)
    require(path.is_absolute() and path.is_file() and os.access(path, os.X_OK),
            f"{key} must name an absolute executable")
    return path


class Run:
    def __init__(self, root, installer, openclaw, node, probe):
        self.root, self.installer, self.openclaw = root, installer, openclaw
        self.home, self.work = root / "home", root / "work"
        self.package, self.logs = root / "package", root / "evidence"
        self.state = self.home / ".openclaw"
        self.config = self.state / "openclaw.json"
        self.nonce, self.step = secrets.token_hex(16), 0
        for path in (self.home, self.work, self.logs, root / "bin", root / "tmp"):
            path.mkdir(parents=True, exist_ok=True)
        # The probe is a bare command on PATH, like node or uvx: the installer's
        # content guard refuses compiled binaries inside a package.
        shutil.copy2(probe, root / "bin" / "native-probe")
        # The vendor shebang asks for node, even when the override is node22.
        node_alias = root / "bin" / "node"
        if node_alias.resolve() != node.resolve():
            node_alias.symlink_to(node)
        # Assembled explicitly: no inherited credentials, proxies, profile or PATH.
        self.env = {
            "HOME": str(self.home), "TMPDIR": str(root / "tmp"), "LANG": "en_US.UTF-8", "TERM": "dumb", "NO_COLOR": "1",
            "AGENTPLUGINS_HOME": str(root / "installer-state"),
            "OPENCLAW_NO_AUTO_UPDATE": "1", "OPENCLAW_OFFLINE": "1", "DO_NOT_TRACK": "1", "OPENCLAW_HIDE_BANNER": "1",
            "UAP_E2E_TOKEN": "token-" + self.nonce,
            "PATH": os.pathsep.join([str(root / "bin"), str(openclaw.parent), str(node.parent), "/usr/bin", "/bin"]),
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

    def exec(self, label, argv, succeed=True):
        self.step += 1
        result = subprocess.run(argv, cwd=self.work, env=self.env, capture_output=True, timeout=300, stdin=subprocess.DEVNULL)
        name = f"{self.step:02d}-{label}"
        (self.logs / f"{name}.stdout").write_bytes(result.stdout)
        (self.logs / f"{name}.stderr").write_bytes(result.stderr)
        self.last_stderr = result.stderr.decode()
        require((result.returncode == 0) == succeed, f"{label} exited {result.returncode}; see {name}.stderr in the evidence")
        return result.stdout.decode()

    def openclaw_json(self, label, *args):
        return json.loads(self.exec(label, [str(self.openclaw), *args, "--json"]))

    def agentplugins(self, label, *args):
        envelope = json.loads(self.exec(label, [str(self.installer), *args, "--format", "json"]))
        require(envelope.get("result") == "success", f"{label} did not succeed: {envelope}")
        return envelope

    def write_package(self, revision, version):
        if self.package.exists():
            shutil.rmtree(self.package)
        skill = self.package / "skills" / PACKAGE / "SKILL.md"
        skill.parent.mkdir(parents=True)
        skill.write_text(f"---\nname: {PACKAGE}\ndescription: Disposable OpenClaw lifecycle fixture\n---\n\nUAP_SKILL_{revision}_{self.nonce}\n")
        (self.package / "plugin.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
            "name": PACKAGE, "version": version, "description": "Disposable OpenClaw lifecycle fixture"}))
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

    def observe(self, label, probe):
        """What the real OpenClaw CLI reads from the disposable home."""
        validation = self.openclaw_json(label + "-config-validate", "config", "validate")
        configured = self.openclaw_json(label + "-mcp-list", "mcp", "list")
        # Startup records must come from this observation's server start.
        for record in (*self.root.glob("cwd-*.txt"), *self.root.glob("arg-*.txt")):
            record.unlink()
        probed = self.openclaw_json(label + "-mcp-probe", "mcp", "probe", "default") if probe else None
        skills = self.openclaw_json(label + "-skills-list", "skills", "list")
        observed = {"validation": validation, "configured": configured, "probe": probed,
                    "skills": {skill["name"]: skill.get("source") for skill in skills.get("skills", [])}}
        (self.logs / f"{self.step:02d}-{label}-observed.json").write_text(json.dumps(observed, indent=2) + "\n")
        require(validation.get("valid") is True, f"OpenClaw rejected the config: {validation}")
        return observed

    def probe_methods(self):
        path = self.root / "events.jsonl"
        lines = path.read_text().splitlines() if path.exists() else []
        return [json.loads(line)["method"] for line in lines if json.loads(line).get("nonce") == self.nonce]

    def assert_installed(self, observed, revision):
        configured = observed["configured"]
        require(set(SERVERS) <= set(configured), f"OpenClaw did not read every server: {sorted(configured)}")
        default = configured["default"]
        require(default.get("command") == "sh" and Path(default.get("cwd", "")).is_dir(), f"stdio entry: {default}")
        require(configured["remote"].get("transport") == "streamable-http" and configured["events"].get("transport") == "sse",
                f"remote transports: {configured['remote']} {configured['events']}")
        body = (self.state / "skills" / PACKAGE / "SKILL.md").read_text()
        require(observed["skills"].get(PACKAGE) == "openclaw-managed", f"OpenClaw did not list the managed Skill: {observed['skills']}")
        require(f"UAP_SKILL_{revision}_{self.nonce}" in body, f"installed Skill is not revision {revision}")
        require(json.dumps(observed["probe"]).count("inspect_runtime") >= 1, f"probe did not list the fixture tool: {observed['probe']}")
        return self.assert_started(default, revision)

    def assert_started(self, entry, revision):
        """OpenClaw started the server in the written cwd and expanded ${NAME}."""
        cwd, arg = self.root / f"cwd-{revision}.txt", self.root / f"arg-{revision}.txt"
        require(cwd.exists() and arg.exists(), f"the stdio server of revision {revision} never started")
        require(Path(cwd.read_text().strip()).resolve() == Path(entry["cwd"]).resolve(),
                f"the stdio server did not start in {entry['cwd']}: {cwd.read_text()}")
        require(arg.read_text() == self.env["UAP_E2E_TOKEN"], f"OpenClaw did not expand ${{UAP_E2E_TOKEN}}: {arg.read_text()!r}")
        return {"cwd": entry["cwd"], "token_expanded": True}

    def assert_absent(self, observed):
        require(not set(SERVERS) & set(observed["configured"]), f"removed MCP servers are still configured: {observed['configured']}")
        require(PACKAGE not in observed["skills"], "removed Skill is still listed")


def lifecycle(run):
    proof = {"openclaw_version": run.exec("openclaw-version", [str(run.openclaw), "--version"]).strip(),
             "installer_version": run.exec("installer-version", [str(run.installer), "version"]).strip()}
    for key, path in (("installer_sha256", run.installer), ("openclaw_entry_sha256", run.openclaw.resolve())):
        proof[key] = hashlib.sha256(path.read_bytes()).hexdigest()
    run.state.mkdir(parents=True)
    run.config.write_text(FOREIGN_CONFIG)
    baseline = run.observe("baseline", False)
    require("foreign" in baseline["configured"], "OpenClaw did not read the foreign config")
    run.assert_absent(baseline)
    before = run.config.read_bytes()

    starts = {}
    revision = run.write_package("A", "1.0.0")
    run.agentplugins("user-add", "add", str(run.package), "--target", "openclaw", "--yes")
    require("foreign comment kept" in run.config.read_text(), "the config lost a foreign comment")
    starts["add"] = run.assert_installed(run.observe("user-add", True), revision)

    revision = run.write_package("B", "1.1.0")
    run.agentplugins("user-update", "update", PACKAGE, "--yes")
    starts["update"] = run.assert_installed(run.observe("user-update", True), revision)

    shutil.rmtree(run.state / "skills" / PACKAGE)
    run.agentplugins("user-repair", "repair", PACKAGE, "--target", "openclaw", "--yes")
    starts["repair"] = run.assert_installed(run.observe("user-repair", True), revision)

    run.agentplugins("user-remove", "remove", PACKAGE, "--target", "openclaw", "--yes")
    run.assert_absent(run.observe("user-remove", False))
    require(run.config.read_bytes() == before, "removal did not restore the foreign config byte-for-byte")
    methods = run.probe_methods()
    require(methods.count("initialize") >= 3 and methods.count("tools/list") >= 3 and "tools/call" not in methods,
            f"OpenClaw did not start the managed server at every stage: {methods}")
    rewritten_by_openclaw(run)
    json5_refused(run)
    rejected_entries(run)
    proof.update(stages=["add", "update", "repair", "remove", "remove after an OpenClaw rewrite", "JSON5 refusal",
                         "entries OpenClaw rejects"],
                 starts=starts, probe_methods=methods, config_restored_byte_for_byte=True,
                 model_turn=False, login=False, gateway=False, tools_call=False,
                 network_controls="closed loopback MCP URLs; OPENCLAW_NO_AUTO_UPDATE, OPENCLAW_OFFLINE, DO_NOT_TRACK")
    (run.logs / "summary.json").write_text(json.dumps(proof, indent=2) + "\n")
    return proof


def rewritten_by_openclaw(run):
    """Ownership covers entry values, so it survives OpenClaw re-serializing
    the whole file (which drops comments) on its own config write. The add
    reuses revision B: the installation record keeps its package bytes."""
    run.agentplugins("rewrite-add", "add", str(run.package), "--target", "openclaw", "--yes")
    run.exec("rewrite-openclaw-write", [str(run.openclaw), "mcp", "set", "other", '{"command":"keep-other"}'])
    require("foreign comment kept" not in run.config.read_text(), "OpenClaw did not rewrite the config")
    run.agentplugins("rewrite-remove", "remove", PACKAGE, "--target", "openclaw", "--yes")
    observed = run.observe("rewrite-remove", False)
    run.assert_absent(observed)
    require({"foreign", "other"} <= set(observed["configured"]), f"foreign servers were lost: {observed['configured']}")


def json5_refused(run):
    """OpenClaw accepts unquoted JSON5 keys; agentplugins refuses to edit them
    and leaves the file and the Skills folder untouched."""
    run.config.write_text('{\n  // hand-written JSON5\n  update: { checkOnStart: false },\n}\n')
    before = run.config.read_bytes()
    run.observe("json5-baseline", False)
    run.exec("json5-add", [str(run.installer), "add", str(run.package), "--target", "openclaw", "--yes", "--format", "json"], succeed=False)
    require("double quotes" in run.last_stderr, f"the refusal does not explain the JSON5 limit: {run.last_stderr[:2000]}")
    require(run.config.read_bytes() == before and not (run.state / "skills" / PACKAGE).exists(),
            "a refused JSON5 install changed the config or wrote the Skill")


def rejected_entries(run):
    """Entries that make OpenClaw reject the whole openclaw.json. For each,
    the real CLI first rejects the entry shape; then agentplugins either
    refuses the package before any change (a port above 65535, the server
    name __proto__) or, for a port that is an unset ${NAME} reference, the
    package standard already skips the server and the config stays as it was."""
    remote = {"type": "streamable-http"}
    cases = (
        ("port-range", {"remote": {**remote, "url": "http://127.0.0.1:65536/mcp"}}, "http or https URL"),
        ("reserved-name", {"__proto__": {"type": "stdio", "command": "sh"}}, "reserved by OpenClaw"),
        ("unset-port", {"remote": {**remote, "url": "http://127.0.0.1:${UAP_E2E_UNSET_PORT}/mcp"}}, None),
    )
    require("UAP_E2E_UNSET_PORT" not in run.env, "the url reference must stay unset")
    for label, servers, refusal in cases:
        shape = {name: {key: value for key, value in entry.items() if key != "type"} for name, entry in servers.items()}
        for entry in shape.values():
            if "url" in entry:
                entry["transport"] = "streamable-http"
        run.config.write_text(json.dumps({"mcp": {"servers": shape}}, indent=2) + "\n")
        verdict = json.loads(run.exec(label + "-shape-validate", [str(run.openclaw), "config", "validate", "--json"], succeed=False))
        require(verdict.get("valid") is False, f"OpenClaw accepted the {label} entry: {verdict}")
        run.config.write_text(FOREIGN_CONFIG)
        before = run.config.read_bytes()
        package, name = write_fixture(run, label, servers)
        add = [str(run.installer), "add", str(package), "--target", "openclaw", "--yes", "--format", "json"]
        output = run.exec(label + "-add", add, succeed=refusal is None)
        if refusal:
            require(refusal in run.last_stderr, f"the {label} refusal is unclear: {run.last_stderr[:2000]}")
            require(run.config.read_bytes() == before and not (run.state / "skills" / name).exists(),
                    f"the refused {label} package changed the config or wrote the Skill")
            continue
        require("mcp_server_invalid" in output, f"the {label} server was not reported as skipped")
        require(run.config.read_bytes() == before, f"the skipped {label} server changed the config")
        run.observe(label + "-installed", False)
        run.agentplugins(label + "-remove", "remove", name, "--target", "openclaw", "--yes")


def write_fixture(run, label, servers):
    name = label + "-proof"
    package = run.root / (label + "-package")
    skill = package / "skills" / name / "SKILL.md"
    skill.parent.mkdir(parents=True)
    skill.write_text(f"---\nname: {name}\ndescription: OpenClaw rejection fixture\n---\n\n{label}\n")
    (package / "plugin.json").write_text(json.dumps({
        "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
        "name": name, "version": "1.0.0", "description": "OpenClaw rejection fixture"}))
    (package / "mcp.json").write_text(json.dumps({
        "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json", "mcpServers": servers}))
    return package, name


def main():
    if os.environ.get("UAP_OPENCLAW_NATIVE_E2E") != "1":
        raise SystemExit("opt-in native OpenClaw execution: set UAP_OPENCLAW_NATIVE_E2E=1")
    installer, openclaw = binary("AGENTPLUGINS_INSTALLER_BIN"), binary("AGENTPLUGINS_OPENCLAW_BIN")
    node, probe = binary("AGENTPLUGINS_NODE_BIN", shutil.which("node") or ""), binary("AGENTPLUGINS_NATIVE_PROBE_BIN")
    root = Path(tempfile.mkdtemp(prefix="uap-openclaw-native-")).resolve()
    try:
        run = Run(root, installer, openclaw, node, probe)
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
