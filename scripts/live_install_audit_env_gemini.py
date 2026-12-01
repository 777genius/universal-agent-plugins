"""Gemini runtime and startup custody contracts (discovered by the legacy suite)."""
from contextlib import contextmanager
from datetime import datetime, timedelta, timezone
import hashlib
import json
import os
from pathlib import Path
import platform
import sys
from tempfile import TemporaryDirectory
import time
import unittest
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class GeminiFixtureClock:
    """Synthetic command/journal UTC clock; filesystem custody stays real."""

    def __init__(self):
        self.value = datetime(2026, 11, 17, 12, 0, 0, tzinfo=timezone.utc)

    def advance(self, milliseconds=1):
        self.value += timedelta(milliseconds=milliseconds)
        return self.value

    def now(self, zone=timezone.utc):
        if zone != timezone.utc:
            raise AssertionError('fixture clock requires UTC')
        return self.advance()


@unittest.skipUnless(sys.platform in ("linux", "darwin"), "Linux/macOS descriptor custody contract")
class GeminiEmptySessionRuntimeContracts(unittest.TestCase):
    VERSION = {"status": "reported", "exit_code": 0, "value": "0.66.0"}

    @contextmanager
    def fixture(self):
        audit = load_audit()
        observer_type = audit.GEMINI_RUNTIME_AUDIT['GeminiRepeatAudit']
        clock = GeminiFixtureClock()
        with TemporaryDirectory() as temporary, patch.dict(
                observer_type.__init__.__globals__, {'_now': clock.now}):
            root = Path(temporary).resolve()
            home, project = root / 'home', root / 'Project'
            profile = home / '.gemini'
            chats = profile / 'tmp/project/chats'
            project.mkdir()
            chats.mkdir(parents=True)
            registry_project = str(project).lower() if sys.platform == 'win32' else str(project)
            (profile / 'projects.json').write_text(json.dumps({'projects': {registry_project: 'project'}}))
            (chats.parent / '.project_root').write_text(registry_project)
            old = chats / 'foreign-session.jsonl'
            old.write_bytes(b'pre-existing conversation must stay byte-for-byte\n')
            (profile / 'foreign-neighbor.txt').write_bytes(b'protected foreign profile file\n')
            (profile / 'foreign-empty').mkdir()
            before = audit.snapshot([profile])
            observer = observer_type(home, project, before, self.VERSION,
                                     profile_snapshot=audit.scoped_snapshot)
            self.assertIsNone(observer.reason)
            case = dict(audit=audit, observer=observer, home=home, project=project,
                        profile=profile, chats=chats, old=old, before=before, clock=clock,
                        phase_started=clock.now())
            try:
                yield case
            finally:
                observer.close()

    def record(self, case, index, transform=None, *, startup=False):
        now = case['clock'].now()
        timestamp = now.isoformat(timespec='milliseconds').replace('+00:00', 'Z')
        value = {'sessionId': 'skills-list-session',
                 'projectHash': hashlib.sha256(str(case['project']).encode()).hexdigest(),
                 'startTime': timestamp, 'lastUpdated': timestamp}
        body = json.dumps(value, separators=(',', ':')).encode() + b'\n'
        if startup:
            records = [json.loads(line) for line in GEMINI_STARTUP_RECORD_FIXTURE.splitlines()]
            records[0] = {**value, 'kind': 'main'}
            records[1]['timestamp'] = timestamp
            records[2]['$set']['lastUpdated'] = timestamp
            text = records[1]['content'][0]['text'].replace(
                'My operating system is: linux', 'My operating system is: ' + sys.platform)
            records[1]['content'][0]['text'] = text.replace(
                '<PINNED_PROJECT_TEMP>', str(case['chats'].parent)).replace(
                '<PINNED_PROJECT>', str(case['project']))
            body = b''.join(json.dumps(record).encode() + b'\n' for record in records)
        if transform:
            body = transform(body)
        name = f"session-{now:%Y-%m-%dT%H-%M}-{index}-skills-l.jsonl"
        path = case['chats'] / name
        path.write_bytes(body)
        return path

    def phase(self, case, label):
        finished = case['clock'].now()
        current = case['audit'].snapshot([case['profile']])
        case['observer'].checkpoint(
            label, current, interval=(case['phase_started'], finished))
        case['phase_started'] = case['clock'].now()
        return current

    def test_metadata_only_checkpoints_receive_their_exact_command_intervals(self):
        with self.fixture() as case:
            validate = case['audit'].GEMINI_RUNTIME_AUDIT['_metadata']
            observed = []
            def capture(body, filename, project_hash, started, finished, diagnostic=None):
                observed.append((started, finished))
                return validate(body, filename, project_hash, started, finished, diagnostic)
            intervals = []
            for index, label in enumerate(
                    ('after-public-repeat-add', 'after-public-repeat-list'), 1):
                started = case['clock'].now()
                self.record(case, index)
                finished = case['clock'].now()
                intervals.append((started, finished))
                after = case['audit'].snapshot([case['profile']])
                with patch.dict(validate.__globals__, {'_metadata': capture}):
                    case['observer'].checkpoint(label, after, interval=(started, finished))
                self.assertIsNone(case['observer'].reason)
            self.assertEqual(observed, intervals)
            self.assertTrue(case['observer'].finish(after))

    def test_metadata_only_phase_boundaries_and_between_phase_records(self):
        validate = load_audit().GEMINI_RUNTIME_AUDIT['_metadata']
        base = datetime(2026, 11, 17, 12, 0, 0, tzinfo=timezone.utc)
        for phase, previous_end, lower, upper in (('add', 10, 20, 30), ('list', 30, 40, 50)):
            started = base + timedelta(milliseconds=lower, microseconds=999)
            finished = base + timedelta(milliseconds=upper, microseconds=999)
            for position, offset, accepted in (
                    ('first-millisecond', lower, True), ('last-millisecond', upper, True),
                    ('between-phases', previous_end + 1, False),
                    ('before', lower - 1, False), ('after', upper + 1, False)):
                with self.subTest(phase=phase, position=position):
                    when = base + timedelta(milliseconds=offset)
                    timestamp = when.isoformat(timespec='milliseconds').replace('+00:00', 'Z')
                    body = json.dumps({'sessionId': 'skills-list-session', 'projectHash': 'a' * 64,
                                       'startTime': timestamp, 'lastUpdated': timestamp}).encode() + b'\n'
                    name = f'session-{when:%Y-%m-%dT%H-%M}-1-skills-l.jsonl'
                    if accepted:
                        validate(body, name, 'a' * 64, started, finished)
                    else:
                        with self.assertRaisesRegex(ValueError, 'outside the repeat interval'):
                            validate(body, name, 'a' * 64, started, finished)

    def test_metadata_only_missing_overlapping_and_future_intervals_refuse(self):
        for mutation in ('missing', 'overlap', 'future'):
            with self.subTest(mutation=mutation), self.fixture() as case:
                now = case['clock'].now()
                interval = (None if mutation == 'missing' else
                    (case['observer'].observed_at - timedelta(milliseconds=1), now)
                    if mutation == 'overlap' else (now, now + timedelta(days=1)))
                case['observer'].checkpoint('after-public-repeat-add', case['before'],
                                            interval=interval)
                self.assertEqual(case['observer'].reason,
                    'Gemini startup command interval is invalid' if mutation == 'missing' else
                    'Gemini startup command intervals overlap or are in the future')
                self.assertFalse(case['observer'].finish(case['before']))
                self.assertEqual(case['observer'].evidence()['phases'], [])

    def test_os_error_reasons_are_redacted_before_failed_case_projection(self):
        facts = {"phase": "after-public-repeat-add", "role": "new-chat",
                 "operation": "record-framing", "bytes": 1234, "lf_count": 3,
                 "final_lf": True, "record_shapes": [
                     "metadata-fields", "user-text-fields", "last-updated-fields"]}
        finite_reason = "Gemini startup environment framing differs"
        for stage in ("constructor", "baseline", "checkpoint", "finish"):
            for kind in ("missing", "custom", "finite"):
                with self.subTest(stage=stage, kind=kind), self.fixture() as case:
                    private_path = str(case["chats"] / "private-secret-session.jsonl")
                    error = (FileNotFoundError(2, "No such file or directory", private_path)
                             if kind == "missing" else OSError("custom filesystem detail " + private_path)
                             if kind == "custom" else ValueError(finite_reason))
                    subject = case["observer"]
                    if stage == "constructor":
                        with patch.object(type(subject), "_guard", side_effect=error):
                            subject = type(subject)(
                                case["home"], case["project"], case["before"], self.VERSION,
                                profile_snapshot=case["audit"].scoped_snapshot)
                    else:
                        subject.failure_facts = dict(facts)
                        with patch.object(subject, "_guard", side_effect=error):
                            interval = (case["phase_started"], case['clock'].now())
                            if stage == "baseline":
                                subject.baseline(case["before"], interval=interval)
                            elif stage == "checkpoint":
                                subject.checkpoint("after-public-repeat-add", case["before"], interval=interval)
                            else:
                                self.assertFalse(subject.finish(case["before"]))
                    try:
                        self.assertFalse(subject.finish(case["before"]))
                        proof = subject.evidence()
                        observed = case["audit"].failed_case_diagnostics(
                            {"gemini_runtime_proof": proof})["gemini_runtime_proof"]
                        self.assertEqual(proof["reason"], finite_reason if kind == "finite" else "os-error")
                        self.assertEqual(observed["reason"], proof["reason"])
                        self.assertEqual(proof["status"], "unqualified")
                        self.assertEqual(observed["status"], "unqualified")
                        self.assertEqual(proof["phases"], [])
                        self.assertEqual(observed["phases"], [])
                        if stage != "constructor":
                            self.assertEqual(proof["failure_facts"], facts)
                            self.assertEqual(observed["failure_facts"],
                                             dict(facts, record_shapes_truncated=False))
                        self.assertNotIn(private_path, json.dumps(observed))
                        self.assertNotIn("private-secret-session", json.dumps(observed))
                    finally:
                        subject.close()
                        self.assertEqual(subject.parents, {})
                        self.assertEqual(subject.leaves, {})

    def test_incomplete_snapshots_refuse_at_every_observation(self):
        markers = (('.gemini/denied-file', 'unreadable'),
                   ('.gemini/denied/.walk-error', 'unreadable'),
                   (r'.gemini\denied\.walk-error', '0' * 64))
        stages = ('admission', 'baseline', 'after-public-repeat-add',
                  'after-public-repeat-list', 'finish')
        for stage in stages:
            for path, digest in markers:
                with self.subTest(stage=stage, path=path), self.fixture() as case:
                    observer = case['observer']
                    if stage in ('after-public-repeat-list', 'finish'):
                        self.phase(case, 'after-public-repeat-add')
                    if stage == 'finish':
                        self.phase(case, 'after-public-repeat-list')
                    snapshot = {**case['audit'].snapshot([case['profile']]), path: digest}
                    if stage == 'admission':
                        observer = case['audit'].GEMINI_RUNTIME_AUDIT['GeminiRepeatAudit'](
                            case['home'], case['project'], snapshot, self.VERSION,
                            profile_snapshot=case['audit'].scoped_snapshot)
                    try:
                        if stage == 'baseline':
                            now = case['clock'].now()
                            observer.baseline(snapshot, interval=(now, now))
                        elif stage.startswith('after-public-'):
                            observer.checkpoint(stage, snapshot,
                                interval=(case['phase_started'], case['clock'].now()))
                        elif stage == 'finish':
                            observer.finish(snapshot)
                        self.assertEqual(observer.reason, 'Gemini runtime snapshot is incomplete')
                        self.assertFalse(observer.finish(snapshot))
                        self.assertEqual(observer.evidence()['status'], 'unqualified')
                    finally:
                        if stage == 'admission':
                            observer.close()

    def test_protected_profile_file_replacement_and_empty_directory_changes_refuse(self):
        for stage in ('baseline', 'after-public-repeat-add', 'after-public-repeat-list', 'finish'):
            for mutation in ('same-byte-file', 'new-empty', 'removed-empty', 'replaced-empty'):
                with self.subTest(stage=stage, mutation=mutation), self.fixture() as case:
                    observer = case['observer']
                    if stage in ('after-public-repeat-list', 'finish'):
                        self.phase(case, 'after-public-repeat-add')
                    if stage == 'finish':
                        self.phase(case, 'after-public-repeat-list')
                    path = case['profile'] / ('foreign-neighbor.txt' if mutation == 'same-byte-file'
                                              else 'foreign-empty')
                    if mutation in ('same-byte-file', 'replaced-empty'):
                        previous = path.lstat()
                        body = path.read_bytes() if mutation == 'same-byte-file' else None
                        path.rename(case['home'].parent / 'held-protected-entry')
                        if body is None:
                            path.mkdir()
                        else:
                            path.write_bytes(body)
                            self.assertEqual(path.read_bytes(), body)
                        self.assertFalse(os.path.samestat(previous, path.lstat()))
                    elif mutation == 'new-empty':
                        (case['profile'] / 'unrelated-empty').mkdir()
                    else:
                        path.rmdir()
                    after = case['audit'].snapshot([case['profile']])
                    # These mutations defeat content-only snapshots by construction.
                    self.assertEqual(after, case['before'])
                    if stage == 'baseline':
                        now = case['clock'].now()
                        observer.baseline(after, interval=(now, now))
                    elif stage == 'finish':
                        self.assertFalse(observer.finish(after))
                    else:
                        self.phase(case, stage)
                    self.assertEqual(observer.reason, 'Gemini protected profile entries changed')
                    self.assertFalse(observer.finish(after))
                    self.assertEqual(observer.evidence()['status'], 'unqualified')

    def test_six_empty_records_keep_raw_changes_and_exact_old_conversation(self):
        with self.fixture() as case:
            for index in range(1, 5):
                self.record(case, index)
            self.phase(case, 'after-public-repeat-add')
            self.assertIsNone(case['observer'].reason)
            for index in (5, 6):
                self.record(case, index, lambda body: body[:-2] + b',"kind":"main"}\n')
            after = self.phase(case, 'after-public-repeat-list')
            self.assertTrue(case['observer'].finish(after))
            self.assertNotEqual(case['before'], after)
            evidence = case['observer'].evidence()
            self.assertEqual(evidence['status'], 'metadata-only-new-records')
            self.assertEqual(evidence['platform'], sys.platform)
            for fd, _ in (*case['observer'].parents.values(), *case['observer'].leaves.values()):
                self.assertFalse(os.get_inheritable(fd))
            self.assertEqual(len(evidence['files']), 6)
            self.assertFalse(evidence['producer_attribution'])
            self.assertFalse(evidence['writer_closure'])
            self.assertEqual(case['old'].read_bytes(), b'pre-existing conversation must stay byte-for-byte\n')

    def test_conversation_foreign_duplicate_partial_and_unbounded_records_refuse(self):
        changes = {
            'message-record': lambda b: b + b'{"type":"user","content":"hello"}\n',
            'messages-field': lambda b: b[:-2] + b',"messages":[]}\n',
            'foreign-session': lambda b: b.replace(b'skills-list-session', b'conversation-session'),
            'foreign-project': lambda b: b.replace(b'"projectHash":"', b'"projectHash":"foreign'),
            'subagent': lambda b: b[:-2] + b',"kind":"subagent"}\n',
            'null-kind': lambda b: b[:-2] + b',"kind":null}\n',
            'nonfinite': lambda b: b[:-2] + b',"tokens":NaN}\n',
            'duplicate': lambda b: b.replace(b'{', b'{"sessionId":"other",', 1),
            'old-time': lambda b: json.dumps({**json.loads(b), 'startTime': '2000-01-01T00:00:00.000Z'}).encode() + b'\n',
            'future-time': lambda b: json.dumps({**json.loads(b), 'lastUpdated': '2099-01-01T00:00:00.000Z'}).encode() + b'\n',
            'partial': lambda b: b[:-1],
            'blank-line': lambda b: b + b'\n',
            'oversized': lambda b: b + b' ' * 4096,
        }
        for name, transform in changes.items():
            with self.subTest(name=name), self.fixture() as case:
                self.record(case, 1, transform)
                after = self.phase(case, 'after-public-repeat-add')
                self.assertFalse(case['observer'].finish(after))
                self.assertEqual(case['observer'].evidence()['status'], 'unqualified')


    def test_failure_facts_keep_multirecord_and_partial_private_payloads_unqualified(self):
        private = b'{"type":"user","content":"private startup context"}\n{"$set":{"private":"value"}}\n'
        for label, transform, count, final in (
                ("partial", lambda body: body[:-1], 0, False),
                ("multiple", lambda body: body + private, 3, True)):
            with self.subTest(label=label), self.fixture() as case:
                path = self.record(case, 1, transform)
                metadata = case["audit"].GEMINI_RUNTIME_AUDIT["_metadata"]
                parsed_sizes = []
                original_json = metadata.__globals__["_json"]
                def diagnostic_json(body):
                    parsed_sizes.append(len(body))
                    return original_json(body)
                with patch.dict(metadata.__globals__, {"_json": diagnostic_json}):
                    after = self.phase(case, "after-public-repeat-add")
                self.assertEqual(len(parsed_sizes), 3 if label == "multiple" else 0)
                self.assertTrue(all(size <= 4096 for size in parsed_sizes))
                self.assertFalse(case["observer"].finish(after))
                proof = case["observer"].evidence()
                self.assertEqual(proof["status"], "unqualified")
                self.assertEqual(proof["files"], [])
                self.assertEqual(proof["phases"], [])
                facts = proof["failure_facts"]
                self.assertEqual(facts, {
                    "phase": "after-public-repeat-add", "role": "new-chat",
                    "operation": "record-framing", "bytes": path.stat().st_size,
                    "lf_count": count, "final_lf": final,
                    **({"record_shapes": ["metadata-fields", "other", "other"]}
                       if label == "multiple" else {})})
                encoded = json.dumps(facts)
                self.assertNotIn("private", encoded)
                self.assertNotIn(str(case["project"]), encoded)
                self.assertNotIn(path.name, encoded)
        with self.fixture() as case:
            self.record(case, 1)
            self.phase(case, "after-public-repeat-add")
            self.assertNotIn("failure_facts", case["observer"].evidence())
            case["old"].write_bytes(b"changed old private data")
            after = self.phase(case, "after-public-repeat-list")
            self.assertFalse(case["observer"].finish(after))
            self.assertNotIn("failure_facts", case["observer"].evidence())

    def test_three_line_shape_facts_never_accept_private_history_or_swallow_cancellation(self):
        def records(body):
            return body + json.dumps({
                "id": "PRIVATE-ID", "timestamp": "PRIVATE-TIME", "type": "user",
                "content": [{"text": "PRIVATE startup context\nPRIVATE second line"}],
            }).encode() + b"\n" + b'{"$set":{"lastUpdated":"PRIVATE-TIME"}}\n'
        with self.fixture() as case:
            path = self.record(case, 1, records)
            after = self.phase(case, "after-public-repeat-add")
            self.assertFalse(case["observer"].finish(after))
            proof = case["observer"].evidence()
            self.assertEqual(proof["status"], "unqualified")
            self.assertEqual(proof["reason"], "Gemini runtime is not one complete initial record")
            self.assertEqual(proof["files"], [])
            self.assertEqual(proof["phases"], [])
            facts = proof["failure_facts"]
            self.assertEqual(facts["record_shapes"],
                             ["metadata-fields", "user-text-fields", "last-updated-fields"])
            self.assertNotIn("PRIVATE", json.dumps(facts))
            self.assertNotIn(str(case["project"]), json.dumps(facts))
            self.assertNotIn(path.name, json.dumps(facts))
        with self.fixture() as case:
            self.record(case, 1, lambda body: body + b"PRIVATE malformed\n[]\n")
            after = self.phase(case, "after-public-repeat-add")
            self.assertFalse(case["observer"].finish(after))
            self.assertEqual(case["observer"].evidence()["failure_facts"]["record_shapes"],
                             ["metadata-fields", "json-refused", "other"])
        for failure in (ValueError, KeyboardInterrupt):
            with self.subTest(failure=failure), self.fixture() as case:
                self.record(case, 1, records)
                metadata = case["audit"].GEMINI_RUNTIME_AUDIT["_metadata"]
                def broken(body):
                    raise failure("PRIVATE helper failure")
                with patch.dict(metadata.__globals__, {"_refused_record_shapes": broken}):
                    if failure is KeyboardInterrupt:
                        with self.assertRaises(KeyboardInterrupt):
                            self.phase(case, "after-public-repeat-add")
                    else:
                        after = self.phase(case, "after-public-repeat-add")
                        self.assertFalse(case["observer"].finish(after))
                        self.assertEqual(case["observer"].evidence()["reason"],
                                         "Gemini runtime is not one complete initial record")
                        self.assertNotIn("record_shapes", case["observer"].evidence()["failure_facts"])

    def test_file_admission_facts_distinguish_bounds_and_links_without_extra_open(self):
        for mutation in ("zero", "oversized", "hardlink", "symlink"):
            with self.subTest(mutation=mutation), self.fixture() as case:
                path = self.record(case, 1)
                if mutation == "zero":
                    path.write_bytes(b"")
                elif mutation == "oversized":
                    path.write_bytes(b"private" * 600)
                elif mutation == "hardlink":
                    os.link(path, case["project"].parent / "private-linked-name")
                else:
                    path.unlink()
                    path.symlink_to(case["old"].name)
                after = case["audit"].snapshot([case["profile"]])
                with patch.object(os, "open", side_effect=AssertionError("must refuse before open")) as opened:
                    case["observer"].checkpoint("after-public-repeat-add", after,
                        interval=(case["phase_started"], case['clock'].now()))
                opened.assert_not_called()
                self.assertFalse(case["observer"].finish(after))
                proof = case["observer"].evidence()
                self.assertEqual(proof["status"], "unqualified")
                self.assertEqual(proof["files"], [])
                self.assertEqual(proof["phases"], [])
                facts = proof["failure_facts"]
                self.assertEqual(facts["phase"], "after-public-repeat-add")
                self.assertEqual(facts["role"], "new-chat")
                self.assertEqual(facts["operation"], "file-admission")
                self.assertEqual(facts["regular"], mutation != "symlink")
                self.assertEqual(facts["single_link"], mutation != "hardlink")
                self.assertEqual(facts["positive_size"], mutation != "zero")
                self.assertEqual(facts["within_limit"], mutation != "oversized")
                self.assertTrue(facts["descriptor_capacity"])
                self.assertEqual(facts["bytes"], None if mutation == "oversized" else path.lstat().st_size)
                for key in ("regular", "single_link", "positive_size", "within_limit", "descriptor_capacity"):
                    self.assertIs(type(facts[key]), bool)
                self.assertNotIn("private", json.dumps(facts))
                self.assertNotIn(str(case["project"]), json.dumps(facts))

        for mutation in ("missing", "nonstring", "grammar", "duplicate"):
            with self.subTest(registry=mutation), self.fixture() as case:
                case["observer"].close()
                project = str(case["project"])
                projects = {project: "project"}
                if mutation == "missing": projects = {"private-foreign-key": "project"}
                elif mutation == "nonstring": projects[project] = False
                elif mutation == "grammar": projects[project] = "PRIVATE/value"
                else: projects.update({"private-other": "project", "private-third": "project"})
                (case["profile"] / "projects.json").write_text(json.dumps({"projects": projects}))
                before = case["audit"].snapshot([case["profile"]])
                observer = case["audit"].GEMINI_RUNTIME_AUDIT["GeminiRepeatAudit"](
                    case["home"], case["project"], before, self.VERSION,
                    profile_snapshot=case["audit"].scoped_snapshot)
                self.assertEqual(observer.reason, "Gemini runtime registry does not bind the exact project")
                self.assertFalse(observer.finish(before))
                proof = observer.evidence()
                self.assertEqual((proof["status"], proof["files"], proof["phases"]), ("unqualified", [], []))
                facts = proof["failure_facts"]
                self.assertEqual(facts, {
                    "phase": "pre-repeat", "role": "registry", "operation": "project-binding",
                    "exact_key_present": mutation != "missing",
                    "slug_is_string": mutation not in ("missing", "nonstring"),
                    "slug_matches_pattern": mutation == "duplicate",
                    "slug_binding_count": 2 if mutation == "duplicate" else None})
                for key in ("exact_key_present", "slug_is_string", "slug_matches_pattern"):
                    self.assertIs(type(facts[key]), bool)
                self.assertNotIn("private", json.dumps(facts).lower())
                self.assertNotIn(project, json.dumps(facts))
                self.assertEqual((observer.parents, observer.leaves), ({}, {}))

    def test_old_and_observed_leaf_replacement_parent_alias_and_foreign_delta_refuse(self):
        for mutation in ('old-replaced', 'new-replaced', 'new-deleted', 'parent-replaced',
                         'parent-alias', 'registry-replaced', 'foreign-delta', 'hardlink', 'symlink'):
            with self.subTest(mutation=mutation), self.fixture() as case:
                new = self.record(case, 1)
                self.phase(case, 'after-public-repeat-add')
                self.assertIsNone(case['observer'].reason)
                if mutation in ('old-replaced', 'new-replaced', 'registry-replaced'):
                    path = (case['old'] if mutation == 'old-replaced' else new if
                            mutation == 'new-replaced' else case['profile'] / 'projects.json')
                    body = path.read_bytes()
                    path.unlink()
                    path.write_bytes(body)
                elif mutation == 'new-deleted':
                    new.unlink()
                elif mutation in ('parent-replaced', 'parent-alias'):
                    moved = case['chats'].with_name('old-chats')
                    case['chats'].rename(moved)
                    if mutation == 'parent-alias':
                        case['chats'].symlink_to(moved, target_is_directory=True)
                    else:
                        case['chats'].mkdir()
                elif mutation == 'foreign-delta':
                    (case['profile'] / 'foreign-settings.json').write_text('{}')
                elif mutation == 'hardlink':
                    os.link(new, case['chats'] / 'another-link')
                else:
                    new.unlink()
                    new.symlink_to(case['old'])
                after = self.phase(case, 'after-public-repeat-list')
                self.assertFalse(case['observer'].finish(after))

    def test_record_count_phase_order_version_and_during_read_swap_refuse(self):
        with self.fixture() as case:
            for index in range(1, 18):
                self.record(case, index)
            after = self.phase(case, 'after-public-repeat-add')
            self.assertFalse(case['observer'].finish(after))
        with self.fixture() as case:
            self.record(case, 1)
            after = self.phase(case, 'after-public-repeat-list')
            self.assertFalse(case['observer'].finish(after))
        with self.fixture() as case:
            check = case['audit'].GEMINI_RUNTIME_AUDIT['pinned_version']
            for version in (None, {}, {**self.VERSION, 'value': '0.67.0'},
                            {**self.VERSION, 'exit_code': False},
                            {**self.VERSION, 'exit_code': 1}):
                self.assertFalse(check(version))
            with patch.object(os, 'supports_dir_fd', set()):
                self.assertFalse(check(self.VERSION))
            for flag in ('O_DIRECTORY', 'O_NOFOLLOW', 'O_CLOEXEC', 'O_NONBLOCK'):
                with self.subTest(flag=flag), patch.object(os, flag, 0):
                    self.assertFalse(check(self.VERSION))
        with self.fixture() as case:
            new = self.record(case, 1)
            original_read = os.read
            changed = []
            def replace_during_read(fd, count):
                body = original_read(fd, count)
                # Snapshots also read descriptors; inject only after this file
                # is held by the observer whose custody refusal is under test.
                held = case['observer'].leaves.get(new)
                if not changed and held is not None and fd == held[0]:
                    original = new.read_bytes()
                    new.unlink()
                    new.write_bytes(original)
                    changed.append(True)
                return body
            with (patch.object(os, 'open', wraps=os.open) as opened,
                  patch.object(os, 'read', side_effect=replace_during_read)):
                self.assertTrue(case['audit'].GEMINI_RUNTIME_AUDIT['pinned_version'](self.VERSION))
                after = self.phase(case, 'after-public-repeat-add')
            self.assertTrue(any(call.kwargs.get('dir_fd') is not None
                                for call in opened.call_args_list))
            self.assertEqual(changed, [True])
            self.assertEqual(case['observer'].reason,
                             'Gemini runtime previous file changed or replaced')
            self.assertFalse(case['observer'].finish(after))


    def test_public_repeat_gate_preserves_raw_delta_and_refuses_same_byte_parent_replacement(self):
        for replaced, startup, failure in ((False, False, None), (True, False, None),
                                            (False, True, None), (True, True, None),
                                            (False, True, 'timeout'), (False, True, 'exit')):
            with self.subTest(replaced=replaced, startup=startup, failure=failure), TemporaryDirectory() as temporary:
                audit = load_audit()
                root = Path(temporary).resolve()
                project = root / 'skill-00/project'
                profile = root / 'skill-00/home/.gemini'
                chats = profile / 'tmp/project/chats'
                skill = project / '.gemini/skills/owned-test/SKILL.md'
                item = {'name': 'owned-test', 'repo': 'example/skills', 'folder': 'owned-test',
                        'source': 'unused', 'skill_md_git_blob_sha1': '0' * 40}
                matched = [{'installation_id': 'owned-id', 'name': 'owned-test',
                            'clients': [{'client_id': 'gemini'}]}]
                operations, held = [], []
                real_observer = audit.GEMINI_RUNTIME_AUDIT['GeminiRepeatAudit']
                clock = GeminiFixtureClock()
                def observe(*args, **kwargs):
                    observer = real_observer(*args, **kwargs)
                    held.extend(fd for fd, _ in (*observer.parents.values(), *observer.leaves.values()))
                    return observer
                def fake_call(argv, env, cwd, timeout=105, *, capture_full=False):
                    operation = ('native-list' if argv[0] == '/unused/gemini' else
                                 argv[2] if argv[1] == 'skills' else argv[1])
                    operations.append(operation)
                    settings = profile / 'settings.json'
                    self.assertEqual(settings.read_bytes(), b'{"context":{"includeDirectoryTree":false}}\n')
                    self.assertEqual(cwd, project)
                    if operation == 'native-list':
                        self.assertTrue(capture_full)
                        self.assertEqual(argv, ['/unused/gemini', 'skills', 'list', '--all'])
                        self.assertEqual(timeout, 30)
                        self.assertEqual(env['GEMINI_CLI_HOME'], str(profile.parent))
                        self.assertEqual((env['NO_COLOR'], env['TERM']), ('1', 'dumb'))
                        self.assertFalse(set(env) & {'LANG', 'LC_ALL', 'TZ', 'HTTP_PROXY'})
                        self.assertLessEqual(set(env), {
                            'GEMINI_CLI_HOME', 'PATH', 'HOME', 'USERPROFILE', 'SYSTEMROOT',
                            'WINDIR', 'TEMP', 'TMP', 'TMPDIR', 'GEMINI_RESTRICTED_MODE',
                            'GEMINI_CLI_TRUST_WORKSPACE', 'NO_COLOR', 'TERM'})
                    else:
                        self.assertFalse(capture_full)
                        self.assertEqual(env['LC_ALL'], 'fr_FR.UTF-8')
                        self.assertEqual(env['TZ'], 'Pacific/Auckland')
                    if operation == 'add':
                        skill.parent.mkdir(parents=True, exist_ok=True)
                        skill.write_text('---\nname: owned-test\n---\n')
                        (project / 'uap.toml').write_text('owned-test')
                        (project / 'uap.lock').write_text('owned-test')
                        if operations.count('add') == 1:
                            chats.mkdir(parents=True)
                            (profile / 'projects.json').write_text(json.dumps({'projects': {str(project): 'project'}}))
                            (chats.parent / '.project_root').write_text(str(project))
                        elif replaced:
                            held = project.parent / 'held-old-chats'
                            chats.rename(held)
                            chats.mkdir()
                            for previous in held.iterdir():
                                (chats / previous.name).write_bytes(previous.read_bytes())
                        else:
                            self.record({'project': project, 'chats': chats, 'clock': clock}, 1, startup=startup)
                    elif operation == 'native-list':
                        self.record({'project': project, 'chats': chats, 'clock': clock}, 100, startup=startup)
                        if failure:
                            return {'exit_code': None if failure == 'timeout' else 7,
                                    'stdout_tail': '', 'stderr_tail': '',
                                    'timeout': failure == 'timeout', '_json': None}
                    elif operation == 'list' and operations.count('list') == 2 and not replaced:
                        self.record({'project': project, 'chats': chats, 'clock': clock}, 2, startup=startup)
                    elif operation == 'remove':
                        skill.unlink()
                        skill.parent.rmdir()
                        (project / 'uap.lock').unlink()
                    response = {'data': {'installations': [] if 'remove' in operations else matched}}
                    if operation == 'add':
                        response.update(readiness='ready', next_actions=[])
                    return {'exit_code': 0, 'stdout_tail': '', 'stderr_tail': '', 'timeout': False,
                            '_json': response,
                            **({'stdout_full': 'full baseline body\n' * 200, 'stderr_full': ''} if capture_full else {})}
                with (patch.dict(audit.AGENT_BINARIES, {'gemini': '/unused/gemini'}, clear=True),
                      patch.dict(audit.GEMINI_RUNTIME_AUDIT, {'GeminiRepeatAudit': observe}),
                      patch.dict(real_observer.__init__.__globals__, {'_now': clock.now}),
                      patch.object(audit, 'datetime', clock),
                      patch.dict(os.environ, {'LANG': 'de_DE.UTF-8', 'LC_ALL': 'fr_FR.UTF-8',
                                              'TZ': 'Pacific/Auckland',
                                              'HTTP_PROXY': 'http://proxy.invalid:8080'}),
                      patch.object(audit, 'call', side_effect=fake_call),
                      patch.object(audit, 'matching_installations', return_value=matched),
                      patch.object(audit, 'locked_skill_is_pinned',
                                   side_effect=lambda *args: (project / 'uap.lock').exists()),
                      patch.object(audit, 'matches_pinned_skill_bytes', return_value=True)):
                    row = audit.do_case('/unused/agentplugins', 'gemini', 'skill', item, 0, root, {},
                                        client_version=self.VERSION)
                self.assertEqual(operations, ['add', 'list', 'native-list', 'add', 'list', 'remove', 'list'])
                if not failure:
                    command = row['gemini_native_baseline']['command']
                    self.assertEqual(command['argv'], ['/unused/gemini', 'skills', 'list', '--all'])
                    self.assertEqual(command['cwd'], str(project))
                    self.assertEqual(command['stdout_bytes'], len(('full baseline body\n' * 200).encode()))
                    self.assertEqual(command['stdout_sha256'], hashlib.sha256(('full baseline body\n' * 200).encode()).hexdigest())
                self.assertTrue(row['removal_verified'])
                self.assertTrue(row['sentinels_preserved'])
                self.assertEqual(row['public_skill_ready'], {'after-add': True, 'repeat-add': True})
                self.assertFalse(row['repeat_native_unchanged'])
                self.assertEqual(row['repeat_native_runtime_only'], not replaced and not failure)
                self.assertEqual(row['repeat_verified'], not replaced and not failure)
                self.assertEqual(row['status'], 'repeat-add-unqualified' if replaced or failure else 'passed')
                self.assertTrue(held)
                for fd in held:
                    with self.assertRaises(OSError):
                        os.fstat(fd)

    def test_public_gemini_context_fixture_is_exclusive_and_preserved_before_each_call(self):
        for changed in ('preexisting', 'bytes', 'same-byte-replacement', 'link'):
            with self.subTest(changed=changed), TemporaryDirectory() as temporary:
                audit = load_audit()
                root = Path(temporary).resolve()
                profile = root / 'skill-00/home/.gemini'
                settings = profile / 'settings.json'
                original = b'{"context":{"includeDirectoryTree":false}}\n'
                foreign = root / 'foreign-settings.json'
                foreign.write_bytes(original)
                if changed == 'preexisting':
                    profile.mkdir(parents=True, exist_ok=True)
                    settings.write_bytes(b'{"context":{"includeDirectoryTree":true}}\n')
                calls = []

                def call(argv, env, cwd, timeout=105):
                    calls.append(argv)
                    self.assertEqual(settings.read_bytes(), original)
                    if changed == 'bytes':
                        settings.write_bytes(b'{"context":{"includeDirectoryTree":true}}\n')
                    elif changed == 'same-byte-replacement':
                        settings.rename(root / 'held-context-settings.json')
                        settings.write_bytes(original)
                    elif changed == 'link':
                        settings.unlink()
                        settings.symlink_to(foreign)
                    return {'exit_code': 0, 'stdout_tail': '', 'stderr_tail': '',
                            'timeout': False, '_json': {}}

                item = {'name': 'owned-test', 'repo': 'example/skills', 'folder': 'owned-test',
                        'source': 'unused', 'skill_md_git_blob_sha1': '0' * 40}
                with (patch.dict(audit.AGENT_BINARIES, {'gemini': '/unused/gemini'}, clear=True),
                      patch.object(audit, 'call', side_effect=call)):
                    if changed == 'preexisting':
                        with self.assertRaises(FileExistsError):
                            audit.do_case('/unused/agentplugins', 'gemini', 'skill', item, 0, root, {},
                                          client_version=self.VERSION)
                        self.assertEqual(calls, [])
                        self.assertEqual(settings.read_bytes(),
                                         b'{"context":{"includeDirectoryTree":true}}\n')
                    else:
                        with self.assertRaisesRegex(ValueError, 'Gemini audit context settings changed'):
                            audit.do_case('/unused/agentplugins', 'gemini', 'skill', item, 0, root, {},
                                          client_version=self.VERSION)
                        self.assertEqual(len(calls), 1)
                self.assertEqual(foreign.read_bytes(), original)




    def test_windows_registry_and_marker_require_exact_producer_spelling(self):
        if sys.platform != "win32":
            self.skipTest("Windows producer serialization contract")
        for mutation in ("registry", "marker"):
            with self.subTest(mutation=mutation), self.fixture() as case:
                project = str(case["project"])
                self.assertNotEqual(project, project.lower())
                case["observer"].close()
                if mutation == "registry":
                    (case["profile"] / "projects.json").write_text(
                        json.dumps({"projects": {project: "project"}}))
                else:
                    (case["chats"].parent / ".project_root").write_text(project)
                before = case["audit"].snapshot([case["profile"]])
                observer = case["audit"].GEMINI_RUNTIME_AUDIT["GeminiRepeatAudit"](
                    case["home"], case["project"], before, self.VERSION)
                try:
                    self.assertEqual(observer.reason,
                        "Gemini runtime registry does not bind the exact project"
                        if mutation == "registry" else "Gemini runtime ownership marker differs")
                    self.assertFalse(observer.finish(before))
                    if mutation == "registry":
                        self.assertIs(observer.evidence()["failure_facts"]["exact_key_present"], False)
                finally:
                    observer.close()


