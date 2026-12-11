#!/usr/bin/env python3
"""Pinned real-client proof, exclusively on disposable GitHub-hosted machines.

Downloads do not run npm scripts. Runtime receives an explicit credential-free
allowlist and a new project/profile. No firewall isolation or real model/OAuth
proof is claimed. Native fixture evidence, not this wrapper, proves behavior.
"""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time
import urllib.request
import zipfile
import importlib.util

_DRAFT_SPEC = importlib.util.spec_from_file_location("native_client_draft", Path(__file__).with_name("native_client_draft.py"))
draft = importlib.util.module_from_spec(_DRAFT_SPEC)
_DRAFT_SPEC.loader.exec_module(draft)

PINS = {
    # Exact release archives downloaded and verified against upstream digests.
    "linux-amd64": {
        "rg": ("github", "BurntSushi/ripgrep", "15.2.0", "ripgrep-15.2.0-x86_64-unknown-linux-musl.tar.gz", "sha256:33e15bcf1624b25cdd2a55813a47a2f95dbe126268203e76aa6a585d1e7b149c", "rg"),
        "codex": ("github", "openai/codex", "rust-v0.153.4", "codex-x86_64-unknown-linux-musl.tar.gz", "sha256:f479424eca092484dc40d87ae28c44f4cc40234a60045d6131e493800d814a30", "codex-x86_64-unknown-linux-musl"),
        "claude": ("npm", "@anthropic-ai/claude-code-linux-x64", "2.1.263", "claude-code-linux-x64-2.1.263.tgz", "sha512-0IrvpLd/0FP0acQw59T4Cvx/r4nwAXKBrW0WyhIXymzYWurPCLztB+Icu9MkeewAUI+p3PTXsSfmilv/n6XlAQ==", "claude"),
        "opencode": ("npm", "opencode-linux-x64", "1.18.34", "opencode-linux-x64-1.18.34.tgz", "sha512-RTAMjCve4euxP2QKLuvRmdoW5J5DQK1DiZqt+7slfixyjAEi79QC2Df2oYKogibaAI4IEU8uzenoJeEl3k+UEw==", "opencode"),
        "lintai": ("github", "777genius/lintai", "v0.1.3", "lintai-v0.1.3-x86_64-unknown-linux-gnu.tar.gz", "sha256:2b3d176db752433b904a4b42375543ff398f4841d22e48f7d4f23ded925b72da", "lintai"),
    },
    "linux-arm64": {
        "rg": ("github", "BurntSushi/ripgrep", "15.2.0", "ripgrep-15.2.0-aarch64-unknown-linux-gnu.tar.gz", "sha256:a740b91c82eaf9914cfedd353572f2791cbe0162c84101ee0951058f4dcbc90d", "rg"),
        "codex": ("github", "openai/codex", "rust-v0.153.4", "codex-aarch64-unknown-linux-musl.tar.gz", "sha256:5cda6182bd94c3a30f2eb63a495489ebf7f691fddb14d70f48c6c1a5071b6cde", "codex-aarch64-unknown-linux-musl"),
        "claude": ("npm", "@anthropic-ai/claude-code-linux-arm64", "2.1.263", "claude-code-linux-arm64-2.1.263.tgz", "sha512-RlJtLbl8xqFMf2zUdOKD4o5FkNhcgGjlS3Un8PNfSbv1fLQg3SqBQgEJhNEtSeKlEsOs26RnCG/jVk4yah8Udw==", "claude"),
        "opencode": ("npm", "opencode-linux-arm64", "1.18.34", "opencode-linux-arm64-1.18.34.tgz", "sha512-ZSjqcH0MEbAzLEmkRC9Aop1PbWZxe2NuKONAE/x8MRQdjKdOepX7M50UpjbsNoiLMkP584Z98Mg4a42fJhouvA==", "opencode"),
        "lintai": ("github", "777genius/lintai", "v0.1.3", "lintai-v0.1.3-aarch64-unknown-linux-gnu.tar.gz", "sha256:132a37610575bd251ecaf0be4c6090dad144dd1397c99aad989a3944c63c3d4a", "lintai"),
    },
    "darwin-arm64": {
        "rg": ("github", "BurntSushi/ripgrep", "15.2.0", "ripgrep-15.2.0-aarch64-apple-darwin.tar.gz", "sha256:3750b2e93f37e0c692657da574d7019a101c0084da05a790c83fd335bad973e4", "rg"),
        "codex": ("github", "openai/codex", "rust-v0.153.4", "codex-aarch64-apple-darwin.tar.gz", "sha256:8cf911ea676523bfb2121ec561848d2aba564890ad536db4d8a3353f2b9850b1", "codex-aarch64-apple-darwin"),
        "claude": ("npm", "@anthropic-ai/claude-code-darwin-arm64", "2.1.263", "claude-code-darwin-arm64-2.1.263.tgz", "sha512-yLv8MtgulGMGCWTwDUSmlEL0+94sxKP3vJm0SAXZX+0qVQ09PrjVSRC0ibtVeW7xymyhvP1JaUimOyp+t2wO5g==", "claude"),
        "opencode": ("npm", "opencode-darwin-arm64", "1.18.34", "opencode-darwin-arm64-1.18.34.tgz", "sha512-ioBEvc3nUA64waDIVsphh92LgJgyTbq+uRd0OurdqqT9WEI9rp4J7NrA24NfL6epCa1Xr06TnRx5+th9W3T/sA==", "opencode"),
        "lintai": ("github", "777genius/lintai", "v0.1.3", "lintai-v0.1.3-aarch64-apple-darwin.tar.gz", "sha256:be8b263e2323074080d928ea7c2129458299a6d03f7a9f178dfc1aa8e6bc17ff", "lintai"),
    },
    "windows-amd64": {
        "rg": ("github", "BurntSushi/ripgrep", "15.2.0", "ripgrep-15.2.0-x86_64-pc-windows-msvc.zip", "sha256:71b2fef860abe467217a538ff31de02f5258807c0129f771846f87bd029aafc5", "rg.exe"),
        "codex": ("github", "openai/codex", "rust-v0.153.4", "codex-x86_64-pc-windows-msvc.exe.zip", "sha256:c016b0e6968b78586919c720d2685a03712f6d5f11bcd9d6f92c91eb8c41ba16", "codex-x86_64-pc-windows-msvc.exe"),
        "claude": ("npm", "@anthropic-ai/claude-code-win32-x64", "2.1.263", "claude-code-win32-x64-2.1.263.tgz", "sha512-P1LnudAWj2ptyE0IZzCZKAe7nU7LxqlkcLdBfp8FsHlH5dp75Og4JJ6TClvfjanHn3shYW4CYN6oI1vSqZlkHw==", "claude.exe"),
        "opencode": ("npm", "opencode-windows-x64", "1.18.34", "opencode-windows-x64-1.18.34.tgz", "sha512-Nbw1JUHcMd+6Zab97tvhiR/wzMBrtFbHMog3w+HssBqt0068BLdpPadLmo72+vPtBu+ZxXIZzqNB9R3qtca7qg==", "opencode.exe"),
        # Genuine Kimi 2.3.2 Windows binary: independently SHA-256 pinned official
        # GitHub asset (not the npm .cmd dispatcher, rejected by the adapter).
        "kimi": ("github", "MoonshotAI/kimi-code", "@moonshot-ai/kimi-code@2.3.2", "kimi-code-win32-x64.zip", "sha256:398fff295d3ddaffe4fbefd9586e6cdc3eacd67bdb4437a43184615a1934ee74", "kimi.exe"),
        "lintai": ("github", "777genius/lintai", "v0.1.3", "lintai-v0.1.3-x86_64-pc-windows-msvc.zip", "sha256:2f61f6a83a160afa3feed9ea1722b82d0d938ebff865a4e20d39b5f55270c911", "lintai.exe"),
    },
}
# Current-source Codex needs the selected-server MCP API qualified in 0.162.0.
# Keep literal PINS above unchanged for released/draft evidence and its verifier.
CODEX_SOURCE_PINS = {
    "linux-amd64": ("github", "openai/codex", "rust-v0.162.0", "codex-x86_64-unknown-linux-musl.tar.gz", "sha256:8daf67f6261161aa5939d8d42a516032d760406216779d7ce6040f242140ff73", "codex-x86_64-unknown-linux-musl"),
    "linux-arm64": ("github", "openai/codex", "rust-v0.162.0", "codex-aarch64-unknown-linux-musl.tar.gz", "sha256:15162a9b59edf8e512b27414ec0b7db22e6424a1262b0eee8666643e0d295c2f", "codex-aarch64-unknown-linux-musl"),
    "darwin-arm64": ("github", "openai/codex", "rust-v0.162.0", "codex-aarch64-apple-darwin.tar.gz", "sha256:98e9413a1bd167ae573723939ff178e6d44f1bb21d5cda960dbeb2fa65f49104", "codex-aarch64-apple-darwin"),
    "windows-amd64": ("github", "openai/codex", "rust-v0.162.0", "codex-x86_64-pc-windows-msvc.exe.zip", "sha256:46558d62bd36d0a87c8db11d440c05d2167e1b14e1d8525c6391ea78b50d8cfa", "codex-x86_64-pc-windows-msvc.exe"),
}

