#!/usr/bin/env python3
"""Drive the ordinary signed Context7 Directory install in the native fixture."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import signal
import stat
import sys
import time
from types import SimpleNamespace

from harness import Screen, check, clean
from native_skills import (LIMIT, NativeSession, choose_targets, failure_screen,
                           hashes, key, preserve, screen, wait_screen)


PLUGIN = "context7"
TARGETS = ("claude", "codex")
LABELS = {"claude": "Claude Code", "codex": "OpenAI Codex"}
QUESTION = "Apply this plan?"
ACK = re.compile(rb"(?:^|[\r\n])Changes confirmed\.\r?\n")
HEADING = "Installation progress"
ROW = re.compile(r"(.+?)\s+([·●✓!×⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏]) ([^\r\n]+)")
ACTIVE = set("●⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
COMPLETED = {("✓", "installed"), ("!", "prepared"), ("!", "verify in agent"),
             ("!", "sign-in required")}
RESULT = re.compile(r"(?:^|[\r\n])Install ([^\r\n]+?) for ([^\r\n:]+): ([^\s]+)[^\r\n]*(?=[\r\n]|$)")


def arguments(installer):
    # The Directory card's saved add path: selection and consent are keyboard input.
    return [str(installer), "add", PLUGIN]


def protected_state(root, env):
    codex, claude, state = (Path(env[name]) for name in
                            ("CODEX_HOME", "CLAUDE_CONFIG_DIR", "AGENTPLUGINS_HOME"))
    for path in (codex, claude, state):
        check(path.is_absolute() and path == path.resolve(strict=True) and path.is_relative_to(root),
              "native plugin profile escaped the selected fixture")
    config = codex / "config.toml"
    check(stat.S_ISREG(config.lstat().st_mode), "Codex fixture config is not a regular file")
    absent = [state / name for name in ("state-v2.json", "uap.toml", "uap.lock")]
    for path in absent:
        check(not os.path.lexists(path), "Directory intent or installation exists before confirmation: " + str(path))
    return {"native_profiles": {str(path): hashes(path) for path in (codex, claude)},
            "codex_config_sha256": hashlib.sha256(config.read_bytes()).hexdigest(),
            "absent": [str(path) for path in absent]}


def review_visible(view):
    targets = re.findall(r"(?m)^\s*│\s*Target: ([a-z0-9-]+)\s*│\s*$", view)
    if sorted(targets) != list(TARGETS):
        return False
    cards = re.findall(r"(?ms)╭─+╮\n(.*?)\n╰─+╯", view)
    if len(cards) != len(TARGETS):
        return False
    for target in TARGETS:
        matching = [card for card in cards if re.search(
            rf"(?m)^\s*│\s*Target: {target}\s*│\s*$", card)]
        if len(matching) != 1:
            return False
        card = matching[0]
        if not re.search(rf"(?m)^\s*│\s*{re.escape(LABELS[target])}\s+! REVIEW\s*│\s*$", card):
            return False
        if not all(marker in card for marker in (
                "1 Skill · 1 MCP server", "Skill: context7-mcp", "MCP server: context7",
                "Connects to: https://mcp.context7.com/mcp/oauth")):
            return False
    return ("Source github.com/upstash/context7/plugins/agent-plugins/context7" in view
            and "Commit 769c6cd22c3d" in view
            and "Installation may approve the selected Claude Code MCP servers: context7" in view
            and "Authentication requirements are not verified" in view
            and re.search(r"Apply this plan\?\s+✓ Yes\s+No", view) is not None
            and "enter submit" in view)


def review(session):
    view = wait_screen(session, "plugin-review", review_visible)
    check(ACK.search(bytes(session.raw)) is None, "Directory changes acknowledged before confirmation")
    return view


def wait_progress(session, after):
    check(0 <= after <= len(session.raw), "invalid plugin confirmation offset")
    deadline = time.monotonic() + session.timeout
    rendered = Screen(session.screen.rows, session.screen.cols)
    offset, rendered_to, rows = after, 0, {}
    labels = set(LABELS.values())
    drained, acknowledged, heading = False, False, False
    while drained or time.monotonic() < deadline:
        received = drained or session.pump(0.1)
        drained = False
        check(len(session.raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
        raw = bytes(session.raw)
        acknowledgments = list(ACK.finditer(raw, after))
        check(len(acknowledgments) <= 1, "duplicate Directory confirmation acknowledgment")
        acknowledgment = acknowledgments[0] if acknowledgments else None
        # Parse complete rows in byte order even when a read also contains the
        # final native outcomes. Cursor-up starts a new board, not a new agent.
        while (end := raw.find(b"\n", offset)) >= 0:
            end += 1
            rendered.feed(raw[rendered_to:end].replace(b"\x1bM", b"\x1b[1A"))
            chunk = raw[offset:end]
            offset = rendered_to = end
            if b"\x1b[2A" in chunk:
                rows.clear()
            line = clean(chunk).strip()
            if acknowledgment is not None and acknowledgment.end() == end:
                acknowledged = True
                rows.clear()
                session.events.append({"event": "confirmation-accepted", "offset": end})
                continue
            if line == HEADING:
                check(acknowledged and not heading, "plugin progress heading before confirmation or repeated")
                heading = True
                continue
            check(RESULT.search(line) is None, "plugin completed without an observed progress frame")
            row = ROW.fullmatch(line)
            if row is None:
                rows.clear()
                continue
            check(acknowledged, "plugin progress before CLI confirmation acknowledgment")
            check(heading, "plugin progress without fresh installation heading")
            check(row[1] in labels, "progress for an unselected agent")
            if row[1] in rows:
                rows.clear()
            rows[row[1]] = (row[2], row[3], line)
            if set(rows) != labels:
                continue
            check(not all((mark, status) in COMPLETED for mark, status, _ in rows.values()),
                  "plugin completed without an observed progress frame")
            valid = all((mark, status) in COMPLETED or (mark, status) == ("·", "queued")
                        or (mark in ACTIVE and status in ("preparing", "installing"))
                        for mark, status, _ in rows.values())
            active = any(mark in ACTIVE and status in ("preparing", "installing")
                         for mark, status, _ in rows.values())
            view = rendered.snapshot()
            visible = all(value in view for _, _, value in rows.values())
            rows.clear()
            if valid and active and visible:
                latest = session.screen
                try:
                    session.screen = rendered
                    session.frame("plugin-progress")
                    session.events[-1]["offset"] = end
                finally:
                    session.screen = latest
                return end
        if session.process.poll() is not None and not received:
            if time.monotonic() < deadline and session.pump(0):
                drained = True
                continue
            raise AssertionError("public CLI exited before plugin-progress")
    raise AssertionError("timeout waiting for terminal screen: plugin-progress; last rendered screen=" +
                         failure_screen(session))


def completed_rows(raw, after):
    """Require the last complete compact board, not an earlier successful row."""
    check(0 <= after <= len(raw), "invalid plugin completion offset")
    check(len(raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
    check(ACK.search(raw, after) is None, "duplicate Directory confirmation acknowledgment")
    labels = set(LABELS.values())
    rows, final = {}, {}
    for chunk in raw[after:].split(b"\n"):
        if b"\x1b[2A" in chunk:
            check(not rows, "incomplete plugin result frame")
            final.clear()  # A redraw invalidates the previously visible board.
        line = clean(chunk).strip()
        check(line != HEADING and RESULT.search(line) is None, "unexpected repeated or legacy plugin result")
        row = ROW.fullmatch(line)
        if row is None:
            check(not rows, "incomplete plugin result frame")
            continue
        check(row[1] in labels and row[1] not in rows, "unexpected or duplicate plugin result target")
        rows[row[1]] = (row[2], row[3])
        if set(rows) == labels:
            final, rows = rows, {}
    check(not rows and set(final) == labels and all(value in COMPLETED for value in final.values()),
          "Directory result did not finish both selected agents")
    return {target: final[LABELS[target]][1] for target in TARGETS}


def saved_installation_id(path):
    # The compact UI deliberately omits technical IDs. The new saved state
    # was absent before consent; the Go native lifecycle independently checks
    # its signed source, exact bindings, receipts and real client inventories.
    check(path.is_file() and path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode),
          "saved Directory state must be a contained regular file")
    with path.open("rb") as stream:
        body = stream.read(LIMIT + 1)
    check(len(body) <= LIMIT, "saved Directory state exceeded 1 MiB")
    state = json.loads(body)
    installations = state.get("installations", [])
    check(len(installations) == 1 and installations[0].get("declared_name") == PLUGIN
          and installations[0].get("origin_mode") == "directory", "saved Directory identity missing or ambiguous")
    identity = installations[0].get("installation_id")
    check(isinstance(identity, str) and re.fullmatch(r"[^/\s]+", identity) is not None,
          "invalid saved Directory installation identity")
    return identity


def completed_result(raw, after, state_path):
    outcomes = completed_rows(raw, after)
    text = clean(raw[after:])
    return {"installation_id": saved_installation_id(state_path), "identity_source": "state-v2.json",
            "terminal_outcomes": outcomes,
            "manual_or_next_actions": [line.strip() for line in text.splitlines()
                                       if line.strip().startswith(("Manual:", "Next:"))]}

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("installer", "root", "project"):
        parser.add_argument("--" + name, required=True)
    args = parser.parse_args()
    check(sys.platform == "linux", "native plugin keyboard proof is Linux only")
    for name, expected in (("AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED", "1"),
                           ("GITHUB_ACTIONS", "true"), ("RUNNER_ENVIRONMENT", "github-hosted")):
        check(os.environ.get(name) == expected, "native plugin keyboard proof requires its hosted opt-in")
    root, project, installer = (Path(value).resolve(strict=True)
                                for value in (args.root, args.project, args.installer))
    check(project.parent == root and installer.is_file(), "inexact native plugin fixture")
    evidence = root / "terminal-plugin-ui"
    evidence.mkdir(mode=0o700)
    baseline = protected_state(root, os.environ)
    argv = arguments(installer)
    report = {"schema_version": 1, "status": "failed", "plugin": PLUGIN, "scope": "user", "argv": argv,
              "selected_targets": list(TARGETS), "confirmations": 0, "phase": "selection",
              "unchanged_before_confirmation": False, "progress_observed": False,
              "installation_completed": False, "model_request": False,
              "authentication_qualified": False, "native_readiness_qualified": False}
    session = NativeSession(argv, SimpleNamespace(project=project, env=dict(os.environ)), evidence,
                            timeout=120, rows=35, cols=120)

    def interrupt(_number, _frame):
        raise KeyboardInterrupt("native plugin keyboard proof interrupted")

    signal.signal(signal.SIGTERM, interrupt)
    signal.signal(signal.SIGINT, interrupt)
    try:
        choose_targets(session)
        report["phase"] = "review"
        review(session)
        check(protected_state(root, os.environ) == baseline,
              "native Directory state changed before confirmation")
        report["preconfirmation"] = baseline
        report["unchanged_before_confirmation"] = True
        confirmed_at = len(session.raw)
        key(session, b"\r")  # The reviewed rich plan explicitly selects Yes.
        report["confirmations"], report["phase"] = 1, "install"
        progress_at = wait_progress(session, confirmed_at)
        report["progress_observed"] = True
        session.finish(0)
        state_path = Path(os.environ["AGENTPLUGINS_HOME"]) / "state-v2.json"
        report["result"] = completed_result(session.raw, progress_at, state_path)
        screen(session)
        session.frame("plugin-complete")
        report["installation_completed"], report["phase"] = True, "complete"
    except BaseException as error:
        report["error"] = str(error)
        raise
    finally:
        closed = False
        try:
            session.close()
            check(session.owner.returncode == 0, "terminal owner did not exit successfully")
            closed = True
        except BaseException as error:
            report["closure_error"] = repr(error)[:512]
            report["status"] = "failed"
            raise
        finally:
            if closed and report["installation_completed"] and "error" not in report:
                report["status"] = "passed"
            preserve(session, report, root, evidence, closed=closed, name="plugin")
    check(report["status"] == "passed" and report["closure_verified"],
          "native plugin keyboard evidence failed or terminal was not restored and closed")


if __name__ == "__main__":
    main()