# Native 0.66.0 three-record journal fixture; only private fixture paths replaced.
GEMINI_STARTUP_RECORD_FIXTURE = '{"sessionId":"skills-list-session","projectHash":"6545b9ca63e68521b25565d8b8adfd1bc89c7d29202af280f0ac10aa6796099a","startTime":"2026-11-17T21:52:38.592Z","lastUpdated":"2026-11-17T21:52:38.592Z","kind":"main"}\n{"id":"d04923d38bb0f6017037e74183378ef4","timestamp":"2026-11-17T21:52:38.593Z","type":"user","content":[{"text":"<session_context>\\nThis is the Gemini CLI. We are setting up the context for our chat.\\nToday\'s date is Tuesday, November 17, 2026 (formatted according to the user\'s locale).\\nMy operating system is: linux\\nThe project\'s temporary directory is: <PINNED_PROJECT_TEMP>\\n- **Workspace Directories:**\\n  - <PINNED_PROJECT>\\n- **Directory Structure:**\\n\\nShowing up to 200 items (files + folders). Folders or files indicated with ... contain more items not shown, were ignored, or the display limit (200 items) was reached.\\n\\n<PINNED_PROJECT>/\\n├───.gemini/\\n│   └───skills/\\n│       └───native-list-probe/\\n│           └───SKILL.md\\n└───.git/...\\n\\n\\n</session_context>"}]}\n{"$set":{"lastUpdated":"2026-11-17T21:52:38.593Z"}}\n'
GEMINI_STARTUP_AUDIT = load_audit()
GEMINI_STARTUP_MODULE = GEMINI_STARTUP_AUDIT.GEMINI_RUNTIME_AUDIT
gemini_startup_snapshot = GEMINI_STARTUP_AUDIT.snapshot
GEMINI_STARTUP_VERSION = {"status": "reported", "exit_code": 0, "value": "0.66.0"}