# Current-source V2 qualification uses official GitHub release assets. Retain
# the independently pinned V1 PINS above as a separate regression lane.
OPENCODE_V2_PINS = {
    "linux-amd64": ("github", "anomalyco/opencode", "v2.2.5", "opencode-linux-x64.tar.gz", "sha256:09f44302c10fd036912f59c81fd1aef5df45dd06f649197f9dfc9bbe2a79614e", "opencode"),
    "linux-arm64": ("github", "anomalyco/opencode", "v2.2.5", "opencode-linux-arm64.tar.gz", "sha256:5a528f42caf576c6cdece6a191eb273d3db54effa5518e0402684d8f8026aeb6", "opencode"),
    "darwin-arm64": ("github", "anomalyco/opencode", "v2.2.5", "opencode-darwin-arm64.zip", "sha256:25ba9908979fa7d764792c82589b4b5768ab1511154e0317d98aa77d216ce767", "opencode"),
    "windows-amd64": ("github", "anomalyco/opencode", "v2.2.5", "opencode-windows-x64.zip", "sha256:2f3bfd6b3527c60c2a882557b20ddc9ba6bdff4b5a8fe61c853da8fcfb3076e8", "opencode.exe"),
}


def selected_pin(args, name):
    if name == "codex" and not (getattr(args, "release_tag", None)
            or getattr(args, "release_state", "public") != "public"
            or getattr(args, "prepared_input", None) or getattr(args, "prepare_only", False)):
        return CODEX_SOURCE_PINS[args.target]
    if name == "opencode" and getattr(args, "opencode_generation", "v1") == "v2":
        return OPENCODE_V2_PINS[args.target]
    return PINS[args.target][name]


def expected_client_version(args):
    version = selected_pin(args, args.client)[2]
    if args.client == "codex":
        return version.removeprefix("rust-v")
    if args.client == "claude":
        return version + " (Claude Code)"
    return version.removeprefix("v")


# Exact, anchored selections: every selected test is required and every
# required test is selected (scripts/test_native_client_matrix.py checks both
# against the Go sources).
PATTERNS = {
    "codex": r"^TestAgentpluginsCodexNative(Lifecycle|CommandsLifecycle)$",
    "claude": r"^TestAgentpluginsClaudeNative(Lifecycle|RuntimeLifecycle|CommandsLifecycle)$",
    "opencode": r"^TestAgentpluginsOpenCodeNative(Lifecycle|ToolCollision|RuntimeExtended|CommandsLifecycle)$",
}
REQUIRED_TESTS = {
    "codex": {"TestAgentpluginsCodexNativeLifecycle", "TestAgentpluginsCodexNativeCommandsLifecycle"},
    "claude": {"TestAgentpluginsClaudeNativeLifecycle", "TestAgentpluginsClaudeNativeRuntimeLifecycle", "TestAgentpluginsClaudeNativeCommandsLifecycle"},
    "opencode": {"TestAgentpluginsOpenCodeNativeLifecycle", "TestAgentpluginsOpenCodeNativeToolCollision", "TestAgentpluginsOpenCodeNativeRuntimeExtended", "TestAgentpluginsOpenCodeNativeCommandsLifecycle"},
}
PROJECT_TESTS = {
    # Expanded current-source matrix: also require genuine user/global raw Skill
    # E2E. Released/draft native qualification keeps its existing test set.
    "codex": {"TestAgentpluginsCodexNativeProjectComponentsLifecycle", "TestAgentpluginsCodexNativeTrustedProjectMCP", "TestAgentpluginsCodexNativeProjectModelForeignMCP", "TestAgentpluginsCodexNativeForeignSkillCLIRefusal", "TestAgentpluginsCodexNativeRawUserSkillLifecycle", "TestAgentpluginsCodexClaudeNativeDualUserSkillLifecycle", "TestAgentpluginsCodexClaudeNativeDirectoryPluginLifecycle", "TestAgentpluginsCodexClaudeNativeDirectoryContinuationWithRetainedCursor", "TestAgentpluginsCodexClaudeNativeMixedProjectSkillsLifecycle"},
    "claude": {"TestAgentpluginsClaudeNativeProjectPreparedLifecycle", "TestAgentpluginsClaudeNativeTrustedProjectDiscovery", "TestAgentpluginsClaudeNativeTrustedProjectMCPCall", "TestAgentpluginsClaudeNativeSecondaryProfileIsolation", "TestAgentpluginsClaudeNativeRawUserSkillLifecycle"},
    "opencode": {"TestAgentpluginsOpenCodeNativeProjectComponentsLifecycle"},
}

