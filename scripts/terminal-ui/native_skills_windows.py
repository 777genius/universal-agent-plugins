#!/usr/bin/env python3
"""Mixed-state native Windows keyboard proof using the existing private ConPTY."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
from types import SimpleNamespace

from harness import check, clean
from native_skills import (LIMIT, SKILLS, TARGETS, TARGET_LABELS, CONFIRMED,
                           arguments, compact, hashes, unchanged_before_confirmation,
                           require_unchanged_snapshot, verified_decline, verified_result)
from skills_matrix import WindowsSession
from windows_conpty import finish_console


class NativeWindowsSession(WindowsSession):
    def close(self):
        # The real-client fixture has its own durable-state oracle; do not
        # fabricate the synthetic matrix's fixture.mutations() observations.
        finish_console(self.terminal, self.status_path, self.evidence)
        check(not self.terminal.forced, "forced native cleanup cannot qualify a case")


def visible(raw):
    # ConPTY can encode a space as cursor-forward; preserve semantic spacing
    # for the plain catalog and review without modifying the retained raw bytes.
    check(len(raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
    # The existing 100-column console repeats its last cell after a wrapped
    # line (CRLF + absolute cursor position). Collapse only that observed
    # repaint, not ordinary newlines or arbitrary cursor movement.
    wrapped = re.sub(rb"([ -~])\r\n\x1b\[\d+;100H\1", rb"\1", bytes(raw))
    return clean(re.sub(rb"\x1b\[[0-9]*C", b" ", wrapped))


def skill_number(text, name, selected):
    matches = re.findall(r"(?m)^\s*(\d+)\.\s*\[([ x])\]\s*" + re.escape(name)
                         + r"\s*\(skills/" + re.escape(name) + r"\)\s*$", text)
    check(len(matches) == 1 and matches[0][1] == ("x" if selected else " "),
          "missing or ambiguous exact catalog Skill: " + name)
    return matches[0][0]


def target_numbers(text):
    # Plain target labels also carry "(project) - <display path>" annotations.
    numbered = re.findall(r"(?m)^[ \t]*\d+\.[ \t]*\[", text)
    rows = re.findall(r"(?m)^[ \t]*(\d+)\.[ \t]*\[([ *])\][ \t]*([^\r\n]+?)[ \t]*"
                      r"\(([a-z0-9_-]+)\)(?=[ \t]*(?:\(|-|[\r\n]|$))", text)
    check(len(numbered) == len(rows) == len(TARGETS) and {row[3] for row in rows} == set(TARGETS)
          and len({row[0] for row in rows}) == len(rows),
          "plain selector offered missing, duplicate or unrelated agents")
    check(all(mark == "*" and label == TARGET_LABELS[target]
              for _, mark, label, target in rows), "unexpected native default selections")
    return {target: number for number, _, _, target in rows}


def verify_review(text, project):
    body = compact(text).replace("\\", "/")
    prefix = compact(project.as_posix())
    check(body.count("→") == len(SKILLS), "review contains unexpected or missing bindings")
    bindings = {}
    for skill in SKILLS:
        # The pinned anthropics/skills source uses generated physical names,
        # not the logical Skill name. The random installation suffix is joined
        # to the actual owned receipt by the Go lifecycle after confirmation.
        source_key = f"github-skill:anthropics/skills:{skill}:skills/{skill}"
        declared = "skill-" + hashlib.sha256(source_key.encode()).hexdigest()[:56]
        physical_prefix = declared[:51].rstrip(".-") + "-"
        path = prefix + "/.claude/skills/" + physical_prefix
        pattern = re.escape("install" + skill + "→ClaudeCode(") + "(" + re.escape(path) + r"[0-9a-f]{12})\)"
        matches = re.findall(pattern, body)
        check(len(matches) == 1,
              "review omitted or duplicated the exact selected project binding: " + skill)
        bindings[skill] = matches[0]
        check("install" + skill + "→OpenAICodex(" not in body,
              "review includes an unselected foreign target")
    trust_prefix = "Warning: Installation may trust the selected project "
    trust_suffix = " in Claude Code. This preference remains after removal."
    warnings = [line.strip() for line in text.splitlines() if line.lstrip().startswith(trust_prefix)]
    check(len(warnings) == 1 and warnings[0].endswith(trust_suffix),
          "review omitted or duplicated the persistent project trust warning")
    # Go formats the selected path with %q; decode its escaped Windows path
    # before checking identity, without compacting whitespace inside the path.
    try:
        warned_project = json.loads(warnings[0][len(trust_prefix):-len(trust_suffix)])
    except ValueError as error:
        raise AssertionError("review trust warning has an invalid quoted project path") from error
    check(warned_project == str(project), "review trust warning refers to another project")
    return bindings


TARGET_PROMPT = r"(?m)^>[ \t]*$"


def read_after(session, marker, after=0):
    session.wait(marker, "plain-menu", after=after)
    with session.terminal.output_changed:
        return visible(session.raw[after:])


def send_and_read(session, keys, marker):
    with session.terminal.output_changed:
        offset = len(session.raw)
    session.send(keys)
    return read_after(session, marker, offset)


def select_and_review(session, project):
    menu = r"Select:"
    read_after(session, menu)
    for skill in SKILLS:
        filtered = send_and_read(session, ("/skills/" + skill + "\n").encode(), menu)
        number = skill_number(filtered, skill, False)
        selected = send_and_read(session, (number + "\n").encode(), menu)
        skill_number(selected, skill, True)
    basket = send_and_read(session, b"selected\n", menu)
    for skill in SKILLS:
        skill_number(basket, skill, True)
    check("2 selected" in basket, "basket lost a selected Skill")
    offered = send_and_read(session, b"done\n", TARGET_PROMPT)
    check("Choose one or more by number or id, comma-separated [Enter keeps defaults]:" in offered
          and "Use all/none, or q to cancel." in offered, "wrong native target prompt")
    targets = target_numbers(offered)
    review = send_and_read(session, (targets["claude"] + "\n").encode(),
                           r"Install\s*these\s*Skills\?\s*\[Y/n\]")
    return sorted(targets), verify_review(review, project)


def verify_success(raw):
    text = visible(raw)
    verified_result(text.encode(), ("claude",))
    consent = text.find(CONFIRMED)
    result = text.find("Skills installation succeeded")
    # Plain mode emits per-client activity rows, not the rich progress heading.
    # Keep the consent boundary and require actual activity for both Skills.
    rows = list(re.finditer(r"(?m)^[ \t]*(Claude Code|OpenAI Codex)[ \t]+([·●✓!×])"
                           r"[ \t]+([0-2])/2[ \t]+([^\r\n]+)", text))
    installing = {row[4].strip().removeprefix("installing — ") for row in rows
                  if row[2] == "●" and row[3] != "2" and row[4].strip().startswith("installing — ")}
    headings = list(re.finditer(re.escape("Installing selected Skills"), text))
    check(text.count(CONFIRMED) == 1 and text.count("Skills installation succeeded") == 1
          and 0 <= consent < result
          and all(consent < row.start() < result and row[1] == "Claude Code" for row in rows)
          and all(consent < heading.start() < result for heading in headings)
          and installing == set(SKILLS),
          "plain console lacks ordered explicit consent, activity and final result")


def run_journey(root, project, installer, source, *, decline):
    name = "skills-decline" if decline else "skills"
    evidence = root / ("terminal-ui-decline" if decline else "terminal-ui")
    evidence.mkdir(mode=0o700)
    before = {str(project / directory): hashes(project / directory)
              for directory in (".agents/skills", ".claude/skills")}
    report = dict(schema_version=1, status="failed", surface="native Windows Plain ConPTY",
                  selected_skills=list(SKILLS), selected_targets=["claude"],
                  confirmations=0, unchanged_before_confirmation=False,
                  progress_observed=False, verified_result=False, decline_verified=False,
                  closure_verified=False)
    session = None
    try:
        report["pre_session"] = unchanged_before_confirmation(
            root, project, os.environ, before, foreign_codex=True)
        argv = arguments(installer, project, source) + ["--plain", "--color=never"]
        session = NativeWindowsSession(argv, SimpleNamespace(project=project, env=dict(os.environ)),
                                       evidence, 120)
        try:
            report["detected_targets"], report["review_bindings"] = select_and_review(session, project)
            report["preconfirmation"] = unchanged_before_confirmation(
                root, project, os.environ, before, foreign_codex=True)
            require_unchanged_snapshot(report["pre_session"], report["preconfirmation"])
            report["unchanged_before_confirmation"] = True
            with session.terminal.output_changed:
                offset = len(session.raw)
            session.send(b"n\n" if decline else b"y\n")
            session.finish(0)
        finally:
            session.close()
        report["owner_status"] = json.loads(session.status_path.read_text(encoding="utf-8"))
        report["cleanup"] = json.loads((evidence / "cleanup.json").read_text(encoding="utf-8"))
        check(report["owner_status"].get("phase") == "done"
              and report["owner_status"].get("line_read") is True
              and report["cleanup"].get("forced") is False
              and report["cleanup"].get("reader_error") is None
              and report["cleanup"].get("cleanup_errors") == [],
              "private console closure evidence is incomplete")
        report["closure_verified"] = True
        if decline:
            verified_decline(visible(session.raw[offset:]).encode())
            report["postdecline"] = unchanged_before_confirmation(
                root, project, os.environ, before, foreign_codex=True)
            require_unchanged_snapshot(report["pre_session"], report["postdecline"])
            report["decline_verified"] = True
        else:
            verify_success(session.raw[offset:])
            check(hashes(project / ".agents/skills") == before[str(project / ".agents/skills")],
                  "unselected foreign Codex Skill tree changed")
            report.update(confirmations=1, progress_observed=True, verified_result=True)
        check(len(session.raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
        report["status"] = "passed"
    except BaseException as error:
        report["error"] = repr(error)[:2048]
        raise
    finally:
        raw = bytes(session.raw) if session is not None else b""
        report["transcript"] = dict(bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(),
                                    truncated=len(raw) > LIMIT)
        (root / ("native-terminal-" + name + ".log")).write_bytes(raw[-LIMIT:])
        (root / ("native-terminal-" + name + ".json")).write_text(
            json.dumps(report, indent=2) + "\n", encoding="utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("installer", "root", "project", "source"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--mixed-foreign-codex", required=True, action="store_true")
    args = parser.parse_args()
    check(os.name == "nt", "native Windows keyboard proof requires Windows ConPTY")
    for name, expected in (("AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED", "1"),
                           ("GITHUB_ACTIONS", "true"), ("RUNNER_ENVIRONMENT", "github-hosted")):
        check(os.environ.get(name) == expected, "native Skills keyboard proof requires its hosted opt-in")
    root, project, installer = (Path(value).resolve(strict=True) for value in
                                (args.root, args.project, args.installer))
    check(project.parent == root and installer.is_file(), "inexact native Skills fixture")
    for decline in (True, False):
        run_journey(root, project, installer, args.source, decline=decline)


if __name__ == "__main__":
    main()
