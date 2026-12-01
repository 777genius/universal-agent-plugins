#!/usr/bin/env python3
"""Drive one ordinary Skills keyboard install with the hosted native clients."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import signal
import stat
import sys
import time
from types import SimpleNamespace

from harness import Session, Screen, check, clean, hashes as directory_hashes


SKILLS = ("docx", "frontend-design")
TARGETS = ("claude", "codex")
TARGET_LABELS = {"claude": "Claude Code", "codex": "OpenAI Codex"}
LIMIT = 1 << 20
CONFIRMED = "Skills installation confirmed."


def hashes(root):
    # The root itself is authority too; rglob on a root symlink follows it.
    try:
        info = root.lstat()
    except FileNotFoundError:
        return {".": "absent"}
    if stat.S_ISLNK(info.st_mode):
        return {".": "link:" + os.readlink(root)}
    check(stat.S_ISDIR(info.st_mode), "native Skill root is not a directory: " + str(root))
    return {".": "directory", **directory_hashes(root)}


class NativeSession(Session):
    def rpc(self, **request):
        # A pending interrupt must not split one status response and make close
        # consume its unread suffix. Go still owns the bounded hard escalation.
        before = signal.pthread_sigmask(signal.SIG_BLOCK, {signal.SIGINT, signal.SIGTERM})
        try:
            return super().rpc(**request)
        finally:
            signal.pthread_sigmask(signal.SIG_SETMASK, before)


def arguments(installer, project, source):
    return [str(installer), "skills", "add", source, "--no-ui", "--scope", "project",
            "--project-root", str(project)]


def compact(text):
    # Review boxes and physical wrapping are presentation, not path authority.
    return re.sub(r"[\s│┃╭╮╰╯┌┐└┘─━]", "", text)


def screen(session):
    check(len(session.raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
    # Same evidence-renderer normalization as selection_matrix.Keyboard; the
    # actual PTY bytes and input remain untouched.
    rendered = Screen(session.screen.rows, session.screen.cols)
    rendered.feed(bytes(session.raw).replace(b"\x1bM", b"\x1b[1A"))
    session.screen = rendered
    return rendered.snapshot()


def failure_screen(session):
    view = screen(session)
    paths = [(str(session.fixture.project), "<project>"),
             (str(session.fixture.project.parent), "<fixture>")]
    paths += [(session.fixture.env.get(key, ""), "<home>") for key in ("HOME", "USERPROFILE")]
    for path, label in sorted(paths, key=lambda item: len(item[0]), reverse=True):
        if len(path) <= 1:
            continue
        # A physical terminal wrap may split the known private prefix.
        pattern = r"(?:\n[ \t│┃]*)?".join(re.escape(char) for char in path)
        view = re.sub(pattern, label, view)
    return repr(view[-8192:])


def wait_screen(session, label, predicate):
    deadline = time.monotonic() + session.timeout
    while time.monotonic() < deadline:
        session.pump(0.1)
        view = screen(session)
        if predicate(view):
            session.frame(label)
            return view
        check(session.process.poll() is None, "public CLI exited before " + label)
    raise AssertionError("timeout waiting for terminal screen: " + label +
                         "; last rendered screen=" + failure_screen(session))


def wait_install_progress(session, after, targets=TARGETS):
    labels = {TARGET_LABELS[target] for target in targets}
    check(bool(labels), "progress requires selected targets")
    # groupProgressBoard writes one newline-terminated row per selected agent.
    # Inspect those boundaries in byte order, even when several frames and the
    # final result arrive in one PTY read. The CLI acknowledgment, not when a
    # read happened, separates confirmation from previously queued output.
    check(0 <= after <= len(session.raw), "invalid confirmation transcript offset")
    rendered = Screen(session.screen.rows, session.screen.cols)
    offset, rendered_to, rows = after, 0, {}
    deadline = time.monotonic() + session.timeout
    drained = False
    acknowledged = False
    while drained or time.monotonic() < deadline:
        received = drained or session.pump(0.1)
        drained = False
        check(len(session.raw) <= LIMIT, "terminal transcript exceeded 1 MiB")
        raw = bytes(session.raw)
        while (end := raw.find(b"\n", offset)) >= 0:
            end += 1
            rendered.feed(raw[rendered_to:end].replace(b"\x1bM", b"\x1b[1A"))
            chunk = raw[offset:end]
            if f"\x1b[{len(labels)}A".encode() in chunk:  # Start of the next live board.
                rows.clear()
            line = clean(chunk).strip()
            offset = rendered_to = end
            if line == CONFIRMED:
                check(not acknowledged, "duplicate CLI confirmation acknowledgment")
                acknowledged = True
                rows.clear()
                session.events.append({"event": "confirmation-accepted", "offset": end})
                continue
            check("Skills installation verified." not in line,
                  "terminal verified before an observed post-confirmation progress frame")
            row = re.fullmatch(r"(Claude Code|OpenAI Codex)\s+[·●✓!×] [0-2]/2 [^\r\n]+", line)
            if row is None:
                rows.clear()
                continue
            check(acknowledged, "terminal progress before CLI confirmation acknowledgment")
            check(row[1] in labels, "progress for an unselected agent")
            if row[1] in rows:
                rows.clear()
            rows[row[1]] = line
            if set(rows) != labels:
                continue
            active = re.search(r"\b[01]/2 (preparing|installing)\b", "\n".join(rows.values()))
            rows.clear()
            view = rendered.snapshot()
            if active and all(label in view for label in labels) and \
                    re.search(r"\b[01]/2 (preparing|installing)\b", view) is not None and \
                    "Skills installation verified." not in view:
                latest = session.screen
                try:
                    session.screen = rendered
                    session.frame("install-progress")
                    session.events[-1]["offset"] = end
                finally:
                    session.screen = latest
                return end
        if session.process.poll() is not None and not received:
            # Exit may become visible after the timed read. Consume bytes that
            # were queued before exit without extending this same deadline.
            if time.monotonic() < deadline and session.pump(0):
                # Parse this accepted read before checking the clock again.
                drained = True
                continue
            raise AssertionError("public CLI exited before install-progress")
    raise AssertionError("timeout waiting for terminal screen: install-progress")


def key(session, value):
    session.events.append({"event": "raw-key", "hex": value.hex(), "offset": len(session.raw)})
    session.send(value)


def skill_rows(view):
    return re.findall(r"\[([• ])\]\s+\d+\.\s+([^\n]+)", view)


def target_rows(view):
    return re.findall(r"\[([• ])\][^\n]*?\(([a-z0-9-]+)\)", view)


def choose_skills(session):
    wait_screen(session, "skill-menu", lambda v: "Choose Skills to install" in v and "enter submit" in v)
    previous = ""
    for name in SKILLS:
        query = "skills/" + name
        key(session, b"/" + b"\x7f" * len(previous) + query.encode() + b"\r")
        expected = name + " · " + query
        wait_screen(session, "filter-" + name,
                    lambda v: skill_rows(v) == [(" ", expected)] and "enter submit" in v)
        key(session, b" ")
        wait_screen(session, "selected-" + name, lambda v: skill_rows(v) == [("•", expected)])
        previous = query
    key(session, b"\r")


def choose_targets(session, selected=TARGETS):
    check(bool(selected) and set(selected) <= set(TARGETS), "invalid native selection")
    view = wait_screen(session, "target-menu",
                       lambda v: "Choose targets" in v and "enter submit" in v and len(target_rows(v)) == 2)
    rows = target_rows(view)
    check(sorted(rows) == [("•", target) for target in TARGETS], "unexpected native target defaults")
    # Prove the detected choices exactly; unavailable agents must not be selectable.
    expected = list(rows)
    for index, (_, target) in enumerate(rows):
        key(session, b" ")
        expected[index] = (" ", target)
        wait_screen(session, target + "-off", lambda v: target_rows(v) == expected)
        if target in selected:
            key(session, b" ")
            expected[index] = ("•", target)
            wait_screen(session, target + "-on", lambda v: target_rows(v) == expected)
        if index + 1 < len(rows):
            key(session, b"\x1b[B")
    check({target for mark, target in expected if mark == "•"} == set(selected),
          "wrong final keyboard target selection")
    key(session, b"\r")
    return sorted(target for _, target in rows)


def mixed_custody_path(root, relative):
    check(isinstance(relative, str) and relative and '\\' not in relative and ':' not in relative,
          "invalid mixed-state custody path")
    parts = PurePosixPath(relative)
    check(not parts.is_absolute() and '..' not in parts.parts and parts.as_posix() == relative
          and relative != '.', "invalid mixed-state custody path")
    path = root / relative
    check(path.resolve(strict=False) == path, "redirected mixed-state custody path: " + relative)
    return path


def mixed_custody_before_confirmation(root):
    baseline = json.loads((root / "native-project-mixed-custody.json").read_text(encoding="utf-8"))
    files, absent = baseline.get("foreign_files"), baseline.get("absent_paths")
    check(isinstance(files, dict) and files and isinstance(absent, list) and absent,
          "missing mixed-state custody baseline")
    check(all(isinstance(value, str) for value in absent) and len(set(absent)) == len(absent),
          "invalid absent-client custody baseline")
    for relative, expected in files.items():
        path = mixed_custody_path(root, relative)
        check(isinstance(expected, str) and re.fullmatch(r"[0-9a-f]{64}", expected) is not None,
              "invalid foreign file digest")
        check(stat.S_ISREG(path.lstat().st_mode), "foreign fixture is not a regular file: " + relative)
        with path.open("rb") as stream:
            body = stream.read(LIMIT + 1)
        check(len(body) <= LIMIT and hashlib.sha256(body).hexdigest() == expected,
              "foreign file changed before consent: " + relative)
    for relative in absent:
        path = mixed_custody_path(root, relative)
        try:
            path.lstat()
        except FileNotFoundError:
            continue
        raise AssertionError("absent client was modified before consent: " + relative)
    return {"foreign_files_verified": len(files), "absent_paths_verified": len(absent)}


def unchanged_before_confirmation(root, project, env, before, foreign_codex=False):
    baseline = json.loads((root / "native-project-baseline.json").read_text(encoding="utf-8"))
    profile_path = Path(env["CLAUDE_CONFIG_DIR"]) / ".claude.json"
    profile_info = profile_path.lstat()
    check(stat.S_ISREG(profile_info.st_mode), "Claude native profile is not an ordinary file")
    profile_bytes = profile_path.read_bytes()
    check(0 < len(profile_bytes) <= LIMIT, "Claude native profile exceeded evidence bound")
    profile = json.loads(profile_bytes.decode("utf-8"))
    projects = profile["projects"]
    selected_key = project.as_posix()
    selected_present = selected_key in projects
    selected_record = projects.get(selected_key)
    check(not selected_present or isinstance(selected_record, dict),
          "selected Claude trust record is malformed")
    if selected_record is not None and "hasTrustDialogAccepted" in selected_record:
        check(type(selected_record["hasTrustDialogAccepted"]) is bool,
              "selected Claude trust flag is malformed")
    check((selected_record or {}).get("hasTrustDialogAccepted") is not True,
          "selected Claude project was trusted before confirmation")
    check(projects[Path(baseline["other_project"]).as_posix()] == baseline["foreign_trust"],
          "foreign Claude trust changed before confirmation")
    settings_path = project / ".claude/settings.json"
    check(stat.S_ISREG(settings_path.lstat().st_mode), "Claude project settings are not an ordinary file")
    settings_bytes = settings_path.read_bytes()
    check(0 < len(settings_bytes) <= LIMIT, "Claude project settings exceeded evidence bound")
    settings = json.loads(settings_bytes.decode("utf-8"))
    check(settings == {"enabledPlugins": {"foreign-project-fixture@skills-dir": False}},
          "Claude project settings changed before confirmation")
    config = (Path(env["CODEX_HOME"]) / "config.toml").read_bytes().decode("utf-8")
    check(config == baseline["codex_config"], "Codex config changed before confirmation")
    for directory, expected in before.items():
        check(hashes(Path(directory)) == expected, "native Skill directory changed before confirmation: " + directory)
    absent = [project / "uap.toml", project / "uap.lock", project / ".uap/state-v2.json"]
    absent += [project / ".agents/skills" / name for name in SKILLS
               if not (foreign_codex and name == "docx")]
    if foreign_codex:
        foreign = project / ".agents/skills/docx/SKILL.md"
        check(stat.S_ISREG(foreign.lstat().st_mode) and not foreign.parent.is_symlink(),
              "mixed-state fixture lacks the real external Skill")
    for path in absent:
        check(not os.path.lexists(path), "selected installation changed before confirmation: " + str(path))
    observed = {"absent": [str(path) for path in absent],
                "codex_config_sha256": hashlib.sha256(config.encode()).hexdigest(),
                "claude_profile_sha256": hashlib.sha256(profile_bytes).hexdigest(),
                "selected_claude_trust": False, "foreign_claude_trust_unchanged": True,
                "selected_claude_record": {"present": selected_present, "value": selected_record},
                "claude_project_settings_sha256": hashlib.sha256(settings_bytes).hexdigest(),
                "claude_project_settings_unchanged": True, "native_skill_directories": before}
    if foreign_codex:
        observed["mixed_custody"] = mixed_custody_before_confirmation(root)
    return observed


def require_unchanged_snapshot(before, after):
    # JSON canonicalization distinguishes booleans from numbers, including nested values.
    check(json.dumps(before, sort_keys=True, allow_nan=False) ==
          json.dumps(after, sort_keys=True, allow_nan=False),
          "selected authority changed before confirmation or after decline")


def confirm_review(session, project, targets=TARGETS):
    view = wait_screen(session, "review-summary", lambda v: "Install these Skills?" in v and "d show paths" in v)
    check(f"2Skills·{len(targets)}agents·{2 * len(targets)}bindings" in compact(view),
          "review lost the selected binding count")
    for name in SKILLS:
        check("install" + name in compact(view), "review omitted selected Skill " + name)
    key(session, b"\x1b[F")  # End: read the persistence warning at the end of the summary.
    warning = 'Installation may trust the selected project "' + str(project) + '" in Claude Code.'
    wait_screen(session, "review-consent", lambda v: compact(warning) in compact(v) and
                "Thispreferenceremainsafterremoval." in compact(v))
    key(session, b"d")
    destination = r"\(" + re.escape(compact(str(project))) + r"(?:/|\))"
    wait_screen(session, "review-paths", lambda v: "d hide paths" in v and
                re.search(destination, compact(v)) is not None)


def verified_result(raw, targets=TARGETS):
    text = clean(raw)
    marker = "Skills installation succeeded"
    check(marker in text, "terminal installation did not succeed")
    result = text[text.rfind(marker):]
    check("Skills installation verified." in result, "terminal installation did not report native readiness")
    for target, label in TARGET_LABELS.items():
        check((label in result) == (target in targets), "terminal result has wrong agent: " + label)
    for name in SKILLS:
        check(len(re.findall(r"(?m)^\s*✓ " + re.escape(name) + r" — installed\s*$", result)) == len(targets),
              "terminal result did not install every selected copy of " + name)
    for refused in ("setup required", "not verified", "Next steps:", "sign-in required"):
        check(refused not in result, "terminal result still requires action: " + refused)


def verified_decline(raw):
    text = clean(raw)
    canceled = "Installation canceled. No changes applied."
    # Rich terminals erase the final frame after a carriage return without
    # emitting a newline; ANSI stripping leaves that physical boundary intact.
    check(sum(line.strip() == canceled for line in text.splitlines()) == 1,
          "terminal did not explicitly decline installation")
    for marker in (CONFIRMED, "Installing selected Skills", "Skills installation succeeded",
                   "Skills installation verified."):
        check(marker not in text, "declined review reported installation: " + marker)
    check(re.search(r"(?m)^\s*(Claude Code|OpenAI Codex)\s+[·●✓!×]\s+[0-2]/2\s+[^\r\n]+", text) is None,
          "declined review reported installation progress")


def preserve(session, report, root, evidence, *, closed, name="skills"):
    # The native collector copies top-level JSON/log files only. Keep the
    # actual transcript and rendered frames there, including on failure.
    raw = bytes(session.raw)
    report["transcript"] = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(),
                            "truncated": len(raw) > LIMIT}
    (root / f"native-terminal-{name}.log").write_bytes(raw[-LIMIT:])
    events = {}
    try:
        events = json.loads((evidence / "events.json").read_text())
        check(isinstance(events, dict), "terminal events are not an object")
    except (OSError, ValueError, AssertionError) as error:
        report["terminal_evidence_error"] = repr(error)[:512]
        events = {}
    report["terminal"] = events
    restoration = events.get("restoration")
    report["closure_verified"] = (
        closed and type(events.get("exit")) is int and events["exit"] == 0
        and events.get("forced_cleanup") is False and isinstance(restoration, dict)
        and all(restoration.get(key) is True for key in
                ("termios_equal", "cursor_restored", "next_line_read", "echo")))
    if not report["closure_verified"] or len(raw) > LIMIT:
        report["status"] = "failed"
    report["frames"] = []
    for path in sorted(evidence.glob("*.frame.txt")):
        frame = {"name": path.stem}
        for kind, source in (("text", path), ("svg", path.with_suffix(".svg"))):
            try:
                frame[kind] = source.read_text()
            except (OSError, UnicodeError) as error:
                frame[kind + "_error"] = repr(error)[:512]
                report["status"] = "failed"
        report["frames"].append(frame)
    body = json.dumps(report, indent=2) + "\n"
    if len(body.encode()) > LIMIT:
        # Large frames or events must not replace the original failure with a
        # serialization error and leave no machine-readable evidence at all.
        summary = {key: report[key] for key in (
            "schema_version", "phase", "error", "closure_error", "terminal_evidence_error",
            "closure_verified", "transcript", "verified_result", "progress_observed",
            "confirmations", "unchanged_before_confirmation") if key in report}
        for key in ("error", "closure_error", "terminal_evidence_error"):
            if key in summary and len(summary[key]) > 16384:
                summary[key + "_truncated"] = True
                summary[key + "_sha256"] = hashlib.sha256(summary[key].encode()).hexdigest()
                summary[key] = summary[key][:16384]
        summary.update(status="failed", frames=[], structured_evidence_truncated=True,
                       structured_evidence_bytes=len(body.encode()),
                       structured_evidence_sha256=hashlib.sha256(body.encode()).hexdigest(),
                       evidence_error="terminal structured evidence exceeded 1 MiB")
        summary["terminal"] = {
            "exit": events.get("exit") if type(events.get("exit")) is int else None,
            "forced_cleanup": events.get("forced_cleanup") if type(events.get("forced_cleanup")) is bool else None,
            "restoration": {key: restoration.get(key) is True for key in
                            ("termios_equal", "cursor_restored", "next_line_read", "echo")}
                           if isinstance(restoration, dict) else None}
        report.clear()
        report.update(summary)
        body = json.dumps(report, indent=2) + "\n"
    check(len(body.encode()) <= LIMIT, "terminal structured evidence exceeded 1 MiB")
    (root / f"native-terminal-{name}.json").write_text(body)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("installer", "root", "project", "source"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--mixed-foreign-codex", action="store_true")
    args = parser.parse_args()
    check(sys.platform in ("linux", "darwin"), "native Skills keyboard proof requires a Unix PTY")
    for name, expected in (("AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED", "1"),
                           ("GITHUB_ACTIONS", "true"), ("RUNNER_ENVIRONMENT", "github-hosted")):
        check(os.environ.get(name) == expected, "native Skills keyboard proof requires its hosted opt-in")
    root, project, installer = (Path(value).resolve(strict=True) for value in (args.root, args.project, args.installer))
    check(project.parent == root and installer.is_file(), "inexact native Skills fixture")
    mixed = getattr(args, "mixed_foreign_codex", False)
    if mixed:
        run_journey(root, project, installer, args.source, mixed, decline=True)
    run_journey(root, project, installer, args.source, mixed)


def run_journey(root, project, installer, source, mixed, *, decline=False):
    selected = ("claude",) if mixed else TARGETS
    name = "skills-decline" if decline else "skills"
    evidence = root / ("terminal-ui-decline" if decline else "terminal-ui")
    evidence.mkdir(mode=0o700)
    argv = arguments(installer, project, source)
    report = {"schema_version": 1, "status": "failed", "argv": argv, "source": source,
              "selected_skills": list(SKILLS), "selected_targets": list(selected), "confirmations": 0,
              "unchanged_before_confirmation": False, "progress_observed": False,
              "verified_result": False, "decline_verified": False, "phase": "selection"}
    before = {str(project / directory): hashes(project / directory)
              for directory in (".agents/skills", ".claude/skills")}
    report["pre_session"] = unchanged_before_confirmation(root, project, os.environ, before,
                                                          foreign_codex=mixed)
    session = NativeSession(argv, SimpleNamespace(project=project, env=dict(os.environ)), evidence,
                      timeout=120, rows=35, cols=120)

    def interrupt(_number, _frame):
        raise KeyboardInterrupt("native Skills keyboard proof interrupted")

    signal.signal(signal.SIGTERM, interrupt)
    signal.signal(signal.SIGINT, interrupt)
    try:
        choose_skills(session)
        report["detected_targets"] = choose_targets(session, selected)
        report["phase"] = "review"
        confirm_review(session, project, selected)
        report["preconfirmation"] = unchanged_before_confirmation(root, project, os.environ, before,
                                                               foreign_codex=mixed)
        require_unchanged_snapshot(report["pre_session"], report["preconfirmation"])
        report["unchanged_before_confirmation"] = True
        if decline:
            # The rich confirmation starts at Yes; Space toggles to No.
            # Require the public CLI's explicit cancellation and restored PTY,
            # then compare the original authority again before any new session.
            key(session, b" ")
            key(session, b"\r")
            session.finish(0)
            verified_decline(session.raw)
            report["postdecline"] = unchanged_before_confirmation(
                root, project, os.environ, before, foreign_codex=mixed)
            require_unchanged_snapshot(report["pre_session"], report["postdecline"])
            screen(session)
            session.frame("verified-decline")
            report["decline_verified"], report["phase"] = True, "declined"
        else:
            confirmed_at = len(session.raw)
            key(session, b"\r")
            report["confirmations"], report["phase"] = 1, "install"
            progress_at = wait_install_progress(session, confirmed_at, selected)
            report["progress_observed"] = True
            session.wait(r"Skills installation verified\.", "complete", after=progress_at)
            session.finish(0)
            verified_result(session.raw, selected)
            if mixed:
                check(hashes(project / ".agents/skills") == before[str(project / ".agents/skills")],
                      "unselected foreign Codex Skill tree changed during Claude installation")
            screen(session)
            session.frame("verified-result")
            report["verified_result"], report["phase"] = True, "complete"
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
            verified = report["decline_verified"] if decline else report["verified_result"]
            if closed and verified and "error" not in report:
                report["status"] = "passed"
            preserve(session, report, root, evidence, closed=closed, name=name)
    check(report["status"] == "passed" and report["closure_verified"],
          "native Skills keyboard evidence failed or terminal was not restored and closed")


if __name__ == "__main__":
    main()