# V2 retains the reviewed A/B lifecycle, then independently proves a real
# stdio MCP initialize + tools/list path without using vendor credentials.
# V1 retains its pin and separately requires current-source pure Skill Ready.
OPENCODE_V2_PROJECT_TESTS = PROJECT_TESTS["opencode"] | {"TestAgentpluginsOpenCodeV2NativeProjectMCPHandshake"}
BROWSER_PROJECT_TEST = "TestAgentpluginsCodexClaudeNativeBrowserProjectSkillsLifecycle"
OPENCODE_V1_SKILL_TEST = "TestAgentpluginsOpenCodeNativeProjectSkillReadyLifecycle"


def select_native_tests(client, project_components=False, released=False, opencode_generation="v1"):
    """Keep current-source project proof separate from released user evidence."""
    if opencode_generation == "v2":
        if client != "opencode" or not project_components or released:
            raise ValueError("V2 qualification requires current-source OpenCode project scope")
        required = OPENCODE_V2_PROJECT_TESTS
        return "^(?:" + "|".join(re.escape(name) for name in sorted(required)) + ")$", required
    if opencode_generation != "v1":
        raise ValueError("unknown OpenCode generation")
    if not project_components:
        return PATTERNS[client], REQUIRED_TESTS[client]
    if released or client not in PROJECT_TESTS:
        raise ValueError("project proof requires a qualified current-source client, not a released/draft installer")
    required = REQUIRED_TESTS[client] | PROJECT_TESTS[client]
    if client == "opencode":
        required = required | {OPENCODE_V1_SKILL_TEST}
    return "^(?:" + "|".join(re.escape(name) for name in sorted(required)) + ")$", required


def collect_opencode_project_artifact(fixture, output):
    """Only the new admitted envelope, in a finite child; never copy its raw tree."""
    destination = output / (fixture.name + ".zip")
    error = None
    try:
        result = subprocess.run([sys.executable, str(Path(__file__).with_name("native_client_project_artifacts.py")),
                                 str(fixture), str(destination)], stdout=subprocess.DEVNULL,
                                stderr=subprocess.DEVNULL, timeout=5, check=False)
        if result.returncode:
            error = "project envelope child refused (exit " + str(result.returncode) + ")"
    except (OSError, subprocess.TimeoutExpired) as failure:
        error = type(failure).__name__ + ": project envelope child failed or exceeded five seconds"
    try:
        info = destination.lstat()
        valid = not destination.is_symlink() and destination.is_file() and info.st_nlink == 1 and info.st_size <= 32 << 20
    except OSError:
        valid = False
    if error or not valid:
        error = error or "project envelope archive admission refused"
        # Write outside upload and atomically replace the final leaf, including
        # a refused symlink; never open its target. No recursive failure cleanup.
        pending_root = Path(tempfile.mkdtemp(prefix="opencode-fallback-", dir=fixture.parent))
        pending = pending_root / "failure.zip"
        with zipfile.ZipFile(pending, "x", compression=zipfile.ZIP_STORED) as archive:
            archive.writestr("opencode-project-evidence.json", json.dumps({"success": False,
                "native_discovery_qualified": False, "native_mcp_initialization_qualified": False,
                "native_model_use_qualified": False, "artifact_admission_error": error, "artifact_python_runtime": {"version": sys.version[:512], "implementation": sys.implementation.name[:64], "executable": sys.executable[:1024]}}))
        if destination.exists() and destination.is_dir() and not destination.is_symlink():
            os.replace(destination, pending_root / "refused-directory")
        os.replace(pending, destination)
    return error


def require_verified_pin(pin):
    if not isinstance(pin, str) or not (
        re.fullmatch(r"sha256:[0-9a-f]{64}", pin)
        or re.fullmatch(r"sha512-[A-Za-z0-9+/]{86}==", pin)
    ):
        raise ValueError("unfilled or invalid archive pin; verify exact upstream archive before native dispatch")


def verify_digest(body, pin, tool="archive"):
    require_verified_pin(pin)
    if pin.startswith("sha256:"):
        actual = "sha256:" + hashlib.sha256(body).hexdigest()
    elif pin.startswith("sha512-"):
        actual = "sha512-" + base64.b64encode(hashlib.sha512(body).digest()).decode()
    else:
        raise ValueError("unsupported archive digest")
    if actual != pin:
        key = tool if tool in ("codex", "claude", "opencode", "lintai", "rg", "kimi") else "archive"
        algorithm = "sha256" if pin.startswith("sha256:") else "sha512"
        expected = pin[7:] if algorithm == "sha256" else base64.b64decode(pin[7:]).hex()
        observed = actual[7:] if algorithm == "sha256" else base64.b64decode(actual[7:]).hex()
        raise ValueError(f"archive integrity mismatch: tool={key} algorithm={algorithm} expected={expected} actual={observed}")


def extract_binary(body, archive, basename):
    # Only materialize the exact regular binary; archive paths never become paths
    # on disk, so symlinks, traversal, and arbitrary package scripts cannot run.
    if archive.endswith(".zip"):
        with zipfile.ZipFile(io.BytesIO(body)) as source:
            matches = [m for m in source.infolist() if not m.is_dir() and Path(m.filename).name == basename and ((m.external_attr >> 16) & 0o170000) != 0o120000]
            if len(matches) != 1:
                raise ValueError(f"expected one {basename} binary, found {len(matches)}")
            return source.read(matches[0])
    with tarfile.open(fileobj=io.BytesIO(body), mode="r:gz") as source:
        matches = [m for m in source.getmembers() if m.isfile() and Path(m.name).name == basename]
        if len(matches) != 1:
            raise ValueError(f"expected one {basename} binary, found {len(matches)}")
        return source.extractfile(matches[0]).read()


