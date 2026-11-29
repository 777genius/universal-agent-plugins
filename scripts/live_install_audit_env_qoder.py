"""Qoder Prepared routing and bounded native diagnostic contracts."""
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import platform
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class QoderPreparedRoutingContracts(unittest.TestCase):
    def test_prepared_proof_cannot_route_another_target_kind_or_host(self):
        audit = load_audit()
        self.assertIsNone(audit.QODER_PREPARED_AUDIT)
        with TemporaryDirectory() as temporary, patch.object(audit, "call") as command:
            root = Path(temporary)
            for target, kind in (("pi", "skill"), ("qoder", "plugin")):
                with self.subTest(target=target, kind=kind), self.assertRaises(ValueError):
                    audit.do_case("/inert/uap", target, kind, {}, 0, root, {}, qoder_prepared=True)
            with patch.object(audit.sys, "platform", "win32"), self.assertRaises(ValueError):
                audit.do_case("/inert/uap", "qoder", "skill", {}, 0, root, {}, qoder_prepared=True)
            command.assert_not_called()
            self.assertEqual(list(root.iterdir()), [])


@unittest.skipUnless(sys.platform == "linux" and platform.machine() == "x86_64",
                     "Qoder diagnostic transport is Linux x86_64 only")
class QoderSkillDiagnosticTests(unittest.TestCase):
    """Inert public/native transports exercise the real diagnostic; never native proof."""

    def run_case(self, mutation=None, version=None, budget=False):
        import shutil
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            runroot = Path(temporary).resolve()
            case, project = runroot / "skill-00", runroot / "skill-00/project"
            package = runroot / "inert-unit-npm-package"
            bodies = {"package.json": b'{"name":"inert-unit-only"}\n',
                      "bundle/qoder-npm-dispatcher.cjs": b"// inert unit dispatcher; never executed\n",
                      "bundle/qodercli.js": b"// inert unit source; never executed\n"}
            pins = {}
            for relative, content in bodies.items():
                path = package / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(content)
                pins[relative] = (len(content), hashlib.sha256(content).hexdigest())
            executable = package / "bundle/qoder-npm-dispatcher.cjs"
            executable.chmod(0o755)
            if mutation == "wrong-source-pin":
                (package / "bundle/qodercli.js").write_bytes(b"coherent version is not a source pin\n")
            audit.AGENT_BINARIES["qoder"] = str(executable)
            name, uid = "frontend-design", "4f0c9c5f-f4d7-4e73-b7d9-6b97dc485ebb"
            body = b"---\nname: frontend-design\ndescription: inert unit only\n---\n"
            item = {"repo": "anthropics/skills", "name": name, "folder": name,
                    "ref": "ca45fc496a3436251f191354091d557da31c15b5",
                    "skill_md_git_blob_sha1": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()}
            item["source"] = f'https://github.com/{item["repo"]}/tree/{item["ref"]}/skills/{name}'
            generated = "skill-b0a5b0253f26020d7acb797250495459c1bd758fe440530b3db1347e"
            managed = project / ".uap/managed/clients/qoder" / (generated[:51] + "-81a740412153")
            native = project / ".qoder/skills" / name
            revision = {"resolved_revision": item["ref"], "tree_digest": "sha256:" + "b" * 64,
                        "manifest_digest": "sha256:" + "c" * 64}
            binding = {"name": generated, "installation_id": uid,
                       "source": "anthropics/skills/skills/frontend-design",
                       "clients": [{"client_id": "qoder", "scope": "project", "policy": "allowed",
                                    "materialization": "materialized", "verification": "installation_verified",
                                    "activation": "prepared", "authentication": "not_checked",
                                    "package_revision": revision}]}
            locked = {"lock_version": 1, "packages": [{"alias": name, "targets": ["qoder"],
                      "tree_digest": revision["tree_digest"], "manifest_digest": revision["manifest_digest"],
                      "source": {"git": {"kind": "skill", "skill": name, "repository": item["repo"],
                                         "commit": item["ref"], "path": "skills/" + name}}}]}
            state = {"installed": False, "add_count": 0, "remove_count": 0, "native": [], "streams": {}}

            def public(argv, env, cwd, timeout=120, **kwargs):
                self.assertEqual(cwd, project)
                if argv[1:3] == ["skills", "add"]:
                    state["add_count"] += 1
                    if not state["installed"]:
                        for destination in (managed / "skills" / name, native):
                            destination.mkdir(parents=True)
                            (destination / "SKILL.md").write_bytes(body)
                        (project / "uap.toml").write_text("# inert desired source\n")
                        (project / "uap.lock").write_text(json.dumps(locked))
                        state["installed"] = True
                    result = {"command": "skills add", "readiness": "needs_action", "next_actions": [{"kind": "verify_native"}]}
                elif argv[1] == "list":
                    result = {"data": {"installations": [binding] if state["installed"] else []}}
                elif argv[1] == "remove":
                    state["remove_count"] += 1
                    self.assertEqual(argv[2], name)  # Preserve the existing Qoder public cleanup selector.
                    shutil.rmtree(managed)
                    shutil.rmtree(native)
                    (project / "uap.lock").write_text('{"lock_version":1,"packages":[]}')
                    state["installed"] = False
                    result = {"status": "succeeded"}
                else:
                    self.fail("Unexpected public child: " + repr(argv))
                return {"exit_code": 0, "timeout": False, "stdout_tail": json.dumps(result),
                        "stderr_tail": "", "_json": result}

            def probe(argv, cwd, env, output, label, **kwargs):
                phase = label.removeprefix("qoder-skill-diagnostic-")
                self.assertIn(phase, ("before", "add", "repeat", "remove"))
                self.assertEqual(argv, [str(executable), "--config-dir", str(case / "qoder-probe/home/.qoder"), "skills", "list"])
                self.assertEqual(cwd, project)
                self.assertEqual(output, case)
                self.assertEqual(kwargs, {"timeout": 30, "limit": 1 << 20, "memory_only": True})
                self.assertEqual(env["QODER_CONFIG_DIR"], str(case / "qoder-probe/home/.qoder"))
                self.assertNotIn("QODER_PERSONAL_ACCESS_TOKEN", env)
                state["native"].append(phase)
                if mutation == "probe-profile-write":
                    self.assertNotEqual(env["HOME"], str(case / "home"))
                    self.assertNotEqual(env["TEMP"], str(case / "tmp"))
                    held_home = audit.scoped_snapshot((case / "home",))
                    runtime = Path(env["QODER_CONFIG_DIR"]) / "runtime-state"
                    runtime.write_text("ordinary diagnostic runtime state\n")
                    self.assertEqual(audit.scoped_snapshot((case / "home",)), held_home)
                    self.assertFalse(any((case / "tmp").iterdir()))
                stdout = b"Discovered Agent Skills:\n\nforeign-neighbor [Enabled]\n  Description: unrelated\n"
                if phase in ("add", "repeat"):
                    stdout += (name + " [Disabled]\n  Description: inert unit only\n  When to use: unit\n"
                               "  Model:       inherit\n  Tools:       Read\n  Location:    " + str(native / "SKILL.md") + "\n\n").encode()
                stderr = b"unit capture \x00\xff\n"
                if mutation == "before-cache" and phase == "before":
                    (case / "home/.qoder/unknown-cache").write_bytes(b"unqualified runtime delta")
                if mutation == "repeat-owned" and phase == "repeat":
                    (native / "SKILL.md").write_bytes(body + b"unqualified native write\n")
                if mutation == "symlink-parent" and phase == "add":
                    skills = project / ".qoder/skills"
                    skills.rename(project / ".qoder/original-skills")
                    skills.symlink_to(runroot / "nonexistent-outside")
                if mutation == "profile-replaced" and phase == "add":
                    profile = case / "qoder-probe/home/.qoder"
                    profile.rename(case / "home/original-qoder")
                    profile.mkdir()
                if mutation == "pin-replaced" and phase == "before":
                    source = package / "bundle/qodercli.js"
                    candidate = source.with_suffix(".new")
                    candidate.write_bytes(source.read_bytes())
                    candidate.replace(source)
                record = {"probe": label, "argv": argv, "cwd": str(cwd), "error": None,
                          "exit": 0, "elapsed_seconds": 0.001,
                          **{key + "_bytes": len(value) for key, value in (("stdout", stdout), ("stderr", stderr))},
                          **{key + "_sha256": hashlib.sha256(value).hexdigest()
                             for key, value in (("stdout", stdout), ("stderr", stderr))}}
                if mutation == "deadline":
                    record.update(error="probe exceeded deadline", exit=-9)
                if mutation == "output-limit":
                    record.update(error="probe exceeded output limit", exit=-9)
                if mutation == "record-count":
                    record["stdout_bytes"] += 1
                if mutation == "record-probe" and phase == "add":
                    record["probe"] = "qoder-skill-diagnostic-before"
                if mutation == "record-error-absent":
                    del record["error"]
                state["streams"][phase] = (stdout, stderr)
                return record, stdout, stderr

            globals_ = audit.QODER_SKILL_DIAGNOSTIC["QoderSkillDiagnostic"].__init__.__globals__
            overrides = {"PINS": pins, "ARCHIVE_SHA256": hashlib.sha256(b"inert unit archive only").hexdigest()}
            if budget:
                overrides["FILE_LIMIT"] = 8
            scandir = os.scandir
            @contextmanager
            def mutate_after_scan(directory):
                with scandir(directory) as entries:
                    yield entries
                if (mutation == "post-frame-root-create" and isinstance(directory, int)
                        and state["native"] == ["before"] and not state.get("root_changed")):
                    held, named = os.fstat(directory), case.stat()
                    if (held.st_dev, held.st_ino) == (named.st_dev, named.st_ino):
                        (case / "late-root-entry").write_bytes(b"created after root enumeration\n")
                        state["root_changed"] = True
            diagnostic = audit.QODER_SKILL_DIAGNOSTIC["QoderSkillDiagnostic"]
            frame = diagnostic._frame
            def frame_with_mutation(verifier):
                with patch.object(os, "scandir", side_effect=mutate_after_scan):
                    return frame(verifier)
            with patch.dict(globals_, overrides), patch.object(audit, "call", side_effect=public), \
                    patch.dict(audit.NATIVE_RESEARCH, {"run_probe": probe}), \
                    patch.object(diagnostic, "_frame", frame_with_mutation):
                try:
                    row = audit.do_case("/unused/agentplugins", "qoder", "skill", item, 0, runroot, {},
                                        client_version=version or {"status": "reported", "value": "1.1.81", "exit_code": 0})
                except audit.QODER_SKILL_DIAGNOSTIC["QoderDiagnosticCustodyError"] as error:
                    row = {"error": error, "qoder_skill_diagnostic": error.audit_evidence}
            return row, state

    def assert_unqualified(self, proof):
        self.assertTrue(proof["diagnostic_only"])
        self.assertTrue(proof["closed"])
        self.assertTrue(all(value is False for key, value in proof.items() if key.endswith("_qualified")))

    def test_four_real_diagnostic_phases_keep_prepared_and_raw_bytes(self):
        import base64
        row, state = self.run_case()
        self.assertEqual(row["status"], "incomplete-native-proof")
        self.assertTrue(row["repeat_verified"] and row["removal_verified"] and row["sentinels_preserved"])
        self.assertEqual(row["public_skill_ready"], {"after-add": False, "repeat-add": False})
        self.assertEqual(state["native"], ["before", "add", "repeat", "remove"])
        self.assertEqual(state["remove_count"], 1)
        proof = row["qoder_skill_diagnostic"]
        self.assert_unqualified(proof)
        self.assertEqual(proof["unexecuted_phases"], [])
        self.assertIn("project/.qoder/skills/foreign-neighbor/SKILL.md", proof["original_authority"])
        for observation in proof["observations"]:
            self.assertTrue(observation["capture_complete"])
            self.assertTrue(observation["case_changes"]["unchanged"])
            self.assertEqual((base64.b64decode(observation["stdout_base64"]),
                              base64.b64decode(observation["stderr_base64"])), state["streams"][observation["phase"]])

    def test_wrong_version_or_entrypoint_pin_does_not_invoke_native(self):
        for mutation, version in (("wrong-source-pin", None), (None, {"status": "reported", "value": "1.1.80", "exit_code": 0})):
            with self.subTest(mutation=mutation, version=version):
                row, state = self.run_case(mutation, version)
                self.assertEqual(state["native"], [])
                self.assertEqual(row["status"], "incomplete-native-proof")
                proof = row["qoder_skill_diagnostic"]
                self.assert_unqualified(proof)
                self.assertFalse(proof["entrypoint_pins_verified"])
                self.assertEqual(proof["unexecuted_phases"], ["before", "add", "repeat", "remove"])
                self.assertTrue(all(o["status"] == "unexecuted-prerequisites" for o in proof["observations"]))

    def test_deadline_output_limit_or_bad_record_retains_prefix_and_cleanup(self):
        for mutation in ("deadline", "output-limit", "record-count"):
            with self.subTest(mutation=mutation):
                row, state = self.run_case(mutation)
                self.assertEqual(state["remove_count"], 1)
                self.assertEqual(row["status"], "incomplete-native-proof")
                self.assert_unqualified(row["qoder_skill_diagnostic"])
                observations = row["qoder_skill_diagnostic"]["observations"]
                self.assertEqual(state["native"], ["before"])
                self.assertFalse(observations[0]["capture_complete"])
                self.assertEqual(observations[0]["stream_scope"], "retained-prefixes")
                self.assertTrue(all(o["status"] == "unexecuted-after-incomplete-capture"
                                    and not o["capture_complete"] for o in observations[1:]))
                self.assertEqual(row["qoder_skill_diagnostic"]["unexecuted_phases"], ["add", "repeat", "remove"])

    def test_replayed_phase_and_absent_error_cannot_describe_complete_capture(self):
        for mutation, phases in (("record-probe", ["before", "add"]),
                                 ("record-error-absent", ["before"])):
            with self.subTest(mutation=mutation):
                row, state = self.run_case(mutation)
                proof = row["qoder_skill_diagnostic"]
                self.assert_unqualified(proof)
                self.assertEqual(state["native"], phases)
                failed = proof["observations"][len(phases) - 1]
                self.assertFalse(failed["capture_record_consistent"])
                self.assertFalse(failed["capture_complete"])
                self.assertEqual(failed["stream_scope"], "retained-prefixes")
                self.assertEqual(state["remove_count"], 1)

    def test_probe_runtime_writes_use_separate_home_and_remain_in_diagnostic_evidence(self):
        row, state = self.run_case("probe-profile-write")
        proof = row["qoder_skill_diagnostic"]
        self.assert_unqualified(proof)
        self.assertEqual(state["native"], ["before", "add", "repeat", "remove"])
        self.assertTrue(row["repeat_verified"] and row["removal_verified"])
        self.assertEqual(row["native_file_delta"], 0)
        self.assertTrue(any(entry["path"] == "qoder-probe/home/.qoder/runtime-state"
                            for observation in proof["observations"]
                            for entry in observation["case_changes"]["entries"]))
        self.assertNotEqual(row["status"], "passed")

    def test_probe_writes_stay_observed_without_original_baseline_adoption(self):
        for mutation, phase, path in (("before-cache", "before", "home/.qoder/unknown-cache"),
                                     ("repeat-owned", "repeat", "project/.qoder/skills/frontend-design/SKILL.md")):
            with self.subTest(mutation=mutation):
                row, state = self.run_case(mutation)
                proof = row["qoder_skill_diagnostic"]
                self.assert_unqualified(proof)
                observation = next(o for o in proof["observations"] if o["phase"] == phase)
                self.assertFalse(observation["case_changes"]["unchanged"])
                self.assertIn(path, [entry["path"] for entry in observation["case_changes"]["entries"]])
                if mutation == "before-cache":
                    self.assertNotIn(path, proof["original_authority"])
                    self.assertGreater(row["native_file_delta"], 0)

    def test_changed_profile_parent_or_held_pin_retains_capture_and_refuses(self):
        for mutation in ("symlink-parent", "profile-replaced", "pin-replaced"):
            with self.subTest(mutation=mutation):
                row, state = self.run_case(mutation)
                self.assertIn("error", row)
                proof = row["qoder_skill_diagnostic"]
                self.assert_unqualified(proof)
                observation = proof["observations"][-1]
                self.assertEqual(observation["status"], "unqualified-custody")
                self.assertIn("stdout_base64", observation)
                self.assertEqual(state["remove_count"], 0)

    def test_bounded_frame_refuses_probe_without_native_or_status_promotion(self):
        row, state = self.run_case(budget=True)
        self.assertEqual(state["native"], [])
        self.assertEqual(state["remove_count"], 1)
        self.assertEqual(row["status"], "incomplete-native-proof")
        proof = row["qoder_skill_diagnostic"]
        self.assert_unqualified(proof)
        self.assertEqual(proof["unexecuted_phases"], ["before", "add", "repeat", "remove"])
        self.assertTrue(all(o["status"] == "unqualified-budget" and not o["capture_complete"]
                            for o in proof["observations"]))

    def test_case_root_changed_after_post_probe_enumeration_is_refused(self):
        row, state = self.run_case("post-frame-root-create")
        self.assertTrue(state["root_changed"])
        self.assertIn("error", row)
        proof = row["qoder_skill_diagnostic"]
        self.assert_unqualified(proof)
        observation = proof["observations"][-1]
        self.assertEqual(observation["status"], "unqualified-custody")
        self.assertIn("root changed during capture", observation["reason"])
        self.assertIn("stdout_base64", observation)
        self.assertNotIn("case_changes", observation)
        self.assertEqual(state["native"], ["before"])
        self.assertEqual(state["add_count"], 0)
