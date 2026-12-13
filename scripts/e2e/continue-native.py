#!/usr/bin/env python3
"""Opt-in native Continue lifecycle proof for a source-built agentplugins.

The real Continue CLI (`cn -p`) observes what agentplugins wrote to
~/.continue: it connects every server in config.yaml at startup, offers their
tools and the Skills tool to the model, and runs the calls the model makes.
The model is a scripted OpenAI-compatible endpoint on loopback that calls the
packaged stdio, streamable HTTP and SSE tools and reads the packaged Skill, so
no login, account or real model is involved. The remote MCP servers are
loopback fixtures that record the header agentplugins configured.

    UAP_CONTINUE_NATIVE_E2E=1 \\
    AGENTPLUGINS_INSTALLER_BIN=/abs/agentplugins \\
    AGENTPLUGINS_CN_BIN=/abs/node_modules/@continuedev/cli/dist/cn.js \\
    AGENTPLUGINS_NATIVE_PROBE_BIN=/abs/native-probe \\
    python3 scripts/e2e/continue-native.py [evidence-dir]

Build the probe with `go build -o <path> ./repotests/testdata/agentplugins_native_probe`.
Where GitHub downloads are slow, AGENTPLUGINS_LINTAI_BIN may name the scanner
extracted from the pinned lintai release; it is copied into the disposable
installer cache, and summary.json records its SHA-256.
"""
import hashlib
import http.server
import json
import os
import platform
import queue
import secrets
import shutil
import subprocess
import sys
import tempfile
import threading
import urllib.parse
from pathlib import Path

PACKAGE = "native-proof"
# domain.SecurityScannerVersion; the installer caches the scanner per version.
LINTAI_VERSION = "0.1.3"
PROBE_TOOL = "inspect_runtime"
REMOTE_TOOLS = {"remote": "remote_ping", "events": "events_ping", "foreign": "foreign_ping"}
NONCE_HEADER = "X-UAP-Nonce"


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def binary(key):
    path = Path(os.environ.get(key, ""))
    require(path.is_absolute() and path.is_file() and os.access(path, os.R_OK),
            f"{key} must name an absolute file")
    return path


def seed_lintai(state):
    """Copies AGENTPLUGINS_LINTAI_BIN to where the installer caches its scanner."""
    if not os.environ.get("AGENTPLUGINS_LINTAI_BIN"):
        return None
    source = binary("AGENTPLUGINS_LINTAI_BIN")
    system = {"darwin": "darwin", "linux": "linux", "win32": "windows"}[sys.platform]
    arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[platform.machine().lower()]
    target = state / "security" / "lintai" / LINTAI_VERSION / f"{system}-{arch}" / ("lintai.exe" if system == "windows" else "lintai")
    target.parent.mkdir(parents=True)
    shutil.copy2(source, target)
    target.chmod(0o700)
    return hashlib.sha256(target.read_bytes()).hexdigest()


class Loopback(http.server.ThreadingHTTPServer):
    """Scripted chat model plus streamable HTTP and SSE MCP fixtures."""
    daemon_threads = True

    def __init__(self, nonce):
        super().__init__(("127.0.0.1", 0), Handler)
        self.nonce, self.lock = nonce, threading.Lock()
        self.chats, self.mcp, self.sessions = [], [], {}

    def handle_error(self, request, client_address):
        # cn closes keep-alive and SSE connections when it exits.
        if not isinstance(sys.exc_info()[1], ConnectionError):
            super().handle_error(request, client_address)

    def record(self, kind, entry):
        with self.lock:
            getattr(self, kind).append(entry)

    def take(self):
        with self.lock:
            chats, mcp = self.chats, self.mcp
            self.chats, self.mcp = [], []
        return chats, mcp


def tool_texts(result):
    """cn sends an MCP result as its JSON content list and a built-in as text."""
    try:
        items = json.loads(result)
    except (TypeError, ValueError):
        return [str(result)]
    if isinstance(items, list):
        return [item.get("text", "") for item in items if isinstance(item, dict)]
    return [str(result)]