def provision(pin, directory, name):
    kind, repository, version, archive, digest, basename = pin
    require_verified_pin(digest)
    if kind == "github":
        subprocess.run(["gh", "release", "download", version, "--repo", repository, "--pattern", archive, "--dir", str(directory)], check=True, timeout=240)
        body = (directory / archive).read_bytes()
        source = f"https://github.com/{repository}/releases/tag/{version}"
    else:
        url = f"https://registry.npmjs.org/{repository}/-/{archive}"
        with urllib.request.urlopen(url, timeout=180) as response:
            body = response.read(400 << 20)
        source = url
    verify_digest(body, digest, name)
    binary = extract_binary(body, archive, basename)
    path = directory / (name + (".exe" if os.name == "nt" else ""))
    path.write_bytes(binary)
    path.chmod(0o700)
    (directory / archive).unlink(missing_ok=True)
    return path, {"source": source, "version": version, "archive": archive, "archive_integrity": digest, "binary_sha256": hashlib.sha256(binary).hexdigest()}


def provision_release(source, directory, target, tag, commit, repository):
    """Verify public producer bytes before executing them; never rebuild installer."""
    if not re.fullmatch(r"agentplugins-v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)", tag):
        raise ValueError("an exact stable release tag is required")
    if not re.fullmatch(r"[0-9a-f]{40}", commit):
        raise ValueError("an exact producer source commit is required")
    if repository != "777genius/universal-agent-plugins":
        raise ValueError("unsupported binary producer repository")
    metadata = json.loads(subprocess.check_output(["gh", "api", f"repos/{repository}/releases/tags/{tag}"], encoding="utf-8", errors="strict"))
    if metadata.get("draft") is not False or metadata.get("prerelease") is not False or metadata.get("tag_name") != tag:
        raise ValueError("native release proof requires an exact public stable release")
    tagged = json.loads(subprocess.check_output(["gh", "api", f"repos/{repository}/commits/{tag}"], encoding="utf-8", errors="strict"))
    if tagged.get("sha") != commit:
        raise ValueError("producer release tag differs from expected commit")
    tree = tagged["commit"]["tree"]["sha"]
    if not re.fullmatch(r"[0-9a-f]{40}", tree):
        raise ValueError("invalid producer source tree")
    assets = directory / "release-assets"
    assets.mkdir()
    subprocess.run(["gh", "release", "download", tag, "--repo", repository, "--dir", str(assets)], check=True, timeout=300)
    verified = json.loads(subprocess.check_output(["node", str(source / "npm/agentplugins/scripts/release-assets.js"), "verify", str(assets), tag, commit], encoding="utf-8", errors="strict", timeout=60))
    selected = verified["assets"][target]
    installer = assets / selected["file"]
    attestations = {}
    for name in (selected["file"], "checksums.txt", "release-manifest.json"):
        attestations[name] = json.loads(subprocess.check_output([
            "gh", "attestation", "verify", str(assets / name), "--repo", repository,
            "--signer-workflow", f"github.com/{repository}/.github/workflows/agentplugins-release.yml",
            "--source-digest", commit, "--deny-self-hosted-runners", "--format", "json"], encoding="utf-8", errors="strict", timeout=180))
    installer.chmod(0o700)
    return installer, {"acquisition": "public GitHub release download", "repository": repository,
        "tag": tag, "version": verified["version"], "commit": commit, "tree": tree,
        "file": selected["file"], "binary_sha256": selected["sha256"], "size": selected["size"],
        "manifest_sha256": verified["manifest_sha256"],
        "checksums_sha256": hashlib.sha256((assets / "checksums.txt").read_bytes()).hexdigest(),
        "attestations": attestations}


def require_hosted(target):
    if any(os.environ.get(k) != v for k, v in {"GITHUB_ACTIONS": "true", "RUNNER_ENVIRONMENT": "github-hosted", "AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED": "1"}.items()):
        raise RuntimeError("native proof requires explicit opt-in on a disposable GitHub-hosted runner")
    machine = {"aarch64": "arm64", "arm64": "arm64", "x86_64": "amd64", "amd64": "amd64"}.get(platform.machine().lower())
    actual = platform.system().lower() + "-" + str(machine)
    if actual != target:
        raise RuntimeError(f"target {target} does not match actual native platform {actual}")


def disposable_runtime_environment(target):
    # Recheck the actual runner before granting the runtime's Linux test opt-in.
    require_hosted(target)
    env = {"GITHUB_ACTIONS": "true", "RUNNER_ENVIRONMENT": "github-hosted", "AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED": "1"}
    if target in ("linux-arm64", "linux-amd64"):
        env["AGENTPLUGINS_NATIVE_DISPOSABLE_LINUX"] = "1"
    return env


def profile_environment(home, target):
    """Prepare the fresh profile before any installer probe or native test."""
    env = {"HOME": str(home), "USERPROFILE": str(home)}
    if target == "windows-amd64":
        for key, directory in (("APPDATA", "Roaming"), ("LOCALAPPDATA", "Local")):
            path = home / "AppData" / directory
            path.mkdir(parents=True, exist_ok=False)
            env[key] = str(path)
    for key, directory in (("XDG_CONFIG_HOME", "config"), ("XDG_CACHE_HOME", "cache"),
                           ("XDG_STATE_HOME", "state"), ("XDG_DATA_HOME", "data"),
                           ("NPM_CONFIG_CACHE", "npm-cache")):
        path = home / directory
        path.mkdir()
        env[key] = str(path)
    for key, filename in (("NPM_CONFIG_USERCONFIG", "npm-user-config"),
                          ("NPM_CONFIG_GLOBALCONFIG", "npm-global-config"),
                          ("GIT_CONFIG_GLOBAL", "git-config")):
        path = home / filename
        path.write_text("")
        env[key] = str(path)
    env["GIT_CONFIG_NOSYSTEM"] = "1"
    env["GIT_TERMINAL_PROMPT"] = "0"
    return env


def find_git_bash(git):
    # GitHub runners may expose Git through bin, cmd, or mingw64/bin.
    # Search only the detected installation ancestors, never an ambient shell.
    path = Path(git).resolve()
    for parent in list(path.parents)[:3]:
        candidate = parent / "bin/bash.exe"
        if candidate.is_file():
            return candidate
    return None


