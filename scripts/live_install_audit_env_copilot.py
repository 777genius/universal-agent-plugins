"""Copilot managed Skill receipts and native registration contracts."""
from contextlib import contextmanager, nullcontext
import ctypes
import hashlib
import json
import os
from pathlib import Path
import platform
import stat
import subprocess
import sys
from tempfile import TemporaryDirectory
from types import SimpleNamespace
import unittest
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


@contextmanager
def synthetic_copilot_xattr_census(metadata):
    """Composition fixture only: synthetic empty census, not native qualification.

    Keep real held-FD stat/filesec/ACL/ResourceFork and all tree custody checks.
    A genuine Darwin negative below exercises the unmodified census checker.
    """
    native = metadata.__globals__["_DARWIN"]
    if native is None:
        yield
        return
    subject = native["Metadata"]()
    def empty_census(fd, buffer, size, options):
        assert buffer is None and size == options == 0
        os.fstat(fd)  # The synthetic reader still requires a live descriptor.
        return 0
    subject.list = empty_census
    with patch.dict(native["check"].__globals__, {"_METADATA": subject}):
        yield


class CopilotManagedSkillReceiptTest(unittest.TestCase):
    @staticmethod
    def fixture(project, *, registration=False):
        # Identity constants are from the original Live Audit frontend-design
        # receipt. The inert payload below has its own independent blob pin.
        body = b"---\nname: frontend-design\ndescription: Inert source-bound fixture.\n---\n"
        item = {"name": "frontend-design", "folder": "frontend-design", "repo": "anthropics/skills",
                "ref": "ca45fc496a3436251f191354091d557da31c15b5",
                "source": "https://github.com/anthropics/skills/tree/ca45fc496a3436251f191354091d557da31c15b5/skills/frontend-design",
                "skill_md_git_blob_sha1": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()}
        uid = "8695e2b5-596b-4385-96ea-cfbc9c02b5b2"
        name = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe440530b3db1347e"
        physical = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe4405-dc661c5b1ea6"
        destination = project / ".uap/managed/clients/copilot" / physical
        skill = destination / "skills/frontend-design/SKILL.md"
        skill.parent.mkdir(parents=True)
        skill.write_bytes(body)
        revision = {"resolved_revision": item["ref"], "tree_digest": "sha256:" + "b" * 64,
                    "manifest_digest": "sha256:" + "c" * 64}
        node = {"installation_id": uid, "name": name, "source": "anthropics/skills/skills/frontend-design",
                "clients": [{"client_id": "copilot", "scope": "project", "materialization": "materialized",
                             "activation": "active", "authentication": "not_required", "policy": "allowed",
                             "verification": "installation_verified", "package_revision": revision}]}
        receipt = {"schema_version": 1, "command": "skills add", "result": "success", "status": "succeeded",
                   "scope": "project", "readiness": "ready", "next_actions": [], "items": [{
                       "alias": item["name"], "targetId": "copilot", "status": "succeeded",
                       "candidateId": "sha256:b596c15579514b31901b660dcee94def801033e595d112ff5afb9ebfefea6e8b",
                       "destinationPath": str(destination)}]}
        package = {"alias": item["name"], "targets": ["copilot"], "tree_digest": revision["tree_digest"],
                   "manifest_digest": revision["manifest_digest"], "source": {"git": {
                       "kind": "skill", "skill": item["name"], "repository": item["repo"], "commit": item["ref"],
                       "path": "skills/frontend-design",
                       "resolved_skill_path": "skills/frontend-design"}}}
        lock = {"packages": [package]}
        if registration:
            lock["lock_version"] = 1
            package.update(source_key="github-skill:anthropics/skills:frontend-design:skills/frontend-design",
                           digest_algorithm="agentplugins-tree-sha256-v1")
            package["source"]["git"].update(normalizer="agent-skill-package/v1",
                requested={"kind": "commit", "value": item["ref"]})
            marketplace = "agentplugins-" + hashlib.sha256(physical.encode()).hexdigest()[:12]
            settings = project / ".github/copilot/settings.local.json"
            settings.parent.mkdir(parents=True, exist_ok=True)
            settings.write_text(json.dumps({"extraKnownMarketplaces": {marketplace: {"source": {
                "source": "directory", "path": destination.relative_to(project).as_posix()}}},
                "enabledPlugins": {name + "@" + marketplace: True}}))

        (project / "uap.lock").write_text(json.dumps(lock), encoding="utf-8")
        (project / "uap.toml").write_text("frontend-design\n", encoding="utf-8")
        return {"project": project, "file": skill, "body": body, "item": item,
                "receipt": receipt, "node": node, "matches": [node], "lock": lock}

    def observed(self, audit, fixture, *, repeated=False):
        return audit.copilot_project_skill_path(fixture["project"], fixture["item"],
            fixture["receipt"], fixture["matches"], repeated=repeated)

    def test_managed_path_requires_complete_source_iid_receipt_and_lock(self):
        from copy import deepcopy
        changes = {
            "source": lambda f: f["node"].update(source="other/skills/skills/frontend-design"),
            "synthetic-name": lambda f: f["node"].update(name="skill-" + "d" * 56),
            "iid": lambda f: f["node"].update(installation_id="11111111-1111-4111-8111-111111111111"),
            "candidate": lambda f: f["receipt"]["items"][0].update(candidateId="sha256:" + "d" * 64),
            "destination": lambda f: f["receipt"]["items"][0].update(destinationPath=str(f["file"].parents[2]) + "-foreign"),
            "alias": lambda f: f["receipt"]["items"][0].update(alias="other-skill"),
            "target": lambda f: f["receipt"]["items"][0].update(targetId="qoder"),
            "client-scope": lambda f: f["node"]["clients"][0].update(scope="user"),
            "receipt-scope": lambda f: f["receipt"].update(scope="user"),
            "revision": lambda f: f["node"]["clients"][0]["package_revision"].update(resolved_revision="d" * 40),
            "tree": lambda f: f["node"]["clients"][0]["package_revision"].update(tree_digest="sha256:" + "d" * 64),
            "manifest": lambda f: f["node"]["clients"][0]["package_revision"].update(manifest_digest="sha256:" + "d" * 64),
            "duplicate-match": lambda f: f["matches"].append(deepcopy(f["node"])),
            "duplicate-item": lambda f: f["receipt"]["items"].append(deepcopy(f["receipt"]["items"][0])),
            "duplicate-client": lambda f: f["node"]["clients"].append(deepcopy(f["node"]["clients"][0])),
            "duplicate-lock": lambda f: f["lock"]["packages"].append(deepcopy(f["lock"]["packages"][0])),
            "lock-source": lambda f: f["lock"]["packages"][0]["source"]["git"].update(repository="other/skills"),
            "lock-revision": lambda f: f["lock"]["packages"][0]["source"]["git"].update(commit="d" * 40),
            "lock-subpath": lambda f: f["lock"]["packages"][0]["source"]["git"].update(resolved_skill_path="skills/other"),
            "lock-skill": lambda f: f["lock"]["packages"][0]["source"]["git"].update(skill="other-skill"),
            "lock-target": lambda f: f["lock"]["packages"][0].update(targets=["qoder"]),
            "lock-digest": lambda f: f["lock"]["packages"][0].update(tree_digest="sha256:" + "d" * 64),
            "bytes": lambda f: f["file"].write_bytes(f["body"] + b"changed\n"),
            "status": lambda f: f["receipt"]["items"][0].update(status="unchanged"),
            "schema-bool": lambda f: f["receipt"].update(schema_version=True),
        }
        audit = load_audit()
        for mutation in (None, *changes, "duplicate-json-key"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "case/project")
                if mutation in changes:
                    changes[mutation](f)
                wire = json.dumps(f["lock"])
                if mutation == "duplicate-json-key":
                    wire = '{"packages":[],' + wire[1:]
                (f["project"] / "uap.lock").write_text(wire, encoding="utf-8")
                found = self.observed(audit, f)
                if mutation is not None:
                    self.assertIsNone(found)
                else:
                    self.assertEqual(found, str(f["file"].relative_to(f["project"])))
                    f["receipt"]["items"][0]["status"] = "unchanged"
                    self.assertEqual(self.observed(audit, f, repeated=True), found)
                    # The finder does not manufacture readiness from bytes.
                    f["receipt"]["readiness"] = "needs_action"
                    f["node"]["clients"][0]["activation"] = "prepared"
                    self.assertEqual(self.observed(audit, f, repeated=True), found)
                    self.assertEqual(f["receipt"]["readiness"], "needs_action")

    def test_managed_path_rejects_links_relocated_namesakes_and_removed_payload(self):
        audit = load_audit()
        for mutation in ("file-symlink", "ancestor-symlink", "file-hardlink", "lock-symlink", "relocated", "removed"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                f = self.fixture(Path(temporary).resolve() / "case/project")
                installed = self.observed(audit, f)
                self.assertIsNotNone(installed)
                foreign = f["project"].parent / "foreign.md"
                foreign.write_bytes(f["body"])
                if mutation == "lock-symlink":
                    foreign.write_text(json.dumps(f["lock"]))
                    lock = f["project"] / "uap.lock"
                    lock.unlink(); lock.symlink_to(foreign)
                elif mutation == "ancestor-symlink":
                    original = f["file"].parent
                    moved = original.with_name("foreign-directory")
                    original.rename(moved); original.symlink_to(moved, target_is_directory=True)
                else:
                    f["file"].unlink()
                    if mutation == "file-symlink":
                        f["file"].symlink_to(foreign)
                    elif mutation == "file-hardlink":
                        os.link(foreign, f["file"])
                    elif mutation == "relocated":
                        stray = f["project"] / ".uap/managed/clients/copilot/foreign/skills/frontend-design/SKILL.md"
                        stray.parent.mkdir(parents=True); stray.write_bytes(f["body"])
                        # Recursive scanning is retained only as negative
                        # post-remove evidence, never as a positive substitute.
                        self.assertIsNotNone(audit.skill_file_present(f["project"], "copilot", "frontend-design"))
                self.assertIsNone(self.observed(audit, f))
                if mutation in ("file-symlink", "ancestor-symlink", "file-hardlink"):
                    self.assertTrue(audit.skill_removal_leftovers(
                        f["project"], "copilot", "frontend-design", installed))
                expected = json.dumps(f["lock"]).encode() if mutation == "lock-symlink" else f["body"]
                self.assertEqual(foreign.read_bytes(), expected)

    def test_real_case_requires_both_receipts_clean_removal_and_public_ready(self):
        from copy import deepcopy
        import shutil
        for scenario in ("ready", "prepared", "repeat-receipt", "repeat-bytes", "remove-residue", "remove-relocated", "missing-normalizer", "missing-items", "nonobject"):
            with self.subTest(scenario=scenario), TemporaryDirectory() as temporary:
                audit = load_audit()
                root = Path(temporary).resolve()
                item = self.fixture(root / "template")["item"]
                state = {"count": 0, "installed": False}
                def call(argv, env, cwd, timeout=105, **kwargs):
                    command = argv[1]
                    if command == "skills":
                        state["count"] += 1
                        if state["count"] == 1:
                            state["fixture"] = self.fixture(Path(cwd), registration=True)
                            state["installed"] = True
                        f = state["fixture"]
                        doc = deepcopy(f["receipt"])
                        if state["count"] == 2:
                            doc["items"][0]["status"] = "unchanged"
                            if scenario == "repeat-receipt":
                                doc["items"][0]["candidateId"] = "sha256:" + "d" * 64
                            elif scenario == "repeat-bytes":
                                f["file"].write_bytes(f["body"] + b"changed on repeat\n")
                        if scenario == "missing-normalizer":
                            f["lock"]["packages"][0]["source"]["git"].pop("normalizer", None)
                            (f["project"] / "uap.lock").write_text(json.dumps(f["lock"]))
                        elif scenario == "missing-items":
                            doc.pop("items")
                        elif scenario == "nonobject":
                            doc = []
                        if scenario == "prepared":
                            doc["readiness"] = "needs_action"
                            doc["next_actions"] = [{"code": "verify_native"}]
                            f["node"]["clients"][0].update(activation="prepared", authentication="not_checked")
                    elif command == "list":
                        doc = {"schema_version": 1, "command": "list", "result": "success", "data": {
                            "installations": [deepcopy(state["fixture"]["node"])] if state["installed"] else []}}
                    elif command == "remove":
                        f = state["fixture"]
                        destination = f["file"].parents[2]
                        if scenario == "remove-relocated":
                            destination.rename(destination.with_name("foreign-relocated"))
                        elif scenario != "remove-residue":
                            shutil.rmtree(destination)
                        (f["project"] / "uap.lock").write_text('{"packages":[]}')
                        state["installed"] = False
                        (f["project"] / ".github/copilot/settings.local.json").write_text(
                            '{"extraKnownMarketplaces":{},"enabledPlugins":{}}')
                        state["removed"] = True
                        doc = {"schema_version": 1, "command": "agentplugins remove", "result": "success", "data": {}}
                    else:
                        raise AssertionError("unexpected public command: " + repr(argv))
                    return {"exit_code": 0, "timeout": False, "stdout_tail": json.dumps(doc),
                            "stderr_tail": "", "stdout_full": json.dumps(doc), "stderr_full": "", "_json": doc}
                with patch.object(audit, "call", side_effect=call), \
                     patch.object(audit, "initialize_project_skill_git_root"):
                    row = audit.do_case("/unused/agentplugins", "copilot", "skill", item, 0, root, {})
                if scenario in ("missing-items", "nonobject"):
                    self.assertNotEqual(row["status"], "passed")
                    self.assertFalse(row["repeat_verified"])
                    continue
                self.assertTrue(row["skill_path"])
                self.assertTrue(row["skill_bytes_match"])
                self.assertTrue(row["lock_exact_source_pinned"])
                self.assertTrue(row["sentinels_preserved"])
                if scenario == "ready":
                    self.assertEqual(row["status"], "passed")
                    self.assertTrue(row["repeat_verified"])
                    self.assertTrue(row["repeat_project_unchanged"])
                    self.assertTrue(row["removal_verified"])
                else:
                    self.assertNotEqual(row["status"], "passed")
                    if scenario == "prepared":
                        self.assertEqual(row["status"], "incomplete-native-proof")
                        self.assertTrue(row["repeat_verified"])
                        self.assertTrue(row["removal_verified"])
                        self.assertFalse(any(row["public_skill_ready"].values()))
                    elif scenario == "missing-normalizer":
                        self.assertTrue(state["removed"])
                        self.assertIsNone(row["copilot_project_skill_registration"]["binding"])
                        self.assertFalse(row["repeat_verified"])
                        self.assertFalse(row["removal_verified"])
                    elif scenario.startswith("repeat"):
                        self.assertFalse(row["repeat_verified"])
                        self.assertTrue(row["removal_verified"])
                    else:
                        self.assertFalse(row["removal_verified"])
                        self.assertTrue(row["post_removal_skill"])
                        self.assertTrue(row["post_skill_tree_delta"])


class CopilotManagedSkillConsistencyTest(unittest.TestCase):
    def run_case(self, *, client_change=None, envelope_change=None,
                 tree_change=None, prepared=False):
        from copy import deepcopy
        import shutil
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            item = CopilotManagedSkillReceiptTest.fixture(root / "template")["item"]
            state = {"adds": 0, "installed": False, "calls": []}

            def mutate(document, key, value):
                if value is None:
                    document.pop(key, None)
                else:
                    document[key] = value

            def call(argv, env, cwd, timeout=105, **kwargs):
                command = argv[1]
                state["calls"].append(command)
                if command == "skills":
                    state["adds"] += 1
                    if state["adds"] == 1:
                        state["fixture"] = CopilotManagedSkillReceiptTest.fixture(Path(cwd), registration=True)
                        state["installed"] = True
                    f = state["fixture"]
                    doc = deepcopy(f["receipt"])
                    if state["adds"] == 2:
                        doc["items"][0]["status"] = "unchanged"
                        if tree_change == "empty-directory":
                            (f["file"].parents[2] / "unexpected-empty").mkdir()
                        elif tree_change == "file-mode":
                            original_mode = stat.S_IMODE(f["file"].stat().st_mode)
                            state["original_file_mode"] = original_mode
                            # Windows chmod only changes the read-only attribute.
                            # Preserve the existing execute-bit mutation on POSIX.
                            bit = stat.S_IWRITE if os.name == "nt" else stat.S_IXUSR
                            f["file"].chmod(original_mode ^ bit)
                            self.assertNotEqual(stat.S_IMODE(f["file"].stat().st_mode), original_mode)
                        elif tree_change == "same-byte-replacement":
                            replacement = f["file"].with_name("replacement.tmp")
                            replacement.write_bytes(f["body"])
                            replacement.replace(f["file"])
                        elif tree_change == "file-mtime":
                            before = f["file"].stat()
                            os.utime(f["file"], ns=(before.st_atime_ns, before.st_mtime_ns + 1000000000))
                    if prepared:
                        doc["readiness"] = "needs_action"
                        doc["next_actions"] = [{"code": "verify_native"}]
                    phase = "add" if state["adds"] == 1 else "repeat"
                elif command == "list":
                    nodes = [deepcopy(state["fixture"]["node"])] if state["installed"] else []
                    phase = ("after-add" if state["adds"] == 1 else "repeat-add") if nodes else "after-remove"
                    if nodes:
                        client = nodes[0]["clients"][0]
                        if prepared:
                            client.update(activation="prepared", authentication="not_checked")
                        if client_change is not None and client_change[0] == phase:
                            mutate(client, *client_change[1:])
                    doc = {"schema_version": 1, "command": "list", "result": "success",
                           "data": {"installations": nodes}}
                elif command == "remove":
                    f = state["fixture"]
                    if "original_file_mode" in state:
                        # The repeat oracle has already observed the mutation;
                        # restore write permission for actual Windows deletion.
                        f["file"].chmod(state["original_file_mode"])
                    shutil.rmtree(f["file"].parents[2])
                    (f["project"] / "uap.lock").write_text('{"packages":[]}')
                    state["installed"] = False
                    (f["project"] / ".github/copilot/settings.local.json").write_text(
                        '{"extraKnownMarketplaces":{},"enabledPlugins":{}}')
                    phase = "remove"
                    doc = {"schema_version": 1, "command": "agentplugins remove", "result": "success", "data": {}}
                else:
                    raise AssertionError("unexpected public command")
                if envelope_change is not None and envelope_change[0] == phase:
                    mutate(doc, *envelope_change[1:])
                return {"exit_code": 0, "timeout": False, "stdout_tail": json.dumps(doc),
                        "stderr_tail": "", "stdout_full": json.dumps(doc), "stderr_full": "", "_json": doc}

            with patch.object(audit, "call", side_effect=call), \
                 patch.object(audit, "initialize_project_skill_git_root"), \
                 patch.object(audit.subprocess, "run", side_effect=AssertionError("real CLI forbidden")), \
                 patch.object(audit.subprocess, "Popen", side_effect=AssertionError("real CLI forbidden")):
                row = audit.do_case("/unused/agentplugins", "copilot", "skill", item, 0, root, {})
            self.assertEqual(state["calls"], ["skills", "list", "skills", "list", "remove", "list"])
            self.assertTrue(row["sentinels_preserved"])
            return row

    def test_fresh_copilot_lock_requires_exact_single_target(self):
        audit = load_audit()
        for targets in (["copilot"], ["copilot", "qoder"], ["copilot", False],
                        ["copilot", {}], ["copilot", "copilot"], [], "copilot"):
            with self.subTest(targets=targets), TemporaryDirectory() as temporary:
                f = CopilotManagedSkillReceiptTest.fixture(Path(temporary).resolve() / "case/project")
                f["lock"]["packages"][0]["targets"] = targets
                (f["project"] / "uap.lock").write_text(json.dumps(f["lock"]))
                found = audit.copilot_project_skill_path(f["project"], f["item"], f["receipt"], f["matches"])
                if targets == ["copilot"]:
                    self.assertEqual(found, str(f["file"].relative_to(f["project"])))
                else:
                    self.assertIsNone(found)

    def test_copilot_ready_requires_both_public_client_states(self):
        ready = self.run_case()
        self.assertEqual(ready["status"], "passed")
        for phase in ("after-add", "repeat-add"):
            for key, values in (
                    ("activation", ("prepared", "manual_activation_required", "failed", "not_required", "invalid", None)),
                    ("authentication", ("not_checked", "auth_pending", "failed", "authenticated", "invalid", None))):
                for value in values:
                    with self.subTest(phase=phase, key=key, value=value):
                        row = self.run_case(client_change=(phase, key, value))
                        self.assertEqual(row["status"], "cleanup-failed" if phase == "after-add" else "repeat-add-unqualified")
                        self.assertTrue(row["skill_bytes_match"])
                        self.assertFalse(row["repeat_verified"])
                        self.assertEqual(row["removal_verified"], phase == "repeat-add")
                        if phase == "after-add":
                            self.assertIsNone(row["copilot_project_skill_registration"]["binding"])
                        self.assertFalse(row["public_skill_ready"][phase])
                        other = "repeat-add" if phase == "after-add" else "after-add"
                        self.assertTrue(row["public_skill_ready"][other])
        # Unready files still receive the full repeat/remove lifecycle.
        prepared = self.run_case(prepared=True)
        self.assertEqual(prepared["status"], "incomplete-native-proof")
        self.assertTrue(prepared["skill_bytes_match"])
        self.assertTrue(prepared["repeat_verified"])
        self.assertTrue(prepared["removal_verified"])
        self.assertFalse(any(prepared["public_skill_ready"].values()))

    def test_fresh_copilot_lock_requires_both_exact_skill_paths(self):
        audit = load_audit()
        for key in ("path", "resolved_skill_path"):
            for value in (None, "other/frontend-design", False, {}):
                with self.subTest(key=key, value=value), TemporaryDirectory() as temporary:
                    f = CopilotManagedSkillReceiptTest.fixture(Path(temporary).resolve() / "case/project")
                    git = f["lock"]["packages"][0]["source"]["git"]
                    if value is None:
                        git.pop(key, None)
                    else:
                        git[key] = value
                    (f["project"] / "uap.lock").write_text(json.dumps(f["lock"]))
                    self.assertIsNone(audit.copilot_project_skill_path(
                        f["project"], f["item"], f["receipt"], f["matches"]))

    def test_copilot_ready_requires_both_successful_list_envelopes(self):
        for phase in ("after-add", "repeat-add"):
            for key, value in (("schema_version", True), ("schema_version", 2),
                               ("command", "doctor"), ("result", "failure"),
                               ("result", "partial"), ("result", None)):
                with self.subTest(phase=phase, key=key, value=value):
                    row = self.run_case(envelope_change=(phase, key, value))
                    self.assertEqual(row["status"], "incomplete-native-proof")
                    self.assertTrue(row["repeat_verified"])
                    self.assertTrue(row["removal_verified"])
                    self.assertFalse(row["public_skill_ready"][phase])

    def test_copilot_cleanup_requires_successful_remove_and_list_envelopes(self):
        for phase in ("remove", "after-remove"):
            for key, value in (("schema_version", True), ("schema_version", 2),
                               ("command", "doctor"), ("command", "remove"), ("result", "failure"),
                               ("result", "partial"), ("result", None)):
                with self.subTest(phase=phase, key=key, value=value):
                    row = self.run_case(envelope_change=(phase, key, value))
                    self.assertNotEqual(row["status"], "passed")
                    self.assertTrue(row["repeat_verified"])
                    self.assertFalse(row["removal_verified"])
                    if phase == "after-remove":
                        self.assertFalse(row["post_list_schema_valid"])

    def test_copilot_repeat_preserves_managed_tree_custody(self):
        for mutation in ("empty-directory", "file-mode", "same-byte-replacement", "file-mtime"):
            with self.subTest(mutation=mutation):
                row = self.run_case(tree_change=mutation)
                self.assertNotEqual(row["status"], "passed")
                self.assertTrue(row["skill_bytes_match"])
                self.assertTrue(row["removal_verified"])
                self.assertFalse(row["repeat_project_unchanged"])
                self.assertFalse(row["repeat_verified"])



@unittest.skipUnless(os.name == "posix", "Copilot whole Skill descriptor audit")
class CopilotWholeProjectSkillAuditContracts(unittest.TestCase):
    def test_protected_snapshot_failure_retains_bounded_private_delta(self):
        audit = load_audit()
        before = {"../../private-path\n": "private-before", **{f"home/item-{i:02}": "private-before" for i in range(25)}}
        after = {key: "private-after" for key in before}
        with TemporaryDirectory() as directory:
            root = Path(directory)
            with self.assertRaisesRegex(AssertionError, "modified protected state") as caught:
                audit.check_copilot_snapshot_unchanged(root / "home", root, before, after, "test", 2)
        delta = caught.exception.copilot_snapshot_delta
        self.assertEqual(delta["changed_key_count"], 26)
        self.assertEqual(len(delta["items"]), 20)
        self.assertEqual(delta["omitted_key_count"], 6)
        self.assertNotIn("key", delta["items"][0])
        self.assertTrue(all(item["before_present"] and item["after_present"] for item in delta["items"]))
        for item in delta["items"]:
            self.assertRegex(item["before_sha256"], r"^[0-9a-f]{64}$")
        self.assertNotIn("private-", json.dumps(delta))
        self.assertEqual(after, {key: "private-after" for key in before})

    def exercise(self, *, ready=True, fault=None, preinitialized_git=False):
        audit = load_audit()
        body = b"---\nname: frontend-design\ndescription: Inert original Skill\n---\nOriginal body\n"
        item = {"repo": "anthropics/skills", "ref": "a" * 40, "folder": "frontend-design",
                "name": "frontend-design", "source": "https://github.com/anthropics/skills/tree/" + "a" * 40 + "/skills/frontend-design",
                "skill_md_git_blob_sha1": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()}
        installation_id = "11111111-1111-4111-8111-111111111111"
        calls, probes, objects = [], [], {}
        self.last_calls, self.last_probes = calls, probes
        self.late_mutation_written = False
        with TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            if fault == "git-preexisting" or preinitialized_git:
                (root / "skill-00/project/.git").mkdir(parents=True)
            def response(document):
                text = json.dumps(document)
                return {"exit_code": 0, "timeout": False, "stdout_tail": text,
                        "stderr_tail": "", "stdout_full": text, "stderr_full": "", "_json": document}

            def install(env, project):
                self.assertTrue((project / ".git").is_dir(), "ordinary Copilot discovery requires the initialized Project Git root")
                source_key = "github-skill:anthropics/skills:frontend-design:skills/frontend-design"
                source_hash = hashlib.sha256(source_key.encode()).hexdigest()
                declared = "skill-" + source_hash[:56]
                if fault == "coherent-name": declared = "skill-" + "b" * 56
                physical = declared[:51] + "-" + hashlib.sha256(installation_id.encode()).hexdigest()[:12]
                if fault == "coherent-physical": physical = declared[:51] + "-" + "b" * 12
                active = project / ".uap/managed/clients/copilot" / physical
                active.mkdir(parents=True)
                if fault == "darwin-real-xattr":
                    fd = os.open(active, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
                    try:
                        native = audit.CLAUDE_RETIREMENT_AUDIT["metadata"].__globals__["_DARWIN"]
                        observer = native["Metadata"]()
                        setter = observer.lib.fsetxattr
                        setter.argtypes = [ctypes.c_int, ctypes.c_char_p, ctypes.c_void_p,
                                           ctypes.c_size_t, ctypes.c_uint32, ctypes.c_int]
                        setter.restype = ctypes.c_int
                        attribute_body = ctypes.create_string_buffer(b"inert")
                        self.assertEqual(setter(fd, b"com.example.uap-fixture", attribute_body, 5, 0, 0), 0)
                        count = observer.list(fd, None, 0, 0)
                        self.assertGreater(count, 0)
                        self.assertLessEqual(count, 4096)
                        names = ctypes.create_string_buffer(count)
                        self.assertEqual(observer.list(fd, names, count, 0), count)
                        self.assertIn(b"com.example.uap-fixture", names.raw.split(b"\0"))
                        self.real_xattr_census_bytes = count
                        with self.assertRaises(ValueError):
                            audit.CLAUDE_RETIREMENT_AUDIT["metadata"](fd)
                    finally:
                        os.close(fd)
                binding_id = "client_" + hashlib.sha256("\0".join((installation_id, "copilot", "project", str(active))).encode()).hexdigest()[:24]
                if fault == "coherent-binding": binding_id = "client_" + "b" * 24
                (active / "plugin.json").write_text(json.dumps({"$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json", "name": declared}))
                skill = active / "skills/frontend-design/SKILL.md"
                skill.parent.mkdir(parents=True); skill.write_bytes(body)
                (skill.parent / "resource.txt").write_text("original resource bytes")
                home = Path(env["HOME"])
                (home / ".copilot/logs").mkdir()
                (home / ".copilot/config.json").write_text(json.dumps({"trustedFolders": [str(project)]}))
                market = "agentplugins-" + hashlib.sha256(physical.encode()).hexdigest()[:12]
                key = declared + "@" + market
                settings = project / ".github/copilot/settings.local.json"
                settings.parent.mkdir(parents=True)
                settings.write_text(json.dumps({"foreign": 42, "extraKnownMarketplaces": {market: {"source": {"source": "directory", "path": active.relative_to(project).as_posix()}}}, "enabledPlugins": {key: True}}))
                tree, manifest, raw, managed = ("sha256:" + value * 64 for value in "cdef")
                revision = {"resolved_revision": item["ref"], "tree_digest": tree, "manifest_digest": manifest,
                    "skill": {"name": item["name"], "requested_path": "skills/frontend-design", "resolved_path": "skills/frontend-design", "raw_tree_digest": raw, "normalizer": "agent-skill-package/v1"}}
                client = {"client_id": "copilot", "scope": "project", "materialization": "materialized",
                    "activation": "active" if ready else "prepared", "authentication": "not_required" if ready else "not_checked",
                    "verification": "installation_verified", "policy": "allowed", "package_revision": {key: revision[key] for key in ("resolved_revision", "tree_digest", "manifest_digest")}, "affected_surfaces": ["copilot"]}
                registration = {"Marketplace": market, "Plugin": declared, "Directory": active.relative_to(project).as_posix()}
                digest = "sha256:" + hashlib.sha256(b"copilot-project-registration-v1\0" + json.dumps(registration, separators=(",", ":")).encode()).hexdigest()
                binding = {**client, "package_revision": revision, "client_binding_id": binding_id, "physical_artifact_id": physical,
                    "target_locator": str(active), "native_profile_root": str(project), "native_objects": [
                        {"object_id": "package:copilot:" + physical, "kind": "managed_package_directory", "logical_name": declared, "path": str(active), "managed_digest": managed, "protection_class": "managed"},
                        {"object_id": "copilot_project_plugin_registration:" + key, "kind": "copilot_project_plugin_registration", "logical_name": key, "path": str(settings), "managed_digest": digest, "protection_class": "managed"}],
                    "receipts": [{"operation_id": "operation-owned", "sequence": 1, "mutation_type": "directory_swap", "client_binding_id": binding_id, "active_path": str(active), "after_digest": managed, "phase": "committed",
                        "environment_authority": {"environment_id": "project-default", "alias": item["name"], "client_id": "copilot", "expected_action": "install", "source_key": source_key}}]}
                source = {"stable_source_key": source_key, "source_binding_id": "src_" + source_hash[:24], "repository": item["repo"], "package_subpath": "skills/frontend-design", "resolved_revision": item["ref"], "tree_digest": tree}
                record = {"installation_id": installation_id, "declared_name": declared, "origin_mode": "direct", "source": source,
                    "package": {"format_id": "agent-plugins/1.0.0", "declared_name": declared, "manifest_digest": manifest, "inventory": {"skills": [item["name"]], "mcp_present": False}}, "clients": {binding_id: binding}}
                state = {"schema_version": 5, "installations": [record], "environment_receipts": [{"receipt_id": "environment-owned", "environment_id": "project-default", "alias": item["name"], "client_id": "copilot", "installation_id": installation_id, "client_binding_id": binding_id, "source_key": source_key, "package_digest": tree, "desired_action": "install", "phase": "committed"}]}
                lock = {"packages": [{"alias": item["name"], "targets": ["copilot"], "tree_digest": tree, "manifest_digest": manifest,
                    "source": {"git": {"kind": "skill", "skill": item["name"], "repository": item["repo"], "commit": item["ref"], "resolved_skill_path": "skills/frontend-design", "raw_tree_digest": raw}}}]}
                (project / "uap.toml").write_text("immutable portable manifest")
                (project / "uap.lock").write_text(json.dumps(lock))
                public = {"installation_id": installation_id, "name": declared, "source": "anthropics/skills/skills/frontend-design", "clients": [client]}
                objects.update(binding_id=binding_id, active=active, skill=skill, settings=settings, key=key, market=market, state=state, public=public, project=project)
                if fault and fault.startswith("private-fact-"): revision["skill"][fault[len("private-fact-"):]] = "foreign"
                elif fault == "missing-private-skill": revision.pop("skill")
                elif fault == "wrong-private-skill": revision["skill"]["normalizer"] = "foreign-normalizer"
                elif fault == "wrong-public-revision": client["package_revision"]["tree_digest"] = "sha256:" + "b" * 64
                elif fault == "private-skill-public": client["package_revision"]["skill"] = revision["skill"]
                elif fault == "iid": state["installations"][0]["installation_id"] = "wrong"
                elif fault == "binding": binding["client_binding_id"] = "wrong"
                elif fault == "physical": binding["physical_artifact_id"] = "wrong"
                elif fault == "source": source["resolved_revision"] = "b" * 40
                elif fault == "receipt": binding["receipts"][0]["after_digest"] = "sha256:" + "0" * 64
                elif fault == "scope": binding["scope"] = "user"
                elif fault == "path": binding["target_locator"] = str(root / "unowned")
                elif fault == "bytes": skill.write_bytes(b"different upstream bytes")
                elif fault == "hardlink": os.link(skill, skill.with_name("linked"))
                elif fault == "symlink":
                    resource = skill.parent / "resource.txt"; saved = skill.parent / "saved.txt"
                    resource.rename(saved); resource.symlink_to(saved)
                elif fault == "state-link":
                    state_path = project / ".uap/state-v2.json"; saved = project / "saved-state.json"
                    saved.write_text(json.dumps(state)); state_path.symlink_to(saved)
                if fault != "state-link": (project / ".uap/state-v2.json").write_text(json.dumps(state))

            def call(argv, env, project, *_args, **_kwargs):
                if argv[0] == audit.GIT_EXECUTABLE:
                    self.assertEqual(argv[1:2], ["-c"])
                    self.assertEqual(argv[-2:], ["init", "--quiet"])
                    self.assertTrue(argv[2].startswith("core.hooksPath=" + str(project.parent)))
                    self.assertEqual(env["GIT_CONFIG_NOSYSTEM"], "1")
                    self.assertTrue(Path(env["GIT_CONFIG_GLOBAL"]).is_relative_to(project.parent))
                    calls.append("git-init")
                    if fault == "git-failure":
                        return {"exit_code": 1, "timeout": False, "stdout_tail": "", "stderr_tail": "refused"}
                    (project / ".git").mkdir()
                    return response({"result": "success"})
                if argv[1:3] == ["skills", "add"]:
                    calls.append("repeat" if objects else "add")
                    if not objects:
                        install(env, project)
                    elif fault == "repeat-receipt":
                        import copy
                        binding = objects["state"]["installations"][0]["clients"][objects["binding_id"]]
                        receipt = copy.deepcopy(binding["receipts"][0])
                        receipt.update(operation_id="unexpected-second-operation", sequence=2)
                        binding["receipts"].append(receipt)
                        (project / ".uap/state-v2.json").write_text(json.dumps(objects["state"]))
                    elif fault == "ancestor":
                        parent = objects["active"].parent
                        saved = parent.with_name("saved-copilot-parent")
                        parent.rename(saved); parent.mkdir()
                        (saved / objects["active"].name).rename(objects["active"])
                    elif fault in ("process-logs", "foreign-log"):
                        logs = Path(env["HOME"]) / ".copilot/logs"
                        for index in range(2):
                            name = f"process-100-{index}.log" if fault == "process-logs" else f"foreign-{index}.log"
                            (logs / name).write_text("bounded native process log")
                    return response({"schema_version": 1, "scope": "project", "scope_selection_reason": "explicit",
                        "command": "skills add", "result": "success", "readiness": "ready" if ready else "needs_action", "next_actions": [] if ready else [{"code": "verify_native"}]})
                if argv[1] == "list":
                    calls.append("list")
                    return response({"schema_version": 1, "command": "list", "result": "success",
                                     "data": {"installations": [] if objects.get("removed") else [objects["public"]]}})
                self.assertEqual(argv[1], "remove"); self.assertEqual(argv[2], "frontend-design")
                calls.append("remove")
                import shutil
                shutil.rmtree(objects["active"])
                objects["settings"].write_text(json.dumps({"foreign": 42, "extraKnownMarketplaces": {}, "enabledPlugins": {}}))
                (project / "uap.lock").write_text(json.dumps({"packages": []}))
                if fault != "private-remains":
                    objects["state"]["installations"][0]["clients"] = {}
                    objects["state"]["environment_receipts"] = []
                    (project / ".uap/state-v2.json").write_text(json.dumps(objects["state"]))
                objects["removed"] = True
                return response({"result": "success"})

            def probe(argv, project, env, output, label, **kwargs):
                self.assertTrue((project / ".git").is_dir())
                self.assertEqual(kwargs["timeout"], 30); self.assertIs(kwargs["memory_only"], True)
                self.assertTrue(0 < kwargs["limit"] <= 1 << 20)
                self.assertEqual(env["COPILOT_HOME"], str(Path(env["HOME"]) / ".copilot"))
                probes.append(label)
                removed = objects.get("removed", False)
                if argv[1] == "plugin":
                    document = [] if removed else [{"name": objects["public"]["name"], "marketplace": objects["market"], "version": "0.0.0", "enabled": True, "source": "live", "installedFrom": str(objects["active"])}]
                else:
                    document = [] if removed else [{"name": item["name"], "description": "Inert original Skill", "source": "plugin", "path": str(objects["skill"].parent), "enabled": True}]
                if fault == "catalog" and not removed: document = []
                elif fault == "catalog-extra" and document: document[0]["unrecognized"] = True
                elif fault == "catalog-duplicate" and document: document.append(dict(document[0]))
                elif fault == "description" and document and argv[1] == "skill" and "repeat-add" in label:
                    document[0]["description"] = "changed native metadata"
                if fault == "late-mutation" and not removed:
                    resource = objects["skill"].parent / "resource.txt"
                    resource.write_text("changed")
                    self.late_mutation_written = resource.read_text() == "changed"
                if fault == "probe-ancestor" and not removed:
                    parent = objects["active"].parent
                    saved = parent.with_name("saved-native-probe-parent")
                    parent.rename(saved); parent.mkdir()
                    (saved / objects["active"].name).rename(objects["active"])
                stdout, stderr = json.dumps(document).encode(), b""
                if fault == "stderr": stderr = b"unexpected native stderr"
                elif fault == "utf8": stdout = b"\xff"
                elif fault == "budget": stdout = b"[]" + b" " * ((1 << 20) - 2)
                elif fault == "flood": stdout = b"x" * ((1 << 20) + 1)
                record = {"argv": argv, "cwd": str(project), "exit": 0, "error": None, "stdout_bytes": len(stdout), "stderr_bytes": 0, "stdout_sha256": hashlib.sha256(stdout).hexdigest(), "stderr_sha256": hashlib.sha256(stderr).hexdigest()}
                record["stderr_bytes"] = len(stderr)
                if fault == "exit": record["exit"] = 7
                elif fault == "timeout": record.update(exit=None, error="timeout")
                return record, stdout, stderr
            # The call seam is synthetic; bind a disposable existing file to
            # the same prerequisite the real audit checks, independent of host PATH.
            fake_git = root / "fixture-git"
            fake_git.write_bytes(b"inert Git call fixture")
            metadata = (nullcontext() if fault == "darwin-real-xattr" else
                        synthetic_copilot_xattr_census(audit.CLAUDE_RETIREMENT_AUDIT["metadata"]))
            with metadata, patch.object(audit, "GIT_EXECUTABLE", str(fake_git)), patch.object(audit, "call", side_effect=call), patch.object(audit, "COPILOT_CATALOG_PROBE", side_effect=probe, create=True), patch.dict(audit.AGENT_BINARIES, {"copilot": "/inert/copilot"}):
                row = audit.do_case("/inert/uap", "copilot", "skill", item, 0, root, {})
            return row, calls, probes

    @unittest.skipUnless(sys.platform == "darwin", "genuine Darwin metadata refusal")
    def test_real_darwin_xattrs_refuse_before_whole_skill_native_actions(self):
        row, calls, probes = self.exercise(fault="darwin-real-xattr")
        self.assertGreater(self.real_xattr_census_bytes, 0)
        self.assertEqual(row["status"], "incomplete-native-proof")
        self.assertEqual(row["copilot_project_skill_proof"]["status"],
                         "unqualified-whole-project-skill-owner")
        self.assertEqual(calls, ["git-init", "add", "list"])
        self.assertFalse(probes)
        self.assertIsNone(row["repeat_add"])
        self.assertIsNone(row["cleanup"])
        self.assertTrue(row["sentinels_preserved"])

    def test_real_do_case_attributes_whole_skill_and_repeats_removes(self):
        row, calls, probes = self.exercise()
        self.assertEqual(row["status"], "passed", row)
        self.assertRegex(row["skill_path"], r"^\.uap/managed/clients/copilot/skill-[a-f0-9]{45}-[a-f0-9]{12}/skills/frontend-design/SKILL.md$")
        self.assertIn("repeat", calls); self.assertIn("remove", calls)
        self.assertEqual(len(probes), 6)
        self.assertEqual(row["public_skill_ready"], {"after-add": True, "repeat-add": True})
        self.assertTrue(row["repeat_verified"] and row["removal_verified"] and row["sentinels_preserved"])

    def test_retained_private_revision_has_source_defined_public_projection(self):
        # Literal private fields retained by actual Copilot1.0.103 raw-add-proof;
        # expected DTO is source-defined read_public.go, not an observed list
        # for that same IID. Live1.0.105 independently retained the3-key shape.
        private = {"skill": {"name": "benchmark-note", "requested_path": "tests/fixtures/uap_apm/skills/benchmark-note",
            "resolved_path": "tests/fixtures/uap_apm/skills/benchmark-note", "raw_tree_digest": "sha256:218b77ecc0dc92b1c919b3a9df3839c662e0bae6b7f2f221fbcfea342b8d35cb", "normalizer": "agent-skill-package/v1"},
            "resolved_revision": "b5d80336b53397be5bbb72c84f680e5885a6ac0d",
            "tree_digest": "sha256:f008f7b7a0f079504a508fa9e184525c82445300fc7bebb052c2cb8c907fc302",
            "manifest_digest": "sha256:c9bbd0b5bbb39d2ae168390ee53a28d4e825de8c0b5334dbc4a55e300b095ab0"}
        expected = {"resolved_revision": "b5d80336b53397be5bbb72c84f680e5885a6ac0d",
            "tree_digest": "sha256:f008f7b7a0f079504a508fa9e184525c82445300fc7bebb052c2cb8c907fc302",
            "manifest_digest": "sha256:c9bbd0b5bbb39d2ae168390ee53a28d4e825de8c0b5334dbc4a55e300b095ab0"}
        audit = load_audit()
        self.assertEqual(audit.public_skill_revision(private), expected)
        self.assertIn("skill", private)
        for field, value in (("tree_digest", None), ("manifest_digest", False), ("release_sequence", True), ("resolved_revision", 42)):
            with self.subTest(field=field), self.assertRaises(ValueError):
                audit.public_skill_revision({**private, field: value})

    def test_public_revision_projection_is_exact_and_private_provenance_stays_required(self):
        row, calls, _ = self.exercise()
        public = json.loads(row["list"]["stdout_tail"])["data"]["installations"][0]["clients"][0]["package_revision"]
        private = row["copilot_project_skill_proof"]["owner"]["revision"]
        self.assertEqual(set(public), {"resolved_revision", "tree_digest", "manifest_digest"})
        self.assertIn("skill", private)
        for fault in ("wrong-public-revision", "missing-private-skill", "wrong-private-skill", "private-skill-public",
                      *("private-fact-" + key for key in ("name", "requested_path", "resolved_path", "raw_tree_digest", "normalizer"))):
            with self.subTest(fault=fault):
                refused, _, probes = self.exercise(fault=fault)
                self.assertNotEqual(refused["status"], "passed")
                self.assertIsNone(refused["skill_path"])
                self.assertFalse(probes)

    def test_unready_whole_skill_observes_lifecycle_but_never_native_pass(self):
        row, calls, _ = self.exercise(ready=False)
        self.assertEqual(row["status"], "incomplete-native-proof")
        self.assertIn("repeat", calls); self.assertIn("remove", calls)
        self.assertTrue(row["removal_verified"])
        self.assertEqual(row["public_skill_ready"], {"after-add": False, "repeat-add": False})

    def test_whole_skill_refuses_wrong_or_unsafe_owner_inputs(self):
        for fault in ("iid", "binding", "physical", "source", "receipt", "scope", "path", "bytes", "hardlink", "symlink", "state-link", "coherent-name", "coherent-physical", "coherent-binding"):
            with self.subTest(fault=fault):
                row, calls, probes = self.exercise(fault=fault)
                self.assertNotEqual(row["status"], "passed")
                self.assertNotIn("repeat", calls); self.assertNotIn("remove", calls)
                self.assertFalse(probes)

    def test_whole_skill_native_mismatch_cannot_pass_and_raw_inputs_survive(self):
        row, calls, probes = self.exercise(fault="catalog")
        self.assertEqual(row["status"], "incomplete-native-proof")
        self.assertIn("remove", calls)
        captured = row["copilot_project_skill_proof"]["catalogs"]["after-add"]
        self.assertEqual(captured[0]["stdout"], "[]")
        self.assertEqual(captured[0]["exit"], 0)
        self.assertEqual(len(probes), 6)

    def test_whole_skill_late_resource_mutation_never_passes(self):
        with self.assertRaisesRegex(RuntimeError, "protected state changed during catalogs"):
            self.exercise(fault="late-mutation")
        self.assertTrue(self.late_mutation_written)

    def test_copilot_skill_git_prerequisite_refuses_existing_or_failed_init(self):
        for fault, reason, calls in (
                ("git-preexisting", "disposable project Git metadata must be initially absent", []),
                ("git-failure", "genuine isolated project Git init failed", ["git-init"])):
            with self.subTest(fault=fault):
                with self.assertRaisesRegex(RuntimeError, reason):
                    self.exercise(fault=fault)
                self.assertEqual(self.last_calls, calls)
                self.assertFalse(self.last_probes)

    def test_whole_skill_noop_receipts_and_ancestor_identity_remain_strict(self):
        row, calls, _ = self.exercise(fault="repeat-receipt")
        self.assertNotEqual(row["status"], "passed")
        self.assertFalse(row["repeat_verified"])
        self.assertIn("remove", calls)
        with self.assertRaises((RuntimeError, ValueError)):
            self.exercise(fault="ancestor")

    def test_whole_skill_only_exact_bounded_new_process_logs_qualify(self):
        row, _, _ = self.exercise(fault="process-logs")
        self.assertEqual(row["status"], "passed")
        self.assertFalse(row["repeat_native_unchanged"])
        self.assertTrue(row["repeat_native_runtime_only"])
        with self.assertRaises(AssertionError): self.exercise(fault="foreign-log")

    def test_whole_skill_catalog_schema_stderr_exit_and_metadata_never_qualify(self):
        for fault in ("catalog-extra", "catalog-duplicate", "description", "stderr", "exit", "timeout", "utf8"):
            with self.subTest(fault=fault):
                row, calls, _ = self.exercise(fault=fault)
                self.assertNotEqual(row["status"], "passed")
                self.assertIn("remove", calls)
                if fault == "utf8":
                    import base64
                    capture = row["copilot_project_skill_proof"]["catalogs"]["after-add"][0]
                    self.assertEqual(base64.b64decode(capture["stdout_base64"]), b"\xff")

    def test_whole_skill_native_capture_uses_one_aggregate_byte_budget(self):
        for fault in ("budget", "flood"):
            with self.subTest(fault=fault):
                row, _, probes = self.exercise(fault=fault)
                self.assertNotEqual(row["status"], "passed")
                self.assertEqual(len(probes), 3)  # exhausted first probe never starts a second
                for captures in row["copilot_project_skill_proof"]["catalogs"].values():
                    self.assertLessEqual(sum(x["retained_stdout_bytes"] + x["retained_stderr_bytes"] for x in captures), 1 << 20)

    def test_whole_skill_public_empty_list_cannot_hide_private_binding_after_remove(self):
        row, calls, _ = self.exercise(fault="private-remains")
        self.assertNotEqual(row["status"], "passed")
        self.assertFalse(row["removal_verified"])
        self.assertIn("remove", calls)

    def test_whole_skill_native_probe_custody_failure_is_hard_and_keeps_raw_capture(self):
        with self.assertRaises(RuntimeError) as caught:
            self.exercise(fault="probe-ancestor")
        self.assertNotIn("repeat", self.last_calls)
        self.assertNotIn("remove", self.last_calls)
        captures = caught.exception.copilot_project_skill_proof["catalogs"]["after-add"]
        self.assertEqual(len(captures), 1)
        self.assertEqual(captures[0]["exit"], 0)
        self.assertIn("installedFrom", captures[0]["stdout"])




@unittest.skipUnless(sys.platform == "linux", "held Copilot registration fixture requires Linux metadata")
class CopilotProjectSkillRegistrationTests(unittest.TestCase):
    """Inert public transport exercises the real audit; never native evidence."""

    def run_case(self, mutation=None, readiness=("ready", "ready"), initial=None):
        import shutil
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            runroot = Path(temporary).resolve()
            case, project = runroot / "skill-00", runroot / "skill-00/project"
            settings = project / ".github/copilot/settings.local.json"
            name = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe440530b3db1347e"
            uid = "4f0c9c5f-f4d7-4e73-b7d9-6b97dc485ebb"
            physical = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe4405-81a740412153"
            marketplace = "agentplugins-" + hashlib.sha256(physical.encode()).hexdigest()[:12]
            directory = ".uap/managed/clients/copilot/" + physical
            active, skill = project / directory, project / directory / "skills/frontend-design/SKILL.md"
            body = b"---\nname: frontend-design\ndescription: inert unit only\n---\n"
            item = {"repo": "anthropics/skills", "name": "frontend-design", "folder": "frontend-design",
                    "ref": "ca45fc496a3436251f191354091d557da31c15b5",
                    "skill_md_git_blob_sha1": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()}
            item["source"] = f'https://github.com/{item["repo"]}/tree/{item["ref"]}/skills/{item["folder"]}'
            revision = {"resolved_revision": item["ref"], "tree_digest": "sha256:" + "b" * 64,
                        "manifest_digest": "sha256:" + "c" * 64}
            binding = {"name": name, "installation_id": uid, "source": "anthropics/skills/skills/frontend-design",
                       "clients": [{"client_id": "copilot", "scope": "project", "policy": "allowed",
                                    "materialization": "materialized", "verification": "installation_verified",
                                    "activation": "active", "authentication": "not_required", "package_revision": revision,
                                    "affected_surfaces": ["copilot"]}]}
            git = {"kind": "skill", "skill": item["name"], "repository": item["repo"],
                   "path": "skills/frontend-design", "resolved_skill_path": "skills/frontend-design",
                   "requested": {"kind": "commit", "value": item["ref"]}, "commit": item["ref"],
                   "normalizer": "agent-skill-package/v1", "raw_tree_digest": "sha256:" + "e" * 64}
            lock = {"lock_version": 1, "packages": [{"alias": item["name"], "source": {"git": git},
                    "source_key": "github-skill:anthropics/skills:frontend-design:skills/frontend-design",
                    "targets": ["copilot"], "digest_algorithm": "agentplugins-tree-sha256-v1",
                    "tree_digest": revision["tree_digest"], "manifest_digest": revision["manifest_digest"]}]}
            document = {"extraKnownMarketplaces": {marketplace: {"source": {"source": "directory", "path": directory}}},
                        "enabledPlugins": {name + "@" + marketplace: True}}
            empty = {"extraKnownMarketplaces": {}, "enabledPlugins": {}}
            state = {"installed": False, "add_count": 0, "calls": [], "remove_selector": None,
                     "git_calls": 0, "probes": []}
            self.last_registration_state = state
            private = None

            def publish_private(env):
                nonlocal private
                public_client = binding["clients"][0]
                if private is None:
                    source_key = lock["packages"][0]["source_key"]
                    source_hash = hashlib.sha256(source_key.encode()).hexdigest()
                    binding_id = "client_" + hashlib.sha256(
                        "\0".join((uid, "copilot", "project", str(active))).encode()).hexdigest()[:24]
                    private_revision = {**revision, "skill": {"name": item["name"],
                        "requested_path": git["path"], "resolved_path": git["resolved_skill_path"],
                        "raw_tree_digest": git["raw_tree_digest"], "normalizer": git["normalizer"]}}
                    registration = {"Marketplace": marketplace, "Plugin": name, "Directory": directory}
                    registration_digest = "sha256:" + hashlib.sha256(b"copilot-project-registration-v1\0" +
                        json.dumps(registration, separators=(",", ":")).encode()).hexdigest()
                    managed = "sha256:" + "d" * 64
                    key = name + "@" + marketplace
                    client = {**public_client, "package_revision": private_revision,
                        "client_binding_id": binding_id, "physical_artifact_id": physical,
                        "target_locator": str(active), "native_profile_root": str(project), "native_objects": [
                            {"object_id": "package:copilot:" + physical, "kind": "managed_package_directory",
                             "logical_name": name, "path": str(active), "managed_digest": managed, "protection_class": "managed"},
                            {"object_id": "copilot_project_plugin_registration:" + key, "kind": "copilot_project_plugin_registration",
                             "logical_name": key, "path": str(settings), "managed_digest": registration_digest, "protection_class": "managed"}],
                        "receipts": [{"operation_id": "unit-owned-install", "sequence": 1, "mutation_type": "directory_swap",
                            "client_binding_id": binding_id, "active_path": str(active), "after_digest": managed, "phase": "committed",
                            "environment_authority": {"environment_id": "project-default", "alias": item["name"],
                                "client_id": "copilot", "expected_action": "install", "source_key": source_key}}]}
                    private = {"schema_version": 5, "installations": [{"installation_id": uid, "declared_name": name,
                        "origin_mode": "direct", "source": {"stable_source_key": source_key,
                            "source_binding_id": "src_" + source_hash[:24], "repository": item["repo"],
                            "package_subpath": git["path"], "resolved_revision": item["ref"], "tree_digest": revision["tree_digest"]},
                        "package": {"format_id": "agent-plugins/1.0.0", "declared_name": name,
                            "manifest_digest": revision["manifest_digest"], "inventory": {"skills": [item["name"]], "mcp_present": False}},
                        "clients": {binding_id: client}}], "environment_receipts": [{"receipt_id": "unit-owned-environment",
                            "environment_id": "project-default", "alias": item["name"], "client_id": "copilot",
                            "installation_id": uid, "client_binding_id": binding_id, "source_key": source_key,
                            "package_digest": revision["tree_digest"], "desired_action": "install", "phase": "committed"}]}
                    (active / "plugin.json").write_text(json.dumps({
                        "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json", "name": name}))
                    home = Path(env["HOME"])
                    (home / ".copilot/logs").mkdir()
                    (home / ".copilot/config.json").write_text(json.dumps({"trustedFolders": [str(project)]}))
                else:
                    client = next(iter(private["installations"][0]["clients"].values()))
                    client.update(activation=public_client["activation"], authentication=public_client["authentication"])
                path = project / ".uap/state-v2.json"
                content = json.dumps(private)
                if not path.exists() or path.read_text() != content:
                    path.write_text(content)

            def publish(value):
                settings.parent.mkdir(parents=True, exist_ok=True)
                candidate = settings.with_suffix(".unit-pending")
                candidate.write_text(json.dumps(value), encoding="utf-8")
                os.replace(candidate, settings)

            if initial is not None:
                publish(initial)

            def fake_call(argv, env, cwd, timeout=105, *, capture_full=False):
                self.assertEqual(cwd, project)
                if argv[0] == audit.GIT_EXECUTABLE:
                    self.assertFalse(capture_full)
                    self.assertEqual(argv[1:2], ["-c"])
                    self.assertEqual(argv[-2:], ["init", "--quiet"])
                    self.assertTrue(argv[2].startswith("core.hooksPath=" + str(case)))
                    self.assertEqual(env["GIT_CONFIG_NOSYSTEM"], "1")
                    self.assertTrue(Path(env["GIT_CONFIG_GLOBAL"]).is_relative_to(case))
                    state["git_calls"] += 1
                    (project / ".git").mkdir()
                    return {"exit_code": 0, "timeout": False, "stdout_tail": "", "stderr_tail": ""}
                self.assertTrue(capture_full)
                state["calls"].append(argv[1])
                result = {"schema_version": 1, "command": argv[1], "result": "success"}
                if argv[1] == "skills":
                    state["add_count"] += 1
                    repeated = state["add_count"] == 2
                    if not repeated:
                        skill.parent.mkdir(parents=True)
                        skill.write_bytes(body + b"first add changed the selected Skill\n"
                                          if mutation == "first-add-restored-skill" else body)
                        (project / "uap.toml").write_text("schema_version = 1\n[dependencies]\n", encoding="utf-8")
                        raw_lock = json.loads(json.dumps(lock))
                        if mutation == "missing-lock-normalizer":
                            raw_lock["packages"][0]["source"]["git"].pop("normalizer")
                        (project / "uap.lock").write_text(json.dumps(raw_lock), encoding="utf-8")
                        publish(document)
                        state["installed"] = True
                        if mutation == "add-disabled":
                            publish({**document, "enabledPlugins": {name + "@" + marketplace: False}})
                        if mutation == "add-numeric-enabled":
                            publish({**document, "enabledPlugins": {name + "@" + marketplace: 1}})
                        if mutation == "add-wrong-directory":
                            publish({**document, "extraKnownMarketplaces": {marketplace: {
                                "source": {"source": "directory", "path": directory + "-reminted"}}}})
                    elif mutation == "repeat-atomic-same-bytes":
                        publish(document)
                    elif mutation == "repeat-same-inode-write":
                        previous = settings.stat()
                        settings.write_text(json.dumps(document), encoding="utf-8")
                        os.utime(settings, ns=(previous.st_atime_ns, previous.st_mtime_ns - 10_000_000_000))
                        current = settings.stat()
                        self.assertEqual((current.st_dev, current.st_ino), (previous.st_dev, previous.st_ino))
                        self.assertNotEqual(current.st_mtime_ns, previous.st_mtime_ns)
                    elif mutation == "repeat-managed-file":
                        (active / "foreign-created-on-repeat").write_text("not runtime state", encoding="utf-8")
                    elif mutation == "repeat-restored-skill":
                        skill.write_bytes(body + b"repeat add changed the selected Skill\n")
                    result.update(command="skills add", status="succeeded", scope="project", scope_selection_reason="explicit",
                                  readiness=readiness[int(repeated)],
                                  next_actions=[] if readiness[int(repeated)] == "ready" else [{"code": "verify_native"}],
                                  items=[{"alias": item["name"], "candidateId": "sha256:" + "f" * 64,
                                          "targetId": "copilot", "status": "unchanged" if repeated else "succeeded",
                                          "destinationPath": str(active)}])
                    if mutation == "repeat-candidate" and repeated:
                        result["items"][0]["candidateId"] = "sha256:" + "e" * 64
                    if mutation == "ready-prepared-binding":
                        binding["clients"][0].update(activation="prepared", authentication="not_checked")
                    elif readiness[int(repeated)] == "needs_action":
                        binding["clients"][0].update(activation="prepared", authentication="not_checked")
                    else:
                        binding["clients"][0].update(activation="active", authentication="not_required")
                    publish_private(env)
                elif argv[1] == "remove":
                    state["remove_selector"] = argv[2]
                    self.assertEqual(argv[2], item["name"] if mutation == "missing-lock-normalizer" else uid)
                    shutil.rmtree(active)
                    (project / "uap.lock").write_text('{"lock_version":1,"packages":[]}', encoding="utf-8")
                    private["installations"][0]["clients"] = {}
                    private["environment_receipts"] = []
                    (project / ".uap/state-v2.json").write_text(json.dumps(private))
                    state["installed"] = False
                    if mutation != "retained-pair":
                        publish(empty)  # Real adapter removal retains the empty maps by atomic publication.
                    if mutation == "marketplace-half":
                        publish({**empty, "extraKnownMarketplaces": document["extraKnownMarketplaces"]})
                    elif mutation == "enabled-half":
                        publish({**empty, "enabledPlugins": document["enabledPlugins"]})
                    elif mutation == "disabled-pair":
                        publish({**document, "enabledPlugins": {name + "@" + marketplace: False}})
                    elif mutation == "reminted-registration":
                        publish({"extraKnownMarketplaces": {"agentplugins-reminted": {"source": {
                            "source": "directory", "path": directory + "-reminted"}}},
                            "enabledPlugins": {name + "@agentplugins-reminted": True}})
                    elif mutation == "remove-duplicate":
                        settings.write_text('{"enabledPlugins":{},"enabledPlugins":{}}', encoding="utf-8")
                    elif mutation == "remove-nonfinite":
                        settings.write_text('{"enabledPlugins":{"other":1e999}}', encoding="utf-8")
                    elif mutation == "remove-symlink":
                        settings.unlink()
                        settings.symlink_to(project / "missing-settings")
                    elif mutation == "remove-parent-substitution":
                        settings.parent.rename(project / ".github/replaced-copilot-unit")
                        publish(empty)
                    elif mutation == "skill-symlink":
                        skill.parent.mkdir(parents=True)
                        skill.symlink_to(project / "unmanaged")
                    elif mutation == "native-residue":
                        (case / "home/.copilot/agent-registry.json").write_text(
                            '{"skills":{"frontend-design":{}}}', encoding="utf-8")
                elif argv[1] == "list":
                    entries = [json.loads(json.dumps(binding))] if state["installed"] else []
                    if state["installed"] and state["add_count"] == 1:
                        if mutation == "first-list-skill":
                            skill.write_bytes(body + b"first list changed the selected Skill\n")
                        elif mutation == "first-add-restored-skill":
                            skill.write_bytes(body)
                    if state["installed"] and state["add_count"] == 2:
                        if mutation == "repeat-restored-skill":
                            skill.write_bytes(body)
                        if mutation == "repeat-uuid":
                            entries[0]["installation_id"] = "1" * 8 + "-1111-1111-1111-" + "1" * 12
                        elif mutation == "repeat-source":
                            entries[0]["source"] += "-reminted"
                        elif mutation == "repeat-name":
                            entries[0]["name"] += "-reminted"
                        elif mutation == "repeat-revision":
                            entries[0]["clients"][0]["package_revision"]["tree_digest"] = "sha256:" + "d" * 64
                    if not state["installed"]:
                        if mutation in ("same-source-new-uuid", "same-name-new-source", "all-reminted"):
                            reminted = json.loads(json.dumps(binding))
                            reminted["installation_id"] = "1" * 8 + "-1111-1111-1111-" + "1" * 12
                            if mutation != "same-name-new-source":
                                reminted["name"] = "other-generated-name"
                            if mutation != "same-source-new-uuid":
                                reminted["source"] = "example/other/skills/other"
                            entries = [reminted]
                        elif mutation == "post-list-settings":
                            publish(document)
                        elif mutation == "post-list-skill":
                            skill.parent.mkdir(parents=True)
                            skill.write_bytes(body)
                        elif mutation == "post-list-foreign":
                            (project / "foreign-untouched.txt").write_text("changed by list", encoding="utf-8")
                    result["data"] = {"installations": entries}
                full = json.dumps(result)
                if argv[1] == "skills" and (mutation == "duplicate-public-add" or
                        (mutation == "duplicate-public-repeat" and state["add_count"] == 2)):
                    full = full[:-1] + ',"readiness":"ready"}'
                return {"exit_code": 0, "timeout": False, "stdout_tail": full[-1800:], "stderr_tail": "",
                        "stdout_full": full, "stderr_full": "", "_json": result}

            def probe(argv, cwd, env, output, label, **kwargs):
                self.assertEqual(cwd, project)
                self.assertTrue((project / ".git").is_dir())
                self.assertEqual(argv, ["/inert/copilot", argv[1], "list", "--json"])
                self.assertIn(argv[1], ("plugin", "skill"))
                self.assertEqual(env["COPILOT_HOME"], str(case / "home/.copilot"))
                self.assertEqual(kwargs["timeout"], 30)
                self.assertIs(kwargs["memory_only"], True)
                self.assertTrue(0 < kwargs["limit"] <= 1 << 20)
                state["probes"].append(label)
                catalog = []
                if state["installed"]:
                    if argv[1] == "plugin":
                        catalog = [{"name": name, "marketplace": marketplace, "version": "0.0.0",
                                    "enabled": True, "source": "live", "installedFrom": str(active)}]
                    else:
                        catalog = [{"name": item["name"], "description": "inert unit only", "source": "plugin",
                                    "path": str(skill.parent), "enabled": True}]
                stdout, stderr = json.dumps(catalog).encode(), b""
                return ({"argv": argv, "cwd": str(cwd), "exit": 0, "error": None,
                         "stdout_bytes": len(stdout), "stderr_bytes": 0,
                         "stdout_sha256": hashlib.sha256(stdout).hexdigest(),
                         "stderr_sha256": hashlib.sha256(stderr).hexdigest()}, stdout, stderr)

            with patch.object(audit, "call", side_effect=fake_call), \
                 patch.object(audit, "COPILOT_CATALOG_PROBE", side_effect=probe), \
                 patch.dict(audit.AGENT_BINARIES, {"copilot": "/inert/copilot"}, clear=True):
                result = audit.do_case("/unused/unit-agentplugins", "copilot", "skill", item, 0, runroot, {})
            if state["remove_selector"] is not None:
                self.assertEqual(state["remove_selector"], item["name"] if mutation == "missing-lock-normalizer" else uid)
            return result, state

    def test_raw_skill_without_registration_binding_never_passes_but_still_cleans(self):
        result, state = self.run_case("missing-lock-normalizer")
        self.assertIsNone(result["copilot_project_skill_registration"]["binding"])
        self.assertNotEqual(result["status"], "passed")
        self.assertFalse(result["repeat_verified"])
        self.assertFalse(result["removal_verified"])
        self.assertIsNotNone(state["remove_selector"])
        self.assertEqual(state["calls"], ["skills", "list", "skills", "list", "remove", "list"])

    def test_atomic_empty_settings_cleanup_and_unchanged_repeat(self):
        for initial in (None, {}, {"extraKnownMarketplaces": {}, "enabledPlugins": {}}):
            with self.subTest(initial=initial):
                result, state = self.run_case(initial=initial)
                self.assertEqual(result["status"], "passed")  # Inert wiring verdict only.
                self.assertTrue(result["removal_verified"])
                self.assertTrue(result["repeat_verified"])
                self.assertTrue(result["repeat_project_unchanged"])
                self.assertEqual(Path(result["skill_path"]).parts[:4], (".uap", "managed", "clients", "copilot"))
                proof = result["copilot_project_skill_registration"]
                self.assertEqual([proof[key] for key in ("added", "repeated", "removed")], [True] * 3)
                self.assertEqual(proof["public_ready"], {"add": True, "repeat": True})
                captures = proof["captures"]
                self.assertEqual(set(captures), {"before", "after-add", "after-list", "repeat-add", "repeat-list",
                                               "after-remove", "after-remove-list"})
                self.assertEqual(captures["after-add"], captures["repeat-list"])
                self.assertEqual(captures["after-remove"], captures["after-remove-list"])
                self.assertEqual(captures["after-add"]["identity"][0], captures["after-remove"]["identity"][0])
                self.assertNotEqual(captures["after-add"]["identity"][1], captures["after-remove"]["identity"][1])
                self.assertEqual(captures["after-remove"]["status"], "observed")
                self.assertFalse(any(key.startswith("_") for capture in captures.values() for key in capture))
                self.assertEqual(state["calls"], ["skills", "list", "skills", "list", "remove", "list"])
                self.assertEqual(state["git_calls"], 1)
                self.assertEqual(len(state["probes"]), 6)
                self.assertEqual(result["copilot_project_skill_native"],
                                 {"after-add": True, "repeat-add": True, "after-remove": True})
                self.assertEqual(result["copilot_project_skill_proof"]["owner"]["installation_id"],
                                 state["remove_selector"])

    def test_first_list_cannot_replace_the_pinned_skill_bytes(self):
        result, _ = self.run_case("first-list-skill")
        self.assertFalse(result["skill_bytes_match"])
        self.assertNotEqual(result["status"], "passed")

    def test_first_list_cannot_hide_a_first_add_skill_rewrite(self):
        result, _ = self.run_case("first-add-restored-skill")
        self.assertFalse(result["skill_bytes_match"])
        self.assertNotEqual(result["status"], "passed")

    def test_repeat_list_cannot_hide_a_repeat_add_skill_rewrite(self):
        # Restoring the bytes during list cannot restore held file custody.
        # The combined observer stops before another native child or cleanup.
        with self.assertRaisesRegex(RuntimeError, "whole Project Skill custody changed") as caught:
            self.run_case("repeat-restored-skill")
        self.assertEqual(self.last_registration_state["calls"], ["skills", "list", "skills", "list"])
        self.assertIsNone(self.last_registration_state["remove_selector"])
        self.assertEqual(len(self.last_registration_state["probes"]), 2)
        captures = caught.exception.copilot_project_skill_proof["catalogs"]
        self.assertEqual(set(captures), {"after-add"})
        self.assertEqual(len(captures["after-add"]), 2)

    def test_retained_partial_disabled_or_reminted_registration_rejects_cleanup(self):
        for mutation in ("retained-pair", "marketplace-half", "enabled-half", "disabled-pair", "reminted-registration",
                         "remove-duplicate", "remove-nonfinite", "post-list-settings", "skill-symlink",
                         "post-list-skill", "native-residue", "post-list-foreign", "remove-parent-substitution"):
            with self.subTest(mutation=mutation):
                if mutation == "remove-parent-substitution":
                    # A replaced settings parent now fails the held root guard,
                    # before any after-remove native observation can qualify it.
                    with self.assertRaisesRegex(RuntimeError, "whole Project Skill root custody changed") as caught:
                        self.run_case(mutation)
                    self.assertEqual(self.last_registration_state["calls"],
                                     ["skills", "list", "skills", "list", "remove", "list"])
                    self.assertEqual(len(self.last_registration_state["probes"]), 4)
                    self.assertNotIn("after-remove", caught.exception.copilot_project_skill_proof["catalogs"])
                    continue
                result, _ = self.run_case(mutation)
                self.assertEqual(result["status"], "cleanup-failed")
                if mutation != "post-list-foreign":
                    self.assertFalse(result["removal_verified"])

    def test_reminted_public_source_name_or_uuid_rejects_cleanup(self):
        for mutation in ("same-source-new-uuid", "same-name-new-source", "all-reminted"):
            with self.subTest(mutation=mutation):
                result, _ = self.run_case(mutation)
                self.assertEqual(result["status"], "cleanup-failed")
                self.assertFalse(result["removal_verified"])
                if mutation == "same-source-new-uuid":
                    self.assertTrue(result["post_remove_identity_registered"])

    def test_repeat_replacement_binding_or_source_changes_never_qualify(self):
        for mutation in ("repeat-atomic-same-bytes", "repeat-same-inode-write", "repeat-managed-file",
                         "repeat-uuid", "repeat-source", "repeat-name", "repeat-revision",
                         "add-disabled", "add-numeric-enabled", "add-wrong-directory"):
            with self.subTest(mutation=mutation):
                if mutation in ("add-disabled", "add-numeric-enabled", "add-wrong-directory"):
                    # An invalid initial registration cannot authorize the
                    # private observer or subsequent public/native children.
                    result, state = self.run_case(mutation)
                    self.assertNotEqual(result["status"], "passed")
                    self.assertEqual(result["copilot_project_skill_proof"]["status"],
                                     "unqualified-whole-project-skill-owner")
                    self.assertIsNone(result["copilot_project_skill_native"])
                    self.assertFalse(result["repeat_verified"])
                    self.assertFalse(result["removal_verified"])
                    self.assertEqual(state["calls"], ["skills", "list"])
                    self.assertFalse(state["probes"])
                    self.assertIsNone(state["remove_selector"])
                    continue
                if mutation == "repeat-managed-file":
                    with self.assertRaisesRegex(RuntimeError, "whole Project Skill custody changed") as caught:
                        self.run_case(mutation)
                    self.assertEqual(len(caught.exception.copilot_project_skill_proof["catalogs"]["after-add"]), 2)
                    self.assertEqual(self.last_registration_state["calls"], ["skills", "list", "skills", "list"])
                    self.assertIsNone(self.last_registration_state["remove_selector"])
                    self.assertEqual(len(self.last_registration_state["probes"]), 2)
                    continue
                if mutation in ("repeat-uuid", "repeat-source", "repeat-name", "repeat-revision"):
                    # A fresh public/private owner disagreement is a hard
                    # ownership refusal; do not issue remove against a remint.
                    with self.assertRaisesRegex(ValueError, "whole Project Skill ownership is unresolved"):
                        self.run_case(mutation)
                    self.assertEqual(self.last_registration_state["calls"], ["skills", "list", "skills", "list"])
                    self.assertIsNone(self.last_registration_state["remove_selector"])
                    self.assertEqual(len(self.last_registration_state["probes"]), 2)
                    continue
                result, _ = self.run_case(mutation)
                self.assertEqual(result["status"], "repeat-add-unqualified")
                self.assertFalse(result["repeat_verified"])
                self.assertTrue(result["removal_verified"])

    def test_ready_needs_source_receipts_and_needs_action_stays_non_native(self):
        for readiness in (("needs_action", "needs_action"), ("ready", "needs_action"), ("needs_action", "ready")):
            with self.subTest(readiness=readiness):
                result, _ = self.run_case(readiness=readiness)
                self.assertEqual(result["status"], "incomplete-native-proof")
                self.assertTrue(result["removal_verified"])
                self.assertTrue(result["repeat_verified"])
        for mutation in ("repeat-candidate", "ready-prepared-binding", "duplicate-public-add", "duplicate-public-repeat"):
            with self.subTest(mutation=mutation):
                if mutation.startswith("duplicate-public-"):
                    # Strict full-JSON rejection must remain a typed ownership
                    # refusal, before a native probe for the malformed phase.
                    with self.assertRaisesRegex(ValueError, "whole Project Skill ownership is unresolved"):
                        self.run_case(mutation)
                    repeated = mutation == "duplicate-public-repeat"
                    self.assertEqual(self.last_registration_state["calls"],
                                     ["skills", "list"] * (2 if repeated else 1))
                    self.assertEqual(len(self.last_registration_state["probes"]), 2 if repeated else 0)
                    self.assertIsNone(self.last_registration_state["remove_selector"])
                    continue
                result, _ = self.run_case(mutation)
                self.assertEqual(result["status"], "incomplete-native-proof")
                self.assertTrue(result["removal_verified"])

    def test_settings_reader_rejects_unsafe_missing_leaf_and_malformed_documents(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            project = case / "project"
            settings = project / ".github/copilot/settings.local.json"
            settings.parent.mkdir(parents=True)
            other = case / "other"
            other.mkdir()
            settings.parent.rmdir()
            settings.parent.symlink_to(other, target_is_directory=True)
            self.assertEqual(audit.copilot_project_settings_capture(project, case)["status"], "unqualified")
            settings.parent.unlink()
            settings.parent.mkdir()
            original_lstat = Path.lstat
            def reparse_parent(path, *args, **kwargs):
                info = original_lstat(path, *args, **kwargs)
                if path == settings.parent:
                    return SimpleNamespace(st_mode=info.st_mode, st_file_attributes=0x400, st_reparse_tag=0xA0000003)
                return info
            with patch.object(Path, "lstat", reparse_parent):
                self.assertEqual(audit.copilot_project_settings_capture(project, case)["status"], "unqualified")
            for body in ('{"enabledPlugins":{},"enabledPlugins":{}}', '{"enabledPlugins":{"x":NaN}}',
                         '{"enabledPlugins":{"x":1e999}}', '', '[]', '{"unexpected":{}}'):
                with self.subTest(body=body):
                    settings.write_text(body, encoding="utf-8")
                    self.assertEqual(audit.copilot_project_settings_capture(project, case)["status"], "unqualified")
            settings.unlink()
            settings.symlink_to(other / "absent")
            self.assertEqual(audit.copilot_project_settings_capture(project, case)["status"], "unqualified")
        with self.assertRaisesRegex(ValueError, "ancestor was redirected"):
            self.run_case("remove-symlink")
        with self.assertRaisesRegex(ValueError, "fixture is not safely empty"):
            self.run_case(initial={"enabledPlugins": {"foreign": True}})