def mcp_result(label, message):
    method = message.get("method")
    if method == "initialize":
        return {"protocolVersion": message["params"].get("protocolVersion", "2025-06-18"),
                "capabilities": {"tools": {}}, "serverInfo": {"name": f"uap-{label}", "version": "1.0.0"}}
    if method == "tools/list":
        return {"tools": [{"name": REMOTE_TOOLS[label], "description": f"Disposable {label} fixture.",
                           "inputSchema": {"type": "object", "properties": {"nonce": {"type": "string"}},
                                           "required": ["nonce"]}}]}
    if method == "tools/call":
        return {"content": [{"type": "text", "text": f"{label} answered"}], "isError": False}
    return {}


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *_):
        pass

    def reply(self, status, body=b"", content_type="application/json"):
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def read_json(self):
        return json.loads(self.rfile.read(int(self.headers.get("Content-Length", "0"))) or b"{}")

    def note(self, label, message):
        self.server.record("mcp", {"server": label, "method": message.get("method"),
                                   "header": self.headers.get(NONCE_HEADER), "arguments": message.get("params", {}).get("arguments")})

    def do_GET(self):
        path = urllib.parse.urlparse(self.path)
        if not path.path.startswith("/sse/"):
            return self.reply(405)
        label, session = path.path.split("/")[2], secrets.token_hex(8)
        events = self.server.sessions.setdefault(session, queue.Queue())
        self.server.record("mcp", {"server": label, "method": "sse/connect", "header": self.headers.get(NONCE_HEADER)})
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.end_headers()
        self.wfile.write(f"event: endpoint\ndata: /messages/{label}?session={session}\n\n".encode())
        self.wfile.flush()
        while True:
            try:
                frame = f"event: message\ndata: {json.dumps(events.get(timeout=1))}\n\n"
            except queue.Empty:
                frame = ": keepalive\n\n"  # notices a client that went away
            try:
                self.wfile.write(frame.encode())
                self.wfile.flush()
            except OSError:
                self.server.sessions.pop(session, None)
                return

    def do_DELETE(self):
        self.reply(405)

    def do_POST(self):
        path = urllib.parse.urlparse(self.path)
        if path.path == "/v1/chat/completions":
            return self.chat(self.read_json())
        message = self.read_json()
        parts = path.path.split("/")
        if parts[1] == "mcp":
            self.note(parts[2], message)
            if "id" not in message:
                return self.reply(202)
            body = {"jsonrpc": "2.0", "id": message["id"], "result": mcp_result(parts[2], message)}
            return self.reply(200, json.dumps(body).encode())
        if parts[1] == "messages":
            self.note(parts[2], message)
            session = urllib.parse.parse_qs(path.query).get("session", [""])[0]
            if "id" in message and session in self.server.sessions:
                self.server.sessions[session].put({"jsonrpc": "2.0", "id": message["id"], "result": mcp_result(parts[2], message)})
            return self.reply(202)
        return self.reply(404)

    def chat(self, body):
        tools = {tool["function"]["name"]: tool["function"] for tool in body.get("tools", [])}
        self.server.record("chats", {"tools": sorted(tools), "skills": tools.get("Skills", {}).get("description", ""),
                                     "results": [m.get("content") for m in body.get("messages", []) if m.get("role") == "tool"]})
        calls = []
        if not any(m.get("role") == "tool" for m in body.get("messages", [])):
            if PACKAGE in tools.get("Skills", {}).get("description", ""):
                calls.append(("Skills", {"skill_name": PACKAGE}))
            calls += [(name, {"nonce": self.server.nonce}) for name in (PROBE_TOOL, *REMOTE_TOOLS.values()) if name in tools]
        deltas = [{"role": "assistant", "content": "done"}] if not calls else [{"role": "assistant", "tool_calls": [
            {"index": i, "id": f"call_{i}", "type": "function", "function": {"name": name, "arguments": json.dumps(args)}}
            for i, (name, args) in enumerate(calls)]}]
        finish = "tool_calls" if calls else "stop"
        chunks = [{"id": "fixture", "object": "chat.completion.chunk", "created": 0, "model": body.get("model"),
                   "choices": [{"index": 0, "delta": delta, "finish_reason": None}]} for delta in deltas]
        chunks.append({"id": "fixture", "object": "chat.completion.chunk", "created": 0, "model": body.get("model"),
                       "choices": [{"index": 0, "delta": {}, "finish_reason": finish}]})
        stream = "".join(f"data: {json.dumps(chunk)}\n\n" for chunk in chunks) + "data: [DONE]\n\n"
        self.reply(200, stream.encode(), "text/event-stream")