class GeminiStartupEnvironmentContracts(unittest.TestCase):
    IDENTITY_REFUSAL = (
        r'^Gemini (?:runtime previous file changed or replaced|Windows custody: '
        r'(?:held file changed|held name changed|current name identity))$'
    )

    @contextmanager
    def fixture(self, baseline_mutation=None):
        clock = GeminiFixtureClock()
        observer_type = GEMINI_STARTUP_MODULE['GeminiRepeatAudit']
        with TemporaryDirectory() as temp, patch.dict(
                observer_type.__init__.__globals__, {'_now': clock.now}):
            root = Path(temp).resolve()
            home = root / 'home'
            project = root / 'project'
            project.mkdir()
            profile = home / '.gemini'
            chats = profile / 'tmp/project/chats'
            chats.mkdir(parents=True)
            registry_project = str(project).lower() if sys.platform == 'win32' else str(project)
            (profile / 'projects.json').write_text(json.dumps({'projects': {registry_project: 'project'}}))
            (chats.parent / '.project_root').write_text(registry_project)
            template = [json.loads(x) for x in GEMINI_STARTUP_RECORD_FIXTURE.splitlines()]
            text = template[1]['content'][0]['text'].replace(
                'My operating system is: linux', 'My operating system is: ' + sys.platform)
            template[1]['content'][0]['text'] = text.replace('<PINNED_PROJECT_TEMP>', str(chats.parent)).replace('<PINNED_PROJECT>', str(project))
            old = chats / 'foreign-before-list.jsonl'
            old.write_bytes(b'foreign startup authority stays unchanged')
            before = gemini_startup_snapshot([profile])
            o = observer_type(home, project, before, GEMINI_STARTUP_VERSION,
                              profile_snapshot=GEMINI_STARTUP_AUDIT.scoped_snapshot)
            self.assertIsNone(o.reason)
            start = clock.now()
            c = dict(home=home, project=project, profile=profile, chats=chats,
                     template=template, old=old, clock=clock)
            p = self.write(c, 0, start + timedelta(milliseconds=1))
            values = [json.loads(line) for line in p.read_bytes().splitlines()]
            if baseline_mutation == 'id':
                values[1]['id'] = 'f' * 32
            elif baseline_mutation == 'frame':
                values[1]['content'][0]['text'] = 'arbitrary user prompt'
            elif baseline_mutation == 'project':
                values[0]['projectHash'] = 'f' * 64
            elif baseline_mutation == 'keys':
                values[2]['$set']['other'] = 'x'
            elif baseline_mutation == 'old-key':
                old.write_bytes(b'changed foreign startup authority')
            elif baseline_mutation == 'old-swap':
                body = old.read_bytes()
                old.rename(root / 'held-foreign-before-list.jsonl')
                old.write_bytes(body)
            body = b''.join(json.dumps(value).encode() + b'\n' for value in values)
            if baseline_mutation == 'duplicate':
                body = body.replace(b'{', b'{"sessionId":"other",', 1)
            p.write_bytes(body)
            finish = clock.advance(4)
            observed = gemini_startup_snapshot([profile])
            o.baseline(observed, interval=(start, finish))
            c.update(observer=o, before=observed, start=start, finish=finish)
            if baseline_mutation is None:
                self.assertIsNone(o.reason)

            try:
                yield c
            finally:
                o.close()

    def write(self, c, n, when, mutate=None):
        v = json.loads(json.dumps(c['template']))
        t = lambda dt: dt.isoformat(timespec='milliseconds').replace('+00:00', 'Z')
        v[0].update(projectHash=hashlib.sha256(str(c['project']).encode()).hexdigest(), startTime=t(when), lastUpdated=t(when))
        v[1]['timestamp'] = t(when + timedelta(milliseconds=1))
        v[2]['$set']['lastUpdated'] = t(when + timedelta(milliseconds=2))
        if mutate:
            mutate(v)
        b = b''.join((json.dumps(x, separators=(',', ':')).encode() + b'\n' for x in v))
        p = c['chats'] / f'session-{when:%Y-%m-%dT%H-%M}-{n + 1}-skills-l.jsonl'
        p.write_bytes(b)
        return p

    def phase(self, c, n, mutate=None, interval=True):
        start = c['clock'].now()
        p = self.write(c, n, start + timedelta(milliseconds=1), mutate)
        finish = c['clock'].advance(4)
        after = gemini_startup_snapshot([c['profile']])
        c['observer'].checkpoint(('after-public-repeat-add', 'after-public-repeat-list')[n - 1], after, interval=(start, finish) if interval else None)
        return (after, p)

    def test_actual_startup_template_two_phases_and_old_bytes(self):
        with self.fixture() as c:
            old = c['old']
            raw = old.read_bytes()
            self.phase(c, 1)
            after, _ = self.phase(c, 2)
            self.assertTrue(c['observer'].finish(after))
            self.assertEqual(old.read_bytes(), raw)
            e = c['observer'].evidence()
            self.assertFalse(e['producer_attribution'])
            self.assertFalse(e['writer_closure'])
            self.assertEqual([x['records'] for x in e['files']], [3, 3])

    def test_startup_accepts_separate_ordered_millisecond_clock_reads(self):
        when = datetime(2026, 11, 17, 12, 0, 0, tzinfo=timezone.utc)
        validate = GEMINI_STARTUP_MODULE['_startup']
        for separation in (0, 1):
            with self.subTest(metadata_separation_ms=separation), self.fixture() as c:
                def change(values):
                    values[0]['lastUpdated'] = (
                        when + timedelta(milliseconds=separation)
                    ).isoformat(timespec='milliseconds').replace('+00:00', 'Z')
                path = self.write(c, 1, when, change)
                project_hash = hashlib.sha256(str(c['project']).encode()).hexdigest()
                for interval in ((when, when + timedelta(milliseconds=3)),
                                 (when + timedelta(microseconds=999),
                                  when + timedelta(milliseconds=2, microseconds=999))):
                    self.assertEqual(validate(path.read_bytes(), path.name, project_hash,
                                              interval, c['chats'].parent),
                                     c['observer'].startup_template)

    def test_startup_clock_order_window_and_precision_refuse(self):
        when = datetime(2026, 11, 17, 12, 0, 0, tzinfo=timezone.utc)
        stamp = lambda offset: (when + timedelta(milliseconds=offset)).isoformat(
            timespec='milliseconds').replace('+00:00', 'Z')
        changes = {
            'metadata-order': lambda v: v[0].update(startTime=stamp(1), lastUpdated=stamp(0)),
            'message-order': lambda v: v[0].update(lastUpdated=stamp(2)),
            'update-order': lambda v: v[2]['$set'].update(lastUpdated=stamp(0)),
            'before-window': lambda v: v[0].update(startTime=stamp(-1)),
            'after-window': lambda v: v[2]['$set'].update(lastUpdated=stamp(3)),
            'submillisecond': lambda v: v[0].update(
                startTime=when.isoformat(timespec='microseconds').replace('+00:00', 'Z')),
        }
        for mutation, change in changes.items():
            with self.subTest(mutation=mutation), self.fixture() as c:
                path = self.write(c, 1, when, change)
                interval = (when + timedelta(microseconds=999),
                            when + timedelta(milliseconds=2, microseconds=999))
                with self.assertRaisesRegex(ValueError, 'Gemini (runtime|startup) record time'):
                    GEMINI_STARTUP_MODULE['_startup'](
                        path.read_bytes(), path.name,
                        hashlib.sha256(str(c['project']).encode()).hexdigest(),
                        interval, c['chats'].parent)

    def test_changed_template_identity_project_extra_keys_tools_and_times_refuse(self):
        changes = {'text': lambda v: v[1]['content'][0].update(text=v[1]['content'][0]['text'] + 'x'), 'id': lambda v: v[1].update(id='f' * 32), 'project': lambda v: v[0].update(projectHash='f' * 64), 'keys': lambda v: v[1].update(model='x'), 'tool': lambda v: v[1]['content'].append({'functionCall': {}}), 'extra': lambda v: v.append({'type': 'user', 'content': 'hello'}), 'time': lambda v: v[2]['$set'].update(lastUpdated='2000-01-01T00:00:00.000Z')}
        for name, change in changes.items():
            with self.subTest(name=name), self.fixture() as c:
                after, _ = self.phase(c, 1, change)
                self.assertFalse(c['observer'].finish(after))
                self.assertEqual(c['observer'].evidence()['files'], [])

    def test_interval_absence_and_held_inode_replacement_refuse(self):
        for mutation in ('interval', 'swap'):
            with self.subTest(mutation=mutation), self.fixture() as c:
                if mutation == 'swap':
                    p = c['old']
                    b = p.read_bytes()
                    p.rename(c['home'].parent / 'held-foreign-before-list.jsonl')
                    p.write_bytes(b)
                    self.assertEqual(gemini_startup_snapshot([c['profile']]), c['before'])
                after, _ = self.phase(c, 1, interval=mutation != 'interval')
                reason = c['observer'].reason
                if mutation == 'swap':
                    self.assertRegex(reason or '', self.IDENTITY_REFUSAL)
                else:
                    self.assertEqual(reason, 'Gemini startup command interval is invalid')
                self.assertEqual(c['observer'].phases, [])
                self.assertFalse(c['observer'].finish(after))
                self.assertEqual(c['observer'].reason, reason)

    def test_duplicate_json_and_wrong_phase_window_refuse(self):
        for mutation in ('duplicate', 'window'):
            with self.subTest(mutation=mutation), self.fixture() as c:
                start = c['clock'].now()
                p = self.write(c, 1, c['start'] if mutation == 'window' else start)
                if mutation == 'duplicate':
                    p.write_bytes(p.read_bytes().replace(b'{', b'{"sessionId":"x",', 1))
                after = gemini_startup_snapshot([c['profile']])
                interval = (start, c['clock'].advance(4))
                self.assertGreaterEqual(interval[0], c['finish'])
                c['observer'].checkpoint('after-public-repeat-add', after, interval=interval)
                self.assertFalse(c['observer'].finish(after))
                self.assertEqual(c['observer'].reason,
                    'Gemini runtime record time is outside the repeat interval'
                    if mutation == 'window' else 'duplicate JSON member')

    def test_startup_baseline_is_validated_and_previous_snapshot_preserved(self):
        for mutation in ('id', 'frame', 'project', 'keys', 'duplicate', 'old-key'):
            with self.subTest(mutation=mutation), self.fixture(mutation) as case:
                self.assertIsNotNone(case['observer'].reason)
                self.assertFalse(case['observer'].finish(case['before']))

    def test_pre_first_list_same_byte_old_object_swap_refuses(self):
        for replaced in (False, True):
            with self.subTest(replaced=replaced), self.fixture('old-swap' if replaced else None) as case:
                if replaced:
                    self.assertEqual(case['old'].read_bytes(),
                                     b'foreign startup authority stays unchanged')
                    self.assertRegex(case['observer'].reason or '', self.IDENTITY_REFUSAL)
                    self.assertFalse(case['observer'].finish(case['before']))
                else:
                    self.phase(case, 1)
                    after, _ = self.phase(case, 2)
                    self.assertTrue(case['observer'].finish(after))

    def test_first_list_keeps_existing_pre_repeat_chat_bound(self):
        with self.fixture() as case:
            case['observer'].close()
            for index in range(62):
                (case['chats'] / f'old-{index}.jsonl').write_bytes(b'held old conversation')
            before = gemini_startup_snapshot([case['profile']])
            observer = GEMINI_STARTUP_MODULE['GeminiRepeatAudit'](
                case['home'], case['project'], before, GEMINI_STARTUP_VERSION,
                profile_snapshot=GEMINI_STARTUP_AUDIT.scoped_snapshot)
            try:
                self.assertIsNone(observer.reason)
                started = case['clock'].now()
                self.write(case, 200, started + timedelta(milliseconds=1))
                observer.baseline(gemini_startup_snapshot([case['profile']]),
                                  interval=(started, case['clock'].advance(4)))
                self.assertEqual(observer.reason, 'Gemini pre-repeat chat count exceeds its bound')
            finally:
                observer.close()