def prepared_release(source, args):
    root = args.prepared_input.resolve()
    if args.prepare_only:
        root.mkdir(parents=True, exist_ok=False)
        if args.release_state == 'draft':
            tarball, assets, verified, release = draft.acquire(source, root, args, root)
            paths = [str(p.relative_to(root)) for p in (tarball, assets)]
        else:
            installer, release = provision_release(source, root, args.target, args.release_tag, args.release_commit, args.release_repo)
            paths, verified = [str(installer.relative_to(root))], None
        tool_dir = root / 'prepared-tools'
        tool_dir.mkdir()
        tools = {}
        for name in (args.client, 'lintai', 'rg'):
            pin = selected_pin(args, name)
            path, evidence = provision(pin, tool_dir, name)
            tools[name] = dict(path=path.relative_to(root).as_posix(),
                               pin=list(pin), evidence=evidence)
        record = dict(state=args.release_state, tag=args.release_tag, commit=args.release_commit,
                      target=args.target, client=args.client, tools=tools,
                      release=release, paths=paths, verified=verified,
                      files={p.relative_to(root).as_posix(): draft.digest(p) for p in root.rglob('*') if p.is_file()})
        (root / 'prepared.json').write_text(json.dumps(record))
        if os.environ.get('GITHUB_OUTPUT'):
            with open(os.environ['GITHUB_OUTPUT'], 'a') as stream:
                stream.write('prepared-sha256=' + draft.digest(root / 'prepared.json') + '\n')
        return
    record = load_prepared(args)
    paths = [root / name for name in record['paths']]
    draft.require(all(p.resolve().is_relative_to(root) and p.exists() for p in paths), 'missing prepared input')
    if args.release_state == 'draft':
        return *paths, record['verified'], record['release']
    return paths[0], record['release']


def load_prepared(args):
    """Authenticate the frozen release and tools without acquiring anything."""
    root = args.prepared_input.resolve()
    draft.require(not any(os.environ.get(k) for k in ('GH_TOKEN', 'GITHUB_TOKEN', 'NODE_AUTH_TOKEN', 'NPM_TOKEN')),
                  'prepared execution must not receive GH_TOKEN, GITHUB_TOKEN, NODE_AUTH_TOKEN, or NPM_TOKEN in its environment')
    draft.require(not args.prepared_input.is_symlink() and not (root / 'prepared.json').is_symlink()
                  and draft.digest(root / 'prepared.json') == os.environ.get('PREPARED_SHA256'), 'prepared manifest mismatch')
    record = json.loads((root / 'prepared.json').read_bytes())
    draft.require(record.get('client') == args.client, 'mixed prepared client')
    draft.require((record['state'], record['tag'], record['commit'], record['target']) ==
                  (args.release_state, args.release_tag, args.release_commit, args.target), 'mixed prepared inputs')
    files = {p.relative_to(root).as_posix(): p for p in root.rglob('*') if p.is_file()}
    draft.require(set(files) == set(record['files']) | {'prepared.json'} and
                  not any(p.is_symlink() for p in root.rglob('*')), 'unexpected prepared files')
    for name, sha in record['files'].items():
        draft.require(draft.digest(files[name]) == sha, 'tampered prepared file')
    tools = record.get('tools', {})
    draft.require(set(tools) == {args.client, 'lintai', 'rg'}, 'missing prepared tools')
    for name, tool in tools.items():
        pin = selected_pin(args, name)
        require_verified_pin(pin[4])
        draft.require(tool['pin'] == list(pin), 'prepared tool pin mismatch')
        draft.require(tool['path'] in record['files'] and
                      tool['evidence']['binary_sha256'] == record['files'][tool['path']],
                      'prepared tool digest mismatch')
    return record


def prepared_tools(args, directory):
    """Keep standalone acquisition, but consume only frozen bytes when supplied."""
    names = (args.client, 'lintai', 'rg')
    if args.prepared_input is None:
        return {name: provision(selected_pin(args, name), directory, name) for name in names}
    record = load_prepared(args)
    root = args.prepared_input.resolve()
    result = {}
    for name in names:
        tool = record['tools'][name]
        body = (root / tool['path']).read_bytes()
        draft.require(hashlib.sha256(body).hexdigest() == tool['evidence']['binary_sha256'],
                      'tampered prepared tool')
        path = directory / (name + ('.exe' if os.name == 'nt' else ''))
        path.write_bytes(body)
        path.chmod(0o700)
        result[name] = path, tool['evidence']
    return result


def validate_browser_skills(client, target, project_components, released, required_tests):
    """Admit real user and untrusted-project browser installs in the same lane."""
    dual = "TestAgentpluginsCodexClaudeNativeDualUserSkillLifecycle"
    if client != "codex" or target != "linux-amd64" or not project_components or released or dual not in required_tests:
        raise ValueError("browser Skills proof requires current-source Linux Codex project qualification with the dual-client lifecycle")


def browser_native_tests(client, target, project_components, released, required_tests):
    validate_browser_skills(client, target, project_components, released, required_tests)
    required = required_tests | {BROWSER_PROJECT_TEST}
    return "^(?:" + "|".join(re.escape(name) for name in sorted(required)) + ")$", required


def project_terminal_environment(source, target):
    # Independent of browser provisioning. Reuse the existing platform owners.
    require_hosted(target)
    if target not in ("linux-amd64", "linux-arm64", "darwin-arm64", "windows-amd64"):
        raise ValueError("native project keyboard proof requires a supported host")
    python = Path(sys.executable).resolve(strict=True)
    source = source.resolve(strict=True)
    names = ["native_skills.py", "harness.py"]
    if target == "windows-amd64":
        names.extend(("native_skills_windows.py", "windows_conpty.py", "windows_job.py",
                      "skills_matrix.py", "skills_fixture.py", "skills_oracles.py"))
    else:
        names.append("pty_owner.py")
    for path in (python, *(source / "scripts/terminal-ui" / name for name in names)):
        if not path.is_file():
            raise RuntimeError("native project keyboard tooling is missing: " + str(path))
    return {"AGENTPLUGINS_NATIVE_PROJECT_SOURCE": str(source),
            "AGENTPLUGINS_NATIVE_PROJECT_PYTHON": str(python)}