class Run:
    def __init__(self, root, installer, cn, probe):
        self.root, self.installer, self.cn = root, installer, cn
        self.home, self.project = root / "home", root / "project"
        self.package, self.logs = root / "package", root / "evidence"
        self.continue_home = self.home / ".continue"
        self.config = self.continue_home / "config.yaml"
        self.nonce, self.step, self.stderr = secrets.token_hex(16), 0, ""
        for path in (self.home, self.project, self.logs, root / "bin", root / "tmp", self.continue_home):
            path.mkdir(parents=True, exist_ok=True)
        self.lintai_sha256 = seed_lintai(root / "installer-state")
        # The probe is a bare command on PATH, like node or uvx: the installer's
        # content guard refuses compiled binaries inside a package.
        shutil.copy2(probe, root / "bin" / "native-probe")
        node = shutil.which("node")
        require(node is not None, "node is required by the Continue CLI")
        self.node = node
        self.loopback = Loopback(self.nonce)
        threading.Thread(target=self.loopback.serve_forever, daemon=True).start()
        self.base = f"http://127.0.0.1:{self.loopback.server_address[1]}"
        # Assembled explicitly: no inherited credentials, proxies, profile or PATH.
        self.env = {
            "HOME": str(self.home), "TMPDIR": str(root / "tmp"), "LANG": "en_US.UTF-8", "TERM": "dumb", "NO_COLOR": "1",
            "AGENTPLUGINS_HOME": str(root / "installer-state"), "CONTINUE_CLI_ENABLE_TELEMETRY": "0",
            "CONTINUE_METRICS_ENABLED": "0", "NO_PROXY": "127.0.0.1",
            "PATH": os.pathsep.join([str(root / "bin"), str(Path(node).parent), "/usr/bin", "/bin", "/usr/sbin"]),
        }
        if sys.platform == "darwin":
            self.throwaway_keychain()
        # A config as Continue leaves it, plus a model that is the loopback
        # script and a foreign remote server agentplugins must keep.
        self.original = (
            "# foreign comment kept by agentplugins\nname: Local Config\nversion: 1.0.0\nschema: v1\n"
            f"models:\n  - name: Fixture\n    provider: openai\n    model: uap-fixture\n    apiBase: {self.base}/v1\n"
            "    apiKey: offline-fixture\n    roles:\n      - chat\n"
            f"mcpServers:\n  - name: foreign # keep\n    type: streamable-http\n    url: {self.base}/mcp/foreign\n"
        )

    def throwaway_keychain(self):
        # A fake HOME without a keychain makes macOS prompt the owner. Every
        # call names the disposable HOME, so the real keychain is never touched.
        keychain = self.home / "Library" / "Keychains" / "login.keychain-db"
        keychain.parent.mkdir(parents=True)
        env = {"HOME": str(self.home), "PATH": "/usr/bin:/bin"}
        for args in (["create-keychain", "-p", ""], ["default-keychain", "-d", "user", "-s"],
                     ["list-keychains", "-d", "user", "-s"], ["set-keychain-settings"], ["unlock-keychain", "-p", ""]):
            subprocess.run(["security", *args, str(keychain)], env=env, check=True, timeout=30, capture_output=True)

    def exec(self, label, argv, expect_success=True):
        self.step += 1
        result = subprocess.run(argv, cwd=self.project, env=self.env, capture_output=True, timeout=240, stdin=subprocess.DEVNULL)
        name = f"{self.step:02d}-{label}"
        (self.logs / f"{name}.stdout").write_bytes(result.stdout)
        (self.logs / f"{name}.stderr").write_bytes(result.stderr)
        self.stderr = result.stderr.decode()
        require((result.returncode == 0) == expect_success, f"{label} exited {result.returncode}; see {name}.stderr in the evidence")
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
        skill.write_text(f"---\nname: {PACKAGE}\ndescription: Disposable Continue lifecycle fixture\n---\n\nUAP_SKILL_{revision}_{self.nonce}\n")
        (self.package / "plugin.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
            "name": PACKAGE, "version": version, "description": "Disposable Continue lifecycle fixture"}))
        probe_env = {"UAP_TEST_ROOT": str(self.root), "UAP_TEST_EVENTS": str(self.root / "events.jsonl"),
                     "UAP_TEST_NONCE": self.nonce, "UAP_TEST_REVISION": revision}
        header = {NONCE_HEADER: self.nonce}
        (self.package / "mcp.json").write_text(json.dumps({
            "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
            "mcpServers": {
                "default": {"type": "stdio", "command": "native-probe", "env": probe_env},
                "remote": {"type": "streamable-http", "url": f"{self.base}/mcp/remote", "headers": header},
                "events": {"type": "sse", "url": f"{self.base}/sse/events", "headers": header},
            }}))
        return revision

    def observe(self, label):
        """What the real Continue CLI loads, offers and runs from ~/.continue."""
        self.loopback.take()
        output = self.exec(label + "-cn", [self.node, str(self.cn), "-p", "Run every fixture tool.", "--auto"])
        chats, mcp = self.loopback.take()
        require(chats and output.strip().endswith("done"), f"cn did not finish the scripted turn: {output!r}")
        observed = {
            "offered_tools": chats[0]["tools"],
            "skill_listed": PACKAGE in chats[0]["skills"],
            "tool_results": [text for chat in chats for result in chat["results"] for text in tool_texts(result)],
            "remote_calls": [(item["server"], item["method"], item["header"] == self.nonce) for item in mcp],
            "probe_methods": self.probe_methods(),
        }
        (self.logs / f"{self.step:02d}-{label}-observed.json").write_text(json.dumps(observed, indent=2) + "\n")
        return observed

    def probe_methods(self):
        path = self.root / "events.jsonl"
        if not path.exists():
            return []
        lines = [json.loads(line) for line in path.read_text().splitlines()]
        path.unlink()
        return [line["method"] for line in lines if line.get("nonce") == self.nonce]

    def assert_installed(self, observed, revision):
        tools = set(observed["offered_tools"])
        require({PROBE_TOOL, "remote_ping", "events_ping", "foreign_ping", "Skills"} <= tools,
                f"cn did not offer every configured MCP tool: {sorted(tools)}")
        require(observed["skill_listed"], "cn did not list the managed Skill")
        results = "\n".join(str(result) for result in observed["tool_results"])
        require(f"UAP_SKILL_{revision}_{self.nonce}" in results, f"cn did not read Skill revision {revision}: {results}")
        require(f'"revision":"{revision}"' in results, f"the stdio tool result is not revision {revision}: {results}")
        require(observed["probe_methods"][:2] == ["initialize", "tools/list"] and "tools/call" in observed["probe_methods"],
                f"cn did not start and call the managed stdio server: {observed['probe_methods']}")
        calls = observed["remote_calls"]
        for server in ("remote", "events"):
            require((server, "tools/call", True) in calls, f"cn did not call {server} with the configured header: {calls}")
        require(("foreign", "tools/call", False) in calls, f"the foreign server stopped working: {calls}")

    def assert_absent(self, observed):
        require(not {PROBE_TOOL, "remote_ping", "events_ping"} & set(observed["offered_tools"]),
                f"removed MCP servers are still offered: {observed['offered_tools']}")
        require("foreign_ping" in observed["offered_tools"], "the foreign server is no longer offered")
        require(not observed["skill_listed"] and not (self.continue_home / "skills" / PACKAGE).exists(),
                "removed Skill is still discoverable")
        require(not observed["probe_methods"], f"a removed stdio server was started: {observed['probe_methods']}")


