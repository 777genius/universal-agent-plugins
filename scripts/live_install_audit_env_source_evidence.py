"""Source provenance, immutable revision and public evidence contracts.

Collected once through the historical IsolatedClientEnvironmentTest class.
"""
import hashlib
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import Mock, patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class SourceEvidenceContracts:
    def test_signed_release_observation_only_exposes_public_allowlisted_fields(self):
        # BUG-025: diagnose revision drift without logging credentials.
        audit = load_audit()
        response = {"data": {"installations": [
            {"name": "atlassian", "source": "777genius/universal-agent-plugins/plugins/atlassian",
             "api_key": "secret-from-account",
             "directory": {"recorded_distribution": "777genius/atlassian",
                           "recorded_revision": "a" * 40,
                           "recorded_release_sequence": 1,
                           "private_config": "secret"},
             "clients": [
                 {"client_id": "codex",
                  "package_revision": {
                      "resolved_revision": "b" * 40, "release_sequence": 1,
                      "tree_digest": "sha256:" + "c" * 64,
                      "manifest_digest": "sha256:" + "d" * 64,
                      "credential": "secret"}},
                 {"client_id": "claude",
                  "package_revision": {"credential": "other-secret"}},
             ]}
        ]}}
        observed = audit.signed_release_public_observation(
            response, "atlassian", "codex")
        self.assertEqual(len(observed), 1)
        self.assertEqual(observed[0]["source"], "777genius/universal-agent-plugins/plugins/atlassian")
        self.assertEqual(observed[0]["resolved_revision"], "b" * 40)
        self.assertNotIn("secret", repr(observed))
        response["data"]["installations"][0]["source"] = (
            "https://alice:secret@host.invalid/private")
        observed = audit.signed_release_public_observation(
            response, "atlassian", "codex")
        self.assertIsNone(observed[0]["source"])
        self.assertEqual(audit.signed_release_public_observation(
            response, "atlassian", "grok"), [])


    def test_public_target_states_select_only_owned_target_and_project_finite_enums(self):
        audit = load_audit()
        selected = {"client_id": "kiro", "materialization": "materialized",
                    "activation": "prepared", "authentication": "auth_pending",
                    "policy": "allowed", "verification": "package_validated",
                    "path": "/private/account", "credential": "password=private"}
        response = {"data": {"installations": [
            {"name": "foreign-private", "clients": [dict(selected, activation="failed")]},
            {"name": "owned-private", "installation_id": "private-id", "clients": [
                dict(selected, client_id="claude", activation="failed"), selected]},
        ]}}
        original = json.dumps(response, sort_keys=True)
        observed = audit.public_target_state_observation(response, "owned-private", "kiro")
        expected = {key: selected[key] for key in
                    ("materialization", "activation", "authentication", "policy", "verification")}
        self.assertEqual(observed, {"status": "observed", "selected_installations": 1,
                                   "selected_bindings": 1, "invalid_rows": 0,
                                   "states": [expected], "truncated": False})
        self.assertNotIn("private", json.dumps(observed))
        self.assertNotIn("credential", json.dumps(observed))
        self.assertEqual(json.dumps(response, sort_keys=True), original)
        self.assertEqual(audit.failed_case_diagnostics(
            {"public_target_states": {"after-add": observed}}),
            {"public_target_states": {"after-add": observed}})

    def test_unqualified_skill_source_remains_visible_without_qualifying_its_binding(self):
        for failed_phase in ('after-add', 'repeat-add'):
            for verification in ('package_validated', 'failed'):
                with self.subTest(phase=failed_phase, verification=verification), TemporaryDirectory() as temp:
                    audit = load_audit()
                    root = Path(temp).resolve()
                    project = root / 'skill-00/project'
                    skill = project / '.gemini/skills/owned-test/SKILL.md'
                    body = b'---\nname: owned-test\ndescription: selected fixture\n---\n'
                    item = {'name': 'owned-test', 'repo': 'example/skills', 'folder': 'owned-test',
                            'source': 'unused', 'skill_md_git_blob_sha1': hashlib.sha1(
                                b'blob ' + str(len(body)).encode() + b'\0' + body).hexdigest()}
                    source = 'example/skills/skills/owned-test'
                    operations, rejected = [], []

                    def perform(argv, env, cwd, timeout=105):
                        operation = argv[2] if argv[1] == 'skills' else argv[1]
                        operations.append(operation)
                        response = {'readiness': 'ready', 'next_actions': []}
                        if operation == 'add':
                            skill.parent.mkdir(parents=True, exist_ok=True)
                            skill.write_bytes(body)
                            (project / 'uap.toml').write_text('owned-test')
                            (project / 'uap.lock').write_text('owned-test')
                        elif operation == 'remove':
                            skill.unlink()
                            skill.parent.rmdir()
                            (project / 'uap.lock').unlink()
                        elif operation == 'list':
                            invalid = operations.count('list') == (1 if failed_phase == 'after-add' else 2)
                            state = {'client_id': 'gemini', 'materialization': 'materialized',
                                     'activation': 'active', 'authentication': 'not_required', 'policy': 'allowed',
                                     'verification': verification if invalid else 'installation_verified'}
                            selected = {'installation_id': 'selected-id', 'name': 'skill-generated-name',
                                        'source': source, 'clients': [state]}
                            neighbor = dict(selected, installation_id='other-id', source=source + '-other',
                                            clients=[dict(state, verification='not_run')])
                            response = {'data': {'installations': [] if 'remove' in operations else
                                                 [selected, neighbor]}}
                            if invalid:
                                rejected.append(response)
                        return {'exit_code': 0, 'stdout_tail': '', 'stderr_tail': '',
                                'timeout': False, '_json': response}

                    with (patch.object(audit, 'call', side_effect=perform),
                          patch.object(audit, 'locked_skill_is_pinned',
                                       side_effect=lambda *a: (project / 'uap.lock').exists())):
                        row = audit.do_case('/inert/uap', 'gemini', 'skill', item, 0, root, {})
                    self.assertEqual(len(rejected), 1)
                    self.assertEqual(audit.matching_installations(
                        rejected[0], item['name'], 'gemini', 'skill', item), [])
                    state = row['public_target_states'][failed_phase]
                    self.assertEqual((state['selected_installations'], state['selected_bindings']), (1, 1))
                    self.assertEqual([v['verification'] for v in state['states']], [verification])
                    self.assertNotEqual(row['status'], 'passed')
                    self.assertFalse(row['repeat_verified'])
                    self.assertEqual(row['repeat_installation_ids'], [])
                    self.assertEqual(row['matched_installation_ids'],
                                     [] if failed_phase == 'after-add' else ['selected-id'])
                    self.assertEqual(operations, ['add', 'list'] if failed_phase == 'after-add' else
                                     ['add', 'list', 'add', 'list', 'remove', 'list'])

    def test_failed_case_diagnostics_projects_gemini_refusal_without_journal_contents(self):
        audit = load_audit()
        proof = {
            "status": "unqualified", "reason": "Gemini startup environment framing differs",
            "phases": ["after-public-repeat-add"],
            "baseline": {"bytes": 1234, "records": 3,
                         "started": "2026-11-18T10:40:00+00:00",
                         "finished": "2026-11-18T10:40:01+00:00",
                         "path": "/private/journal", "text": "private journal content"},
            "failure_facts": {"phase": "after-public-repeat-list", "role": "new-chat",
                              "operation": "record-framing", "bytes": 1234, "lf_count": 3,
                              "final_lf": True, "record_shapes": [
                                  "metadata-fields", "user-text-fields", "last-updated-fields"],
                              "text": "private journal content", "stdout": "private native output"},
            "files": [{"path": "/private/journal", "body": "private journal content"}],
            "stdout": "private native output",
        }
        row = {"status": "repeat-add-unqualified", "repeat_verified": False,
               "public_skill_ready": {"after-add": False, "repeat-add": True},
               "removal_verified": True, "gemini_runtime_proof": proof}
        original = json.dumps(row, sort_keys=True)
        observed = audit.failed_case_diagnostics(row)
        expected = {
            "status": proof["status"], "reason": proof["reason"],
            "phases": proof["phases"], "phases_truncated": False,
            "baseline": {key: proof["baseline"][key]
                         for key in ("bytes", "records", "started", "finished")},
            "failure_facts": {key: proof["failure_facts"][key] for key in (
                "phase", "role", "operation", "bytes", "lf_count", "final_lf", "record_shapes")},
        }
        expected["failure_facts"]["record_shapes_truncated"] = False
        self.assertEqual(observed, {"repeat_verified": False, "removal_verified": True,
                                   "public_skill_ready": {"after-add": False, "repeat-add": True},
                                   "gemini_runtime_proof": expected})
        self.assertNotIn("private", json.dumps(observed))
        self.assertEqual(json.dumps(row, sort_keys=True), original)

    def test_failed_case_diagnostics_bounds_invalid_gemini_facts_without_changing_other_clients(self):
        audit = load_audit()
        for proof in (None, [], "private", 7):
            with self.subTest(proof=proof):
                self.assertEqual(audit.failed_case_diagnostics(
                    {"repeat_verified": False, "gemini_runtime_proof": proof}),
                    {"repeat_verified": False})
        proof = {
            "status": "x" * 1000, "reason": "r" * 1000,
            "phases": ["after-public-repeat-add", {"private": "secret"}] * 100,
            "baseline": {"bytes": 1 << 30, "records": {"private": "secret"},
                         "started": "s" * 1000, "finished": ["private"]},
            "failure_facts": {"operation": "o" * 1000, "bytes": -1,
                              "within_limit": True, "slug_binding_count": None,
                              "record_shapes": ["metadata-fields", {"private": "secret"},
                                                "private"] * 100,
                              "unknown": "private"},
        }
        original = json.dumps(proof, sort_keys=True)
        observed = audit.failed_case_diagnostics({"gemini_runtime_proof": proof})["gemini_runtime_proof"]
        self.assertEqual(observed["status"], "x" * 512)
        self.assertEqual(observed["reason"], "r" * 512)
        self.assertEqual(observed["phases"], ["after-public-repeat-add", "invalid"])
        self.assertTrue(observed["phases_truncated"])
        self.assertEqual(observed["baseline"], {
            "bytes": "invalid", "records": "invalid", "started": "s" * 64, "finished": "invalid"})
        self.assertEqual(observed["failure_facts"], {
            "operation": "o" * 64, "bytes": "invalid", "within_limit": True,
            "slug_binding_count": None, "record_shapes": ["metadata-fields", "invalid", "invalid"],
            "record_shapes_truncated": True})
        self.assertLess(len(json.dumps(observed).encode()), 4096)
        self.assertNotIn("private", json.dumps(observed))
        self.assertEqual(json.dumps(proof, sort_keys=True), original)

    def test_public_target_states_select_skill_ids_and_reminted_exact_source(self):
        audit = load_audit()
        source = "private-repo/skills/owned-test"
        state = {"materialization": "materialized", "activation": "active",
                 "authentication": "not_required", "policy": "allowed",
                 "verification": "installation_verified"}
        owned = {"name": "private-generated-name", "installation_id": "private-old-id",
                 "source": source, "clients": [
                     dict(state, client_id="kiro", activation="failed"),
                     dict(state, client_id="claude", path="/private/native/skill")]}
        response = {"data": {"installations": [
            {"name": "owned-test", "installation_id": "private-foreign-id",
             "source": source + "-other", "clients": [dict(state, client_id="claude", activation="failed")]},
            owned,
            {"name": "owned-test", "installation_id": {"private": "malformed"},
             "source": source + "/other", "clients": [dict(state, client_id="claude")]},
        ]}}
        for installation_id in ("private-old-id", "private-repeat-id"):
            with self.subTest(installation_id=installation_id):
                owned["installation_id"] = installation_id
                observed = audit.public_target_state_observation(
                    response, "owned-test", "claude", installation_ids={installation_id})
                self.assertEqual(observed["selected_installations"], 1)
                self.assertEqual(observed["selected_bindings"], 1)
                self.assertEqual(observed["states"], [state])
                self.assertNotIn("private", json.dumps(observed))
        self.assertEqual(audit.public_target_state_observation(
            response, "owned-test", "claude", installation_ids=set())["selected_bindings"], 0)
        owned.update(name="private-renamed", installation_id="private-reminted-id")
        owned["clients"][1]["verification"] = "failed"
        ids = {"private-old-id", "private-repeat-id"}
        self.assertEqual(audit.public_target_state_observation(
            response, "owned-test", "claude", installation_ids=ids)["selected_bindings"], 0)
        observed = audit.public_target_state_observation(
            response, "owned-test", "claude", installation_ids=ids, skill_source=source)
        self.assertEqual(observed["selected_installations"], 1)
        self.assertEqual(observed["selected_bindings"], 1)
        self.assertEqual(observed["states"], [dict(state, verification="failed")])
        self.assertNotIn("private", json.dumps(observed))
        owned["source"] = source + "/other"
        self.assertEqual(audit.public_target_state_observation(
            response, "owned-test", "claude", installation_ids=ids,
            skill_source=source)["selected_bindings"], 0)

    def test_public_target_states_bound_rows_and_redact_invalid_values(self):
        audit = load_audit()
        for value in (None, {}, {"data": {"installations": "private"}}):
            self.assertEqual(audit.public_target_state_observation(value, "owned", "kiro"),
                             {"status": "unobserved" if value is None else "invalid"})
        client = {"client_id": "kiro", "materialization": ["private"],
                  "activation": "private", "authentication": True, "policy": None,
                  "verification": {"private": "secret"}}
        response = {"data": {"installations": [
            {"name": "owned", "clients": [client] * 33}] * 33}}
        observed = audit.public_target_state_observation(response, "owned", "kiro")
        self.assertEqual(observed["selected_installations"], 32)
        self.assertEqual(observed["selected_bindings"], 32)
        self.assertTrue(observed["truncated"])
        self.assertEqual(observed["states"], [dict.fromkeys(
            ("materialization", "activation", "authentication", "policy", "verification"), "invalid")])
        self.assertNotIn("private", json.dumps(observed))
        variants = [dict(client, activation=value) for value in
                    ("not_required", "prepared", "manual_activation_required", "active", "failed")]
        observed = audit.public_target_state_observation(
            {"data": {"installations": [{"name": "owned", "clients": variants}]}}, "owned", "kiro")
        self.assertEqual(len(observed["states"]), 4)
        self.assertTrue(observed["truncated"])

    def test_signed_release_requires_same_verified_target_and_immutable_metadata(self):
        audit = load_audit()
        directory = {
            "product_id": "atlassian",
            "recorded_distribution": "777genius/atlassian",
            "recorded_revision": "a" * 40,
            "recorded_release_sequence": 1,
        }
        revision = {
            "distribution_id": "777genius/atlassian",
            "resolved_revision": "a" * 40,
            "release_sequence": 1,
            "tree_digest": "sha256:" + "b" * 64,
            "manifest_digest": "sha256:" + "c" * 64,
        }
        verified = {"client_id": "codex", "verification": "installation_verified",
                    "package_revision": revision}
        node = {"name": "atlassian", "installation_id": "valid-id",
                "source": "777genius/universal-agent-plugins/plugins/atlassian", "directory": directory,
                "clients": [verified]}
        pins = {"atlassian": {
            "distribution": "777genius/atlassian",
            "repository": "777genius/universal-agent-plugins",
            "path": "plugins/atlassian", "revision": "a" * 40,
            "sequence": 1, "tree_digest": "sha256:" + "b" * 64,
            "manifest_digest": "sha256:" + "c" * 64,
        }}
        def matching():
            return audit.matching_installations(
                {"data": {"installations": [node]}}, "atlassian", "codex",
                "plugin", "atlassian", pins,
            )
        self.assertEqual(len(matching()), 1)
        for key, value in (("resolved_revision", "d" * 40),
                           ("distribution_id", "wrong/package"),
                           ("release_sequence", 2),
                           ("tree_digest", "sha256:short"),
                           ("manifest_digest", None)):
            with self.subTest(key=key):
                broken = dict(revision, **{key: value})
                node["clients"] = [dict(verified, package_revision=broken)]
                self.assertEqual(matching(), [])
        node["clients"] = [
            dict(verified, package_revision={}),
            {"client_id": "codex", "verification": "pending",
             "package_revision": revision},
        ]
        self.assertEqual(matching(), [])
        node["clients"] = [dict(verified, client_id="grok")]
        self.assertEqual(matching(), [])

    def test_signed_release_rejects_forged_source_even_when_self_consistent(self):
        audit = load_audit()
        pin = {
            "distribution": "777genius/atlassian",
            "repository": "777genius/universal-agent-plugins",
            "path": "plugins/atlassian", "revision": "a" * 40,
            "sequence": 1, "tree_digest": "sha256:" + "b" * 64,
            "manifest_digest": "sha256:" + "c" * 64,
        }
        directory = {"product_id": "atlassian", "recorded_distribution": pin["distribution"],
                     "recorded_revision": pin["revision"], "recorded_release_sequence": 1}
        revision = {"distribution_id": pin["distribution"], "resolved_revision": pin["revision"],
                    "release_sequence": 1, "tree_digest": pin["tree_digest"],
                    "manifest_digest": pin["manifest_digest"]}
        record = {"name": "atlassian", "installation_id": "proof",
                  "source": "777genius/universal-agent-plugins/plugins/atlassian", "directory": directory,
                  "clients": [{"client_id": "codex", "verification": "installation_verified",
                               "package_revision": revision}]}
        def qualify():
            return audit.matching_installations(
                {"data": {"installations": [record]}}, "atlassian", "codex",
                "plugin", "atlassian", {"atlassian": pin})
        self.assertEqual(len(qualify()), 1)
        for fake in ("evil/atlassian-fork", pin["distribution"], None):
            record["source"] = fake
            self.assertEqual(qualify(), [])
        record["source"] = "777genius/universal-agent-plugins/plugins/atlassian"
        original = record["directory"]
        record["directory"] = dict(original, recorded_revision="d" * 40)
        record["clients"][0]["package_revision"] = dict(
            revision, resolved_revision="d" * 40)
        self.assertEqual(qualify(), [])
        record["directory"] = original
        record["clients"][0]["package_revision"] = dict(
            revision, tree_digest="sha256:" + "d" * 64)
        self.assertEqual(qualify(), [])
        self.assertEqual(audit.matching_installations(
            {"data": {"installations": [record]}}, "atlassian", "codex",
            "plugin", "atlassian"), [])

    def test_frozen_inventory_uses_published_sha_and_refuses_null_revision(self):
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        audit.validate_fixtures(doc)
        self.assertEqual(len(doc["signed_release_pins"]), 21)
        self.assertTrue(all(
            isinstance(pin["revision"], str) and len(pin["revision"]) == 40
            for pin in doc["signed_release_pins"].values()))
        missing = json.loads(json.dumps(doc))
        del missing["signed_release_pins"]["atlassian"]
        with self.assertRaisesRegex(ValueError, "Missing frozen Registry"):
            audit.validate_fixtures(missing)

        # A published SHA binds a read-only native receipt, but a future
        # unbound review release never becomes acceptance evidence.
        pin = doc["signed_release_pins"]["cloudflare"]
        node = {"name": "cloudflare",
                "source": pin["repository"] + "/" + pin["path"],
                "installation_id": "verified-published",
                "directory": {"product_id": "cloudflare",
                              "recorded_distribution": pin["distribution"],
                              "recorded_revision": pin["revision"],
                              "recorded_release_sequence": pin["sequence"]},
                "clients": [{"client_id": "claude",
                             "verification": "installation_verified",
                             "package_revision": {
                                 "distribution_id": pin["distribution"],
                                 "resolved_revision": pin["revision"],
                                 "release_sequence": pin["sequence"],
                                 "tree_digest": pin["tree_digest"],
                                 "manifest_digest": pin["manifest_digest"]}}]}
        response = {"data": {"installations": [node]}}
        self.assertEqual(len(audit.matching_installations(
            response, "cloudflare", "claude", "plugin", "cloudflare",
            doc["signed_release_pins"])), 1)

        malformed = json.loads(json.dumps(doc))
        malformed["signed_release_pins"]["cloudflare"]["revision"] = None
        with self.assertRaisesRegex(ValueError, "Malformed frozen signed release pin"):
            audit.validate_fixtures(malformed)
        self.assertEqual(audit.matching_installations(
            response, "cloudflare", "claude", "plugin", "cloudflare",
            malformed["signed_release_pins"]), [])


    def test_namespaced_github_bridge_is_a_single_pinned_distribution(self):
        # BUG-038: default product "github" selects per-target eligible releases;
        # pin one real explicitly named distribution for reproducible 30x30 E2E.
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        pin = doc["signed_release_pins"]["777genius/github-bridge"]
        self.assertEqual(doc["plugin_declared_names"]["777genius/github-bridge"], "github")
        self.assertNotIn("github", doc["plugin_aliases"])
        self.assertEqual(doc["plugin_aliases"].count("777genius/github-bridge"), 1)
        revision = {
            "distribution_id": pin["distribution"],
            "resolved_revision": pin["revision"],
            "release_sequence": pin["sequence"],
            "tree_digest": pin["tree_digest"],
            "manifest_digest": pin["manifest_digest"],
        }
        directory = {
            "product_id": "github",
            "recorded_distribution": pin["distribution"],
            "recorded_revision": pin["revision"],
            "recorded_release_sequence": pin["sequence"],
        }
        node = {
            "name": "github", "installation_id": "native-owned-bridge",
            "source": pin["repository"] + "/" + pin["path"],
            "directory": directory,
            "clients": [{"client_id": "opencode", "verification": "installation_verified",
                         "package_revision": revision}],
        }
        def selected():
            return audit.matching_installations(
                {"data": {"installations": [node]}}, "github", "opencode",
                "plugin", "777genius/github-bridge", doc["signed_release_pins"])
        self.assertEqual(len(selected()), 1)
        for key, value in (("product_id", "forged-unrelated-product"),
                            ("recorded_distribution", "github/github"),
                           ("recorded_revision", "0" * 40),
                           ("recorded_release_sequence", 1)):
            with self.subTest(key=key):
                node["directory"] = dict(directory, **{key: value})
                self.assertEqual(selected(), [])
        node["directory"] = directory
        node["clients"][0]["package_revision"] = dict(revision, tree_digest="sha256:" + "0" * 64)
        self.assertEqual(selected(), [])
        node["clients"][0]["package_revision"] = revision
        node["clients"][0]["client_id"] = "codex"
        self.assertEqual(selected(), [])

    def test_direct_git_revision_must_belong_to_verified_client(self):
        audit = load_audit()
        sha = "a" * 40
        item = "github:obra/the-elements-of-style@" + sha
        node = {"name": "elements-of-style", "source": "obra/the-elements-of-style",
                "installation_id": "valid-id", "clients": [
                    {"client_id": "kiro", "verification": "installation_verified",
                     "package_revision": {}},
                    {"client_id": "kiro", "verification": "pending",
                     "package_revision": {"resolved_revision": sha}},
                ]}
        response = {"data": {"installations": [node]}}
        self.assertEqual(audit.matching_installations(
            response, "elements-of-style", "kiro", "plugin", item), [])

    def test_real_signed_release_target_refusal_is_not_an_installer_bug(self):
        audit = load_audit()
        reproduced = (
            'agentplugins: no eligible directory release for "marketing-kit": '
            '777genius/marketing-kit: release does not support complete target set; missing grok'
        )
        self.assertTrue(audit.source_target_incompatibility(reproduced))
        self.assertFalse(audit.source_target_incompatibility(
            "agentplugins: unexpected failure while writing native plugin configuration"))
        self.assertFalse(audit.source_target_incompatibility(
            "agentplugins: lintai security scan failed: exit status 2"))



    def test_pi_manifest_discovery_override_is_source_unsupported(self):
        # BUG-062: exact Pi source-layout safety refusal, not arbitrary errors.
        audit = load_audit()
        self.assertTrue(audit.source_target_incompatibility(
            "agentplugins: pi package manifest overrides selected extension discovery", "pi"))
        self.assertFalse(audit.source_target_incompatibility(
            "agentplugins: pi package manifest overrides selected extension discovery", "codex"))
        self.assertFalse(audit.source_target_incompatibility(
            "agentplugins: pi package manifest is unreadable"))
        self.assertFalse(audit.source_target_incompatibility(
            "agentplugins: unexpected Pi native registry configuration failure"))

    def test_native_snapshot_keeps_symlinks_and_unreadable_paths(self):
        # BUG-017: untrusted native entries must not disappear from evidence.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            home = Path(temporary)
            root = home / ".codex"
            root.mkdir()
            owned = root / "managed.yaml"
            owned.write_text("name: managed\n")
            outside = home / "unrelated.txt"
            outside.write_text("foreign\n")
            (root / "unknown-link").symlink_to(outside)
            (root / "linked-dir").symlink_to(home, target_is_directory=True)
            initial = audit.snapshot([root])
            self.assertEqual(initial[".codex/unknown-link"], "symlink")
            self.assertEqual(initial[".codex/linked-dir"], "symlink")
            self.assertIn(".codex/managed.yaml", initial)
            self.assertNotIn(".codex/linked-dir/unrelated.txt", initial)
            with patch.dict(audit.NATIVE_ARTIFACTS, open_member=Mock(side_effect=OSError("unreadable"))):
                invalid = audit.snapshot([root])
            self.assertEqual(invalid[".codex/managed.yaml"], "unreadable")
            self.assertIn("unknown-link: symlink", " ".join(
                audit.native_identity_residuals(
                    [root], "managed", [".codex/unknown-link"], "codex")))
            self.assertIn("managed.yaml", " ".join(
                audit.native_identity_residuals(
                    [root], "managed", [".codex/managed.yaml"], "codex")))
            (root / "unknown-link").unlink()
            self.assertFalse(audit.native_identity_residuals(
                [root], "managed", [".codex/unknown-link"], "codex"))

    def test_unreadable_walk_marker_cannot_disappear_from_cleanup_evidence(self):
        # BUG-017: os.walk onerror creates a synthetic path; lstat cannot find
        # that marker, but a failed enumeration must not be counted as clean.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary) / ".codex"
            root.mkdir()
            reported = audit.native_identity_residuals(
                [root], "atlassian",
                [".codex/restricted-dir/.walk-error"], "codex")
            self.assertEqual(reported, [
                ".codex/restricted-dir/.walk-error: unreadable-walk"])

    def test_foreign_sentinel_symlink_cannot_fake_preservation(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            home = Path(temporary)
            foreign = home / "foreign.txt"
            matching = home / "matching.txt"
            foreign.write_text("keep\n")
            matching.write_text("keep\n")
            self.assertTrue(audit.preserved_regular_text(foreign, "keep\n", home))
            foreign.unlink()
            foreign.symlink_to(matching)
            self.assertFalse(audit.preserved_regular_text(foreign, "keep\n", home))
            foreign.unlink()
            self.assertFalse(audit.preserved_regular_text(foreign, "keep\n", home))

    def test_foreign_sentinel_invalid_utf8_is_tampered_not_harness_error(self):
        # BUG-026: corrupt bytes must not abort the remaining lifecycle proof.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            foreign = case / "foreign.txt"
            foreign.write_bytes(b"\xff\xfe")
            self.assertFalse(audit.preserved_regular_text(foreign, "untouched\n", case))

    def test_copilot_settings_depth_limit_is_reported_as_truncated(self):
        # BUG-026: a sole depth-limited leaf must not be called fully parsed.
        import json
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary).resolve()
            home = case / "home"
            settings = home / ".copilot/settings.json"
            settings.parent.mkdir(parents=True)
            settings.write_text(json.dumps({"plugins": {"atlassian": "enabled"}}),
                                encoding="utf-8")
            shallow = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(shallow["status"], "parsed")
            self.assertEqual(shallow["match_counts"]["exact_key"], 1)
            nested = {"atlassian": "enabled"}
            for _ in range(32):
                nested = {"nested": nested}
            settings.write_text(json.dumps({"plugins": nested}), encoding="utf-8")
            deep = audit.copilot_settings_sanitized_shape(home, case, "atlassian")
            self.assertEqual(deep["status"], "truncated")
            self.assertEqual(deep["match_counts"]["exact_key"], 0)

    def test_project_skill_intermediate_symlink_cannot_fake_cleanup(self):
        # BUG-023: project/.claude can be swapped even when SKILL.md is regular.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            case = root / "case"
            project = case / "project"
            foreign = root / "foreign"
            project.mkdir(parents=True)
            foreign_skill_root = foreign / "skills"
            (foreign_skill_root / "foreign-neighbor").mkdir(parents=True)
            (foreign_skill_root / "demo-skill").mkdir()
            marker = foreign_skill_root / "foreign-neighbor/SKILL.md"
            marker.write_text("unmanaged identical sentinel\n")
            (foreign_skill_root / "demo-skill/SKILL.md").write_text(
                "---\nname: demo-skill\n---\n")
            (project / ".claude").symlink_to(foreign, target_is_directory=True)
            spoofed = project / ".claude/skills/foreign-neighbor/SKILL.md"
            self.assertTrue(spoofed.is_file())
            self.assertFalse(audit.preserved_regular_text(
                spoofed, "unmanaged identical sentinel\n", case))
            self.assertFalse(audit.path_inside_case(spoofed, case))
            self.assertIsNone(audit.skill_file_present(project, "claude", "demo-skill"))
            leftovers = audit.skill_removal_leftovers(
                project, "claude", "demo-skill", ".claude/skills/demo-skill/SKILL.md")
            self.assertIn(".claude/skills: unsafe ancestor", leftovers)
            self.assertTrue(any("unsafe ancestor" in entry for entry in leftovers))
            # No helper is permitted to mutate the foreign user's Skill.
            self.assertEqual(marker.read_text(), "unmanaged identical sentinel\n")

    def test_skill_lock_requires_two_complete_sha256_digests(self):
        import json
        audit = load_audit()
        item = {"name": "standalone-skill", "folder": "standalone-skill",
                "repo": "upstream/skills", "ref": "a" * 40}
        package = {"alias": item["name"], "source": {"git": {
            "kind": "skill", "skill": item["name"],
            "repository": item["repo"], "commit": item["ref"],
            "resolved_skill_path": "skills/" + item["folder"]}},
            "targets": ["codex"],
            "tree_digest": "sha256:" + "b" * 64,
            "manifest_digest": "sha256:" + "c" * 64}
        with TemporaryDirectory() as temporary:
            project = Path(temporary)
            def qualified():
                (project / "uap.lock").write_text(
                    json.dumps({"packages": [package]}))
                return audit.locked_skill_is_pinned(project, item, "codex")
            self.assertTrue(qualified())
            for malformed in ("sha256:", "sha256:bad", "sha256:" + "g" * 64,
                              "sha256:" + "A" * 64, "sha256:" + "0" * 65):
                for field in ("tree_digest", "manifest_digest"):
                    with self.subTest(digest=malformed, field=field):
                        original = package[field]
                        package[field] = malformed
                        self.assertFalse(qualified())
                        package[field] = original

    def test_direct_git_repository_identity_must_be_exact(self):
        audit = load_audit()
        sha = "a" * 40
        item = "github:obra/the-elements-of-style@" + sha
        node = {"name": "elements-of-style",
                "source": "obra/the-elements-of-style",
                "installation_id": "verified",
                "clients": [{"client_id": "cline",
                             "verification": "installation_verified",
                             "package_revision": {"resolved_revision": sha}}]}
        def qualify():
            return audit.matching_installations(
                {"data": {"installations": [node]}},
                "elements-of-style", "cline", "plugin", item)
        self.assertEqual(len(qualify()), 1)
        for valid in ("github:obra/the-elements-of-style",
                      "https://github.com/obra/the-elements-of-style"):
            node["source"] = valid
            self.assertEqual(len(qualify()), 1)
        for spoof in ("mirror/obra/the-elements-of-style-fork",
                      "obra/the-elements-of-style-other",
                      "evil/obra/the-elements-of-style",
                      "obra/the-elements-of-style?unverified=true"):
            with self.subTest(source=spoof):
                node["source"] = spoof
                self.assertEqual(qualify(), [])

    def test_proxy_url_userinfo_is_not_inherited_by_child(self):
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            case = Path(temporary) / "case"
            home, data = case / "home", case / "uap-data"
            home.mkdir(parents=True)
            data.mkdir()
            with patch.dict(os.environ, {
                "HTTPS_PROXY": "https://alice:secret@proxy.invalid:8443",
                "http_proxy": "http://user:pw@proxy.invalid:3128",
                "ALL_PROXY": "socks5://proxy.invalid:1080",
                "NO_PROXY": "localhost",
                "OPENAI_API_KEY": "never-pass",
            }, clear=True):
                env = audit.isolated_client_env(home, case, data)
            self.assertEqual(env["HTTPS_PROXY"], "https://proxy.invalid:8443")
            self.assertEqual(env["http_proxy"], "http://proxy.invalid:3128")
            self.assertEqual(env["ALL_PROXY"], "socks5://proxy.invalid:1080")
            self.assertEqual(env["NO_PROXY"], "localhost")
            self.assertNotIn("OPENAI_API_KEY", env)


    def test_copilot_native_registry_requires_exact_managed_identity(self):
        # BUG-045: local CLI JSON evidence, not a settings-file string match.
        audit = load_audit()
        with TemporaryDirectory() as temporary:
            home = Path(temporary) / "home"
            profile = home / ".copilot"
            profile.mkdir(parents=True, exist_ok=True)
            native = str(Path(temporary) / "trusted-copilot")
            env = {"HOME": str(home)}
            valid = {"name": "atlassian", "marketplace": "agentplugins-aaaaaaaaaaaa",
                     "version": "0.1.0", "enabled": True, "source": "local"}
            def response(items, exit_code=0):
                return {"exit_code": exit_code, "_json": items}
            with patch.dict(audit.AGENT_BINARIES, {"copilot": native}, clear=True):
                with patch.object(audit, "call", return_value=response([valid])) as executed:
                    self.assertEqual(audit.copilot_native_plugin_state(
                        home, env, home, "atlassian", "0.1.0"), {"status": "installed"})
                    self.assertEqual(executed.call_args.args[0],
                                     [native, "plugin", "list", "--json"])
                    self.assertEqual(executed.call_args.args[1]["COPILOT_HOME"], str(profile))
                with patch.object(audit, "call", return_value=response([])):
                    self.assertEqual(audit.copilot_native_plugin_state(
                        home, env, home, "atlassian")["status"], "absent")
                wrong = [
                    dict(valid, marketplace="foreign"),
                    dict(valid, version="2.0.0"),
                    dict(valid, enabled=False),
                    dict(valid, name="atlassian@agentplugins-aaaaaaaaaaaa"),
                ]
                for row in wrong:
                    with self.subTest(row=row), patch.object(audit, "call", return_value=response([row])):
                        self.assertNotEqual(audit.copilot_native_plugin_state(
                            home, env, home, "atlassian", "0.1.0")["status"], "installed")
                for listing in ([valid, valid], {"plugins": [valid]}, ["malformed"]):
                    with self.subTest(listing=listing), patch.object(audit, "call", return_value=response(listing)):
                        self.assertNotEqual(audit.copilot_native_plugin_state(
                            home, env, home, "atlassian", "0.1.0")["status"], "installed")
                with patch.object(audit, "call", return_value=response([
                        dict(valid, name="renamed-plugin")])):
                    self.assertEqual(audit.copilot_native_plugin_state(
                        home, env, home, "atlassian")["status"],
                        "unqualified-reminted-managed")
                with patch.object(audit, "call", return_value=response([], exit_code=1)):
                    self.assertNotEqual(audit.copilot_native_plugin_state(
                        home, env, home, "atlassian")["status"], "absent")
                with patch.dict(audit.AGENT_BINARIES, {}, clear=True):
                    self.assertEqual(audit.copilot_native_plugin_state(
                        home, env, home, "atlassian")["status"], "unqualified-prerequisites")