def browser_runtime_environment(source):
    # Reuse the same disposable-hosted boundary and already pinned native tools.
    # Forward resolved tooling paths, never the provisioner's tokens or HOME.
    require_hosted("linux-amd64")
    node = shutil.which("node")
    if not node:
        raise RuntimeError("browser Skills proof requires the workflow Node runtime")
    node, python = Path(node).resolve(strict=True), Path(sys.executable).resolve(strict=True)
    cache = Path(os.environ.get("PLAYWRIGHT_BROWSERS_PATH", ""))
    expected = Path(os.environ["RUNNER_TEMP"]).resolve() / "uap-native-browser"
    if not cache.is_absolute() or cache.resolve(strict=True) != expected or not cache.is_dir():
        raise RuntimeError("browser Skills proof requires its exact disposable Chromium cache")
    for path in (node, python, source / "ui/skills-picker/node_modules/@playwright/test/cli.js",
                 source / "scripts/terminal-ui/native_browser.py"):
        if not path.is_file():
            raise RuntimeError("browser Skills proof is missing an exact tooling file: " + str(path))
    return {"AGENTPLUGINS_NATIVE_BROWSER_LIVE": "1",
            "AGENTPLUGINS_NATIVE_BROWSER_SOURCE": str(source),
            "AGENTPLUGINS_NATIVE_BROWSER_NODE": str(node),
            "AGENTPLUGINS_NATIVE_BROWSER_PYTHON": str(python),
            "PLAYWRIGHT_BROWSERS_PATH": str(cache.resolve())}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client", choices=PATTERNS, required=True)
    parser.add_argument("--target", choices=PINS, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--release-tag")
    parser.add_argument("--release-commit")
    parser.add_argument("--release-repo", default="777genius/universal-agent-plugins")
    parser.add_argument("--release-state", choices=("public", "draft"), default="public")
    for field in draft.FIELDS:
        parser.add_argument("--" + field.replace("_", "-"), default="")
    parser.add_argument("--producer-source", type=Path)
    parser.add_argument("--prepare-only", action="store_true")
    parser.add_argument("--prepared-input", type=Path)
    parser.add_argument("--target-scope", choices=('historical-nine', 'linux-amd64'), default='historical-nine')
    parser.add_argument("--project-components", action="store_true", help="also require current-source project lifecycle evidence with explicit discovery limits; never released/draft proof")
    parser.add_argument("--opencode-generation", choices=("v1", "v2"), default="v1", help="select pinned OpenCode native generation; V2 requires current-source project proof")
    parser.add_argument("--browser-skills", action="store_true", help="drive the required dual-user and dual-project Skill installs through the real browser and public CLI; current-source Linux Codex only")
    args = parser.parse_args()
    draft.validate(args)
    if args.opencode_generation == "v2" and (args.client != "opencode" or not args.project_components or args.release_tag or args.release_state != "public" or args.prepared_input or args.prepare_only):
        parser.error("V2 requires non-prepared current-source OpenCode --project-components")
    if args.release_state == "draft" and args.producer_source is None:
        parser.error("draft mode requires --producer-source")
    if args.release_state == "public" and args.producer_source is not None:
        parser.error("public mode must not receive --producer-source")
    if bool(args.release_tag) != bool(args.release_commit):
        parser.error("--release-tag and --release-commit must be supplied together")
    try:
        pattern, required_tests = select_native_tests(args.client, args.project_components,
            bool(args.release_tag) or args.release_state == "draft" or bool(args.prepared_input) or args.prepare_only, args.opencode_generation)
    except ValueError as error:
        parser.error(str(error))
    if args.browser_skills:
        try:
            pattern, required_tests = browser_native_tests(args.client, args.target, args.project_components,
                bool(args.release_tag) or args.release_state == "draft" or bool(args.prepared_input) or args.prepare_only,
                required_tests)
        except ValueError as error:
            parser.error(str(error))
    require_hosted(args.target)
    source = Path(__file__).resolve().parents[1]
    if args.prepare_only:
        if args.prepared_input is None or not args.release_tag:
            parser.error("preparation requires --prepared-input and an exact release")
        prepared_release(source, args)
        return
    prepared = prepared_release(source, args) if args.prepared_input else None
    if args.release_state == 'draft' and prepared is None:
        parser.error("draft execution requires prepared inputs")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    scratch = Path(tempfile.mkdtemp(prefix="uap-native-hosted-", dir=os.environ["RUNNER_TEMP"])).resolve()
    identity = {"schema_version": 1, "python_runtime": {"version": sys.version[:512], "implementation": sys.implementation.name[:64], "executable": sys.executable[:1024]}, "client": args.client, "target": args.target, "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "isolation": "disposable GitHub-hosted machine; explicit subprocess environments and fresh profiles; no OS/process isolation from runner or later steps", "network": "not blocked; scripted loopback model endpoints; no real-model or OAuth proof", "status": "failed", "scratch": str(scratch)}
    try:
        for key, rev in [("commit", "HEAD"), ("tree", "HEAD^{tree}")]:
            identity[key] = subprocess.check_output(["git", "rev-parse", rev], cwd=source, encoding="utf-8", errors="strict").strip()
        expected = os.environ.get("EXPECTED_COMMIT", "")
        if not re.fullmatch(r"[0-9a-f]{40}", expected) or identity["commit"] != expected:
            raise RuntimeError("checkout differs from expected exact workflow source commit")
        if subprocess.check_output(["git", "status", "--porcelain", "--untracked-files=normal"], cwd=source):
            raise RuntimeError("native proof must build a clean exact checkout")
        for key in (args.client, "lintai", "rg"):
            require_verified_pin(selected_pin(args, key)[4])
        binary_dir = scratch / "bin"
        binary_dir.mkdir()
        tools = prepared_tools(args, binary_dir)
        # The current-source Codex lane also qualifies a single UAP
        # transaction against two *real* pinned clients. Never widen the
        # release/draft tool supply or any OpenCode-only lane.
        dual_peer = None
        if args.client == "codex" and args.project_components:
            peer_pin = selected_pin(args, "claude")
            require_verified_pin(peer_pin[4])
            dual_peer = provision(peer_pin, binary_dir, "claude")
            identity["dual_peer_asset"] = dual_peer[1]
        client, client_evidence = tools[args.client]
        scanner, scanner_evidence = tools["lintai"]
        identity["client_asset"] = client_evidence
        if args.client == "opencode":
            identity["opencode_generation"] = args.opencode_generation
        identity["scanner_asset"] = scanner_evidence
        _, identity["ripgrep_asset"] = tools["rg"]
        suffix = ".exe" if os.name == "nt" else ""
        installer, probe, tests = [binary_dir / (p + suffix) for p in ("agentplugins", "native-probe", "repotests")]
        commands = [(["go", "build", "-trimpath", "-o", str(probe), "./repotests/testdata/agentplugins_native_probe"], source), (["go", "test", "-c", "-o", str(tests), "./repotests"], source)]
        source_directory_version = None
        if args.release_state == "draft":
            identity["helper_sha256"] = draft.helper_hashes(source)
            tarball, frozen_assets, verified, identity["installer_release"] = prepared
            shutil.copyfile(args.prepared_input / "initial-draft.json", output / "initial-draft.json")
        elif args.release_tag:
            installer, identity["installer_release"] = prepared if prepared is not None else provision_release(source, binary_dir, args.target, args.release_tag, args.release_commit, args.release_repo)
        else:
            build = ["go", "build", "-trimpath"]
            if args.client == "codex" and args.project_components and args.release_state == "public":
                # Match the existing source-preview version form. Preserve the
                # signed Directory's minimum-version check, not a test override.
                source_directory_version = "0.1.95+source." + identity["commit"][:12]
                build.append("-ldflags=-X=main.version=" + source_directory_version)
            commands.insert(0, (build + ["-o", str(installer), "./cmd/agentplugins"], source / "cli"))
        project = scratch / "project"
        project.mkdir()
        evidence_root = scratch / "evidence"
        evidence_root.mkdir()
        home = scratch / "home"
        home.mkdir()
        env = {**profile_environment(home, args.target), "TEMP": str(evidence_root), "TMP": str(evidence_root), "TMPDIR": str(evidence_root), "PATH": str(binary_dir), "LANG": "en_US.UTF-8", **disposable_runtime_environment(args.target), "AGENTPLUGINS_INSTALLER_BIN": str(installer), "AGENTPLUGINS_INSTALLER_COMMIT": identity["commit"], "AGENTPLUGINS_INSTALLER_TREE": identity["tree"], "AGENTPLUGINS_NATIVE_PROBE_BIN": str(probe), "AGENTPLUGINS_LINTAI_BIN": str(scanner), "AGENTPLUGINS_LINTAI_SHA256": scanner_evidence["binary_sha256"], "AGENTPLUGINS_LINTAI_ARCHIVE_SHA256": PINS[args.target]["lintai"][4].split(":", 1)[1]}
        if args.browser_skills:
            browser_env = browser_runtime_environment(source)
            env.update(browser_env)
            identity["browser_skills"] = {"required_test": "TestAgentpluginsCodexClaudeNativeDualUserSkillLifecycle",
                "required_tests": ["TestAgentpluginsCodexClaudeNativeDualUserSkillLifecycle", BROWSER_PROJECT_TEST],
                "install_surface": "Chromium -> public CLI --ui -> real pinned Codex and Claude",
                "node_sha256": hashlib.sha256(Path(browser_env["AGENTPLUGINS_NATIVE_BROWSER_NODE"]).read_bytes()).hexdigest(),
                "python_sha256": hashlib.sha256(Path(browser_env["AGENTPLUGINS_NATIVE_BROWSER_PYTHON"]).read_bytes()).hexdigest()}
        if os.name == "nt":
            env["SystemRoot"] = os.environ["SystemRoot"]
            env["COMSPEC"] = str(Path(env["SystemRoot"]) / "System32/cmd.exe")
            env["PATH"] += os.pathsep + str(Path(env["SystemRoot"]) / "System32")
            git = shutil.which("git")
            if not git:
                raise RuntimeError("Windows native proof requires the runner Git installation")
            if git:
                env["PATH"] += os.pathsep + str(Path(git).parent)
                env["AGENTPLUGINS_NATIVE_GIT_BIN_DIR"] = str(Path(git).parent)
                identity["git_path"] = git
                identity["git_version"] = subprocess.check_output([git, "--version"], encoding="utf-8", errors="strict").strip()
                bash = find_git_bash(git)
                if args.client == "claude" and bash is None:
                    raise RuntimeError("Claude Windows proof requires Git Bash in the detected Git installation")
                if bash is not None:
                    env["AGENTPLUGINS_NATIVE_GIT_BASH_PATH"] = str(bash)
                    env["AGENTPLUGINS_NATIVE_GIT_SHELL_BIN_DIR"] = str(bash.parent)
                    env["PATH"] += os.pathsep + str(bash.parent)
                    shell = bash.parent / "sh.exe"
                    if args.client == "opencode" and not shell.is_file():
                        raise RuntimeError("OpenCode lifecycle fixture requires sh.exe from the detected Git installation")
                    if shell.is_file():
                        identity["git_sh_sha256"] = hashlib.sha256(shell.read_bytes()).hexdigest()
                    identity["git_bash_sha256"] = hashlib.sha256(bash.read_bytes()).hexdigest()
        else:
            env["PATH"] += ":/usr/bin:/bin"
        build_env = dict(env)
        go = shutil.which("go")
        if not go:
            raise RuntimeError("Go toolchain missing")
        build_env["PATH"] = str(Path(go).parent) + os.pathsep + build_env["PATH"]
        build_env["GOPATH"] = str(scratch / "go")
        build_env["GOCACHE"] = str(scratch / "go-cache")
        for command, cwd in commands:
            subprocess.run(command, cwd=cwd, env=build_env, check=True, timeout=360)
        identity["harness_build_sha256"] = {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in (probe, tests)}
        if args.release_state == "draft":
            installer, identity["packaged_acquisition"] = draft.bootstrap(tarball, frozen_assets, verified, args.target, scratch, env)
            env["AGENTPLUGINS_INSTALLER_BIN"] = str(installer)
        identity["installer_sha256"] = hashlib.sha256(installer.read_bytes()).hexdigest()
        if source_directory_version is not None:
            measured = subprocess.check_output([str(installer), "version"], cwd=project, env=env,
                                               encoding="utf-8", errors="strict", timeout=30).strip()
            identity["installer_version_measured"] = measured
            if measured != "agentplugins " + source_directory_version:
                raise RuntimeError("current-source Directory installer build version mismatch")
        if args.release_tag:
            release = identity["installer_release"]
            env["AGENTPLUGINS_INSTALLER_COMMIT"] = release["commit"]
            env["AGENTPLUGINS_INSTALLER_TREE"] = release["tree"]
            measured = subprocess.check_output([str(installer), "version"], cwd=project, env=env, encoding="utf-8", errors="strict", timeout=30).strip()
            identity["installer_version_measured"] = measured
            if measured != "agentplugins " + release["version"]:
                raise RuntimeError(f"released installer version mismatch: {measured!r}")
        # Compare only the current-source Codex project gate with the actual
        # immutable published 0.1.95 binary, verified via release manifest and
        # GitHub Actions build attestations. Never rebuild the baseline.
        if args.client == "codex" and args.project_components and not args.release_tag and args.release_state == "public":
            release_dir = binary_dir / "published-uap-0.1.95"
            release_dir.mkdir()
            published, proof = provision_release(source, release_dir, args.target,
                "agentplugins-v0.1.95", "ec85ee7d759944b9799e451c96bfc1859f9d5533",
                "777genius/universal-agent-plugins")
            digest = hashlib.sha256(published.read_bytes()).hexdigest()
            if digest != proof["binary_sha256"]:
                raise RuntimeError("published comparison binary mismatch")
            measured = subprocess.check_output([str(published), "version"], cwd=project, env=env,
                                               encoding="utf-8", errors="strict", timeout=30).strip()
            if measured != "agentplugins 0.1.95":
                raise RuntimeError("published comparison version mismatch")
            identity["published_uap_0_1_95"] = {**proof, "measured_version": measured}
            env["AGENTPLUGINS_PUBLISHED_UAP_BIN"] = str(published)
            env["AGENTPLUGINS_PUBLISHED_UAP_SHA256"] = digest
        prefix = "AGENTPLUGINS_" + args.client.upper()
        env[prefix + "_NATIVE_E2E"] = "1"
        if args.project_components:
            env[prefix + "_PROJECT_NATIVE_E2E"] = "1"
        env[prefix + "_BIN"] = str(client)
        env[prefix + "_SHA256"] = client_evidence["binary_sha256"]
        env[prefix + "_VERSION"] = expected_client_version(args)
        if dual_peer is not None:
            env["AGENTPLUGINS_NATIVE_PROJECT_SOURCE"] = str(source)
            terminal_env = project_terminal_environment(source, args.target)
            env.update(terminal_env)
            identity["project_terminal"] = {
                "surface": "native Windows Plain ConPTY" if args.target == "windows-amd64" else "native Unix PTY",
                "python_sha256": hashlib.sha256(Path(terminal_env["AGENTPLUGINS_NATIVE_PROJECT_PYTHON"]).read_bytes()).hexdigest(),
            }
            env["AGENTPLUGINS_DUAL_CODEX_CLAUDE_NATIVE_E2E"] = "1"
            env["AGENTPLUGINS_CLAUDE_BIN"] = str(dual_peer[0])
            env["AGENTPLUGINS_CLAUDE_SHA256"] = dual_peer[1]["binary_sha256"]
            env["AGENTPLUGINS_CLAUDE_VERSION"] = "2.1.263 (Claude Code)"
        command = [str(tests), "-test.v", "-test.timeout=15m", "-test.run=" + pattern]
        identity["test_command"] = command
        identity["required_tests"] = sorted(required_tests)
        identity["project_components"] = args.project_components
        with (output / "native-tests.log").open("w", encoding="utf-8") as transcript:
            result = subprocess.run(command, cwd=project, env=env, stdout=transcript, stderr=subprocess.STDOUT, timeout=930)
        identity["exit_code"] = result.returncode
        log = (output / "native-tests.log").read_text(encoding="utf-8", errors="replace")
        print(log[-40000:])
        passed = set(re.findall(r"^--- PASS: (\w+)", log, re.M))
        skipped = re.findall(r"^\s*--- SKIP: ([^\s]+)", log, re.M)
        identity["passed_tests"] = sorted(passed)
        identity["skipped_tests"] = skipped
        if result.returncode or skipped or not required_tests.issubset(passed):
            raise RuntimeError("native suite failed, skipped, or omitted a required test; inspect transcript")
        identity["status"] = "passed"
    finally:
        identity["finished_utc"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        # Keep structured evidence and transcripts, never copy client caches,
        # profile databases, source payload binaries, or ephemeral client auth.
        native_passed = identity["status"] == "passed"
        project_artifact_errors = []
        evidence_dir = scratch / "evidence"
        allowed = {".json", ".jsonl", ".log"}
        if evidence_dir.exists():
            for fixture in evidence_dir.iterdir():
                if fixture.name.startswith("uap-opencode-project-work-"):
                    continue
                if fixture.name.startswith("uap-opencode-project-admitted-"):
                    if args.client == "opencode" and args.project_components:
                        error = collect_opencode_project_artifact(fixture, output)
                        if error:
                            project_artifact_errors.append(error)
                    continue
                if not fixture.is_dir():
                    continue
                for path in fixture.iterdir():
                    if path.is_file() and path.suffix in allowed:
                        destination = output / fixture.name / path.name
                        destination.parent.mkdir(parents=True, exist_ok=True)
                        shutil.copyfile(path, destination)
        # An OS-test PASS alone does not qualify the required A/B profile
        # inventory. Admit the exact current-source evidence shape as well.
        if args.client == "claude" and "TestAgentpluginsClaudeNativeSecondaryProfileIsolation" in required_tests:
            matches = list(output.glob("uap-claude-native-evidence-*/claude-secondary-profile-evidence.json"))
            if len(matches) != 1:
                project_artifact_errors.append("missing or ambiguous Claude A/B profile evidence")
            else:
                try:
                    observed = json.loads(matches[0].read_text(encoding="utf-8"))
                    roots = {"profile_A", "profile_B", "state_A", "state_B", "shared_home",
                             "xdg_config", "xdg_data", "xdg_cache", "xdg_state"}
                    checkpoints = {"before_any_native_command", "after_version_probe",
                                   "after_A_native_only_initialization", "after_A_install",
                                   "after_B_install_attempt", "after_A_replay", "after_B_only_remove"}
                    if observed.get("source_commit") != identity["commit"]:
                        raise ValueError("Claude evidence commit does not match HEAD")
                    if observed.get("source_version") != env[prefix + "_VERSION"]:
                        raise ValueError("Claude evidence client version mismatch")
                    if not observed.get("shared_disposable_home") or not observed.get("distinct_config_and_state_roots"):
                        raise ValueError("Claude disposable profile boundary unproved")
                    for step in ("native_only_probe", "profile_A_install", "profile_B_install",
                                 "A_replay", "B_only_remove"):
                        if observed.get("stages", {}).get(step, {}).get("status") != "passed":
                            raise ValueError("Claude A/B stage incomplete: " + step)
                    for stage in checkpoints:
                        for field in ("snapshots", "file_inventories"):
                            if not roots.issubset(observed.get(field, {}).get(stage, {})):
                                raise ValueError("Claude " + field + " incomplete at " + stage)
                        if stage != "before_any_native_command" and not roots.issubset(observed.get("file_changes", {}).get(stage, {})):
                            raise ValueError("Claude per-file delta incomplete at " + stage)
                except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
                    project_artifact_errors.append("Claude A/B evidence admission failed: " + str(exc))
        if project_artifact_errors:
            identity["status"] = "failed"
            identity["project_artifact_admission_errors"] = project_artifact_errors
        identity["artifact_sha256"] = {p.relative_to(output).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest() for p in output.rglob("*") if p.is_file()}
        (output / "runner-evidence.json").write_text(json.dumps(identity, indent=2) + "\n", encoding="utf-8")
        if native_passed and project_artifact_errors:
            raise RuntimeError("native artifact admission failed; bounded failure evidence retained")


if __name__ == "__main__":
    main()