def lifecycle(run):
    proof = {"cn_version": run.exec("cn-version", [run.node, str(run.cn), "--version"]).strip(),
             "installer_version": run.exec("installer-version", [str(run.installer), "version"]).strip()}
    for key, path in (("installer_sha256", run.installer), ("cn_entry_sha256", run.cn.resolve())):
        proof[key] = hashlib.sha256(path.read_bytes()).hexdigest()
    proof["seeded_lintai_sha256"] = run.lintai_sha256

    # Without the config.yaml Continue writes, MCP servers are refused and
    # nothing is created: cn would leave its default configuration for it.
    revision = run.write_package("A", "1.0.0")
    run.exec("add-before-config", [str(run.installer), "add", str(run.package), "--target", "continue", "--yes",
                                   "--format", "json"], expect_success=False)
    require("has not created" in run.stderr and "config.yaml" in run.stderr,
            f"the installation failed for another reason: {run.stderr}")
    require(not run.config.exists() and not (run.continue_home / "skills" / PACKAGE).exists(),
            "a refused installation changed the Continue home")

    run.config.write_text(run.original)
    baseline = run.observe("baseline")
    run.assert_absent(baseline)

    run.agentplugins("user-add", "add", str(run.package), "--target", "continue", "--yes")
    shutil.copy2(run.config, run.logs / "config-after-add.yaml")
    require(run.config.read_text().startswith(run.original), "config.yaml lost a foreign setting or comment")
    run.assert_installed(run.observe("user-add"), revision)

    revision = run.write_package("B", "1.1.0")
    run.agentplugins("user-update", "update", PACKAGE, "--yes")
    run.assert_installed(run.observe("user-update"), revision)

    shutil.rmtree(run.continue_home / "skills" / PACKAGE)
    run.agentplugins("user-repair", "repair", PACKAGE, "--target", "continue", "--yes")
    run.assert_installed(run.observe("user-repair"), revision)

    run.agentplugins("user-remove", "remove", PACKAGE, "--target", "continue", "--yes")
    run.assert_absent(run.observe("user-remove"))
    require(run.config.read_text() == run.original, "removal did not restore config.yaml byte-for-byte")
    proof["user"] = {"stages": ["refused-without-config", "add", "update", "repair", "remove"],
                     "transports": ["stdio", "streamable-http", "sse"], "skill_read_by": "cn Skills tool"}
    proof.update(model="scripted loopback OpenAI-compatible endpoint", login=False,
                 network_controls="loopback model and MCP fixtures; cn telemetry off")
    (run.logs / "summary.json").write_text(json.dumps(proof, indent=2) + "\n")
    return proof


def main():
    if os.environ.get("UAP_CONTINUE_NATIVE_E2E") != "1":
        raise SystemExit("opt-in native Continue execution: set UAP_CONTINUE_NATIVE_E2E=1")
    installer, cn = binary("AGENTPLUGINS_INSTALLER_BIN"), binary("AGENTPLUGINS_CN_BIN")
    probe = binary("AGENTPLUGINS_NATIVE_PROBE_BIN")
    root = Path(tempfile.mkdtemp(prefix="uap-continue-native-")).resolve()
    try:
        run = Run(root, installer, cn, probe)
        try:
            proof = lifecycle(run)
        finally:
            run.loopback.shutdown()
            if len(sys.argv) > 1:
                shutil.copytree(run.logs, Path(sys.argv[1]).resolve(), dirs_exist_ok=True)
        print(json.dumps(proof, indent=2))
    finally:
        shutil.rmtree(root, ignore_errors=True)


if __name__ == "__main__":
    main()
