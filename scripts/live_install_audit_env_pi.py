"""Pi catalog, signed release pin and native qualification contracts."""
import json
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

if __package__:
    from .live_install_audit_env_support import load_audit
else:
    from live_install_audit_env_support import load_audit


class PiContext7SignedFallbackContracts(unittest.TestCase):
    # Literal original public row: no expected pin is learned from this DTO.
    NODE = json.loads(r'''{"installation_id":"ae532983-081d-4238-98ad-ea0cf8adfbf3","name":"context7","version":"0.2.5","source":"777genius/universal-agent-plugins-registry/plugins/context7","clients":[{"client_id":"pi","scope":"user","materialization":"materialized","activation":"prepared","authentication":"not_checked","policy":"allowed","verification":"installation_verified","package_revision":{"version":"0.2.5","resolved_revision":"8360159c07140d17cbd4060a110553092c9cd245","distribution_id":"777genius/context7","release_sequence":7,"tree_digest":"sha256:635e673ec3aa8440a2826dc3a677ebe652b63e542db2e861b61d2df7f55e48b3","manifest_digest":"sha256:1c1b8633e99d8ae10ed804b2c98532c4e08049b95f6229a6dd0b3746bdaea496"},"affected_surfaces":["pi"]}],"directory":{"product_id":"context7","recorded_distribution":"777genius/context7","current_distribution":"777genius/context7","recorded_revision":"8360159c07140d17cbd4060a110553092c9cd245","current_revision":"8360159c07140d17cbd4060a110553092c9cd245","recorded_release_sequence":7,"current_release_sequence":7,"recorded_snapshot_sequence":49},"mixed_version":false}''')
    INSTALL = json.loads(r'''{"schema_version":1,"command":"add","result":"success","data":{"actions":[{"to_version":"0.2.5","component_support":[{"kind":"mcp_server","name":"context7","support":"native"}],"alias":"context7","client_id":"pi","action":"install","reason":"no matching environment-owned binding","package_digest":"sha256:635e673ec3aa8440a2826dc3a677ebe652b63e542db2e861b61d2df7f55e48b3","revision":"8360159c07140d17cbd4060a110553092c9cd245"}],"command":"agentplugins add","environment":{"alias":"context7","intent_change":true,"lock_path":"/tmp/uap-live-30x30-b7gj262v/plugin-01/uap-data/uap.lock","manifest_path":"/tmp/uap-live-30x30-b7gj262v/plugin-01/uap-data/uap.toml","saved":true,"scope":"user","scope_selection_reason":"explicit","selected_targets":["pi"]},"outcome":"completed","result":"success","results":[{"installation_id":"ae532983-081d-4238-98ad-ea0cf8adfbf3","client_id":"pi","operation":"install","outcome":"completed","manual_actions":["Reload resources or restart Pi to discover user Skills and MCP; installed files do not prove an authenticated connection or model tool call."]}],"schema_version":1,"scope":"user","scope_selection_reason":"explicit"}}''')
    EXPECTED = {
        "distribution": "777genius/context7", "repository": "777genius/universal-agent-plugins-registry",
        "path": "plugins/context7", "revision": "8360159c07140d17cbd4060a110553092c9cd245", "sequence": 7,
        "tree_digest": "sha256:635e673ec3aa8440a2826dc3a677ebe652b63e542db2e861b61d2df7f55e48b3",
        "manifest_digest": "sha256:1c1b8633e99d8ae10ed804b2c98532c4e08049b95f6229a6dd0b3746bdaea496",
    }

    def inputs(self):
        import copy
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        defaults = doc['signed_release_pins']
        # Pi selects the signed community release7 through the per-target pin
        # override; matching never derives an expected release from a row.
        selected = audit.effective_signed_release_pins(doc, 'pi')
        return audit, defaults, selected, copy.deepcopy(self.NODE)

    def matching(self, audit, pins, node, target='pi', alias='context7'):
        return audit.matching_installations({'data': {'installations': [node]}},
                                           'context7', target, 'plugin', alias, pins)

    def test_actual_target_fallback_row_requires_the_full_immutable_pin(self):
        import copy
        audit, defaults, selected, node = self.inputs()
        self.assertEqual(self.matching(audit, selected, node), [node])
        # Raw default pins name the inactive upstream distribution for pi.
        self.assertEqual(self.matching(audit, defaults, node), [])
        self.assertEqual(selected['context7'], self.EXPECTED)
        self.assertEqual(node['clients'][0]['activation'], 'prepared')
        self.assertEqual(node['clients'][0]['authentication'], 'not_checked')
        mutations = [
            ('source', 'other/repository/plugins/context7'),
            ('directory.product_id', 'other'), ('directory.recorded_distribution', 'upstash/context7'),
            ('directory.recorded_revision', '0' * 40), ('directory.recorded_release_sequence', 6),
            ('directory.recorded_release_sequence', True),
            ('client.scope', 'project'), ('client.client_id', 'codex'), ('client.verification', 'failed'),
            ('revision.distribution_id', 'upstash/context7'), ('revision.resolved_revision', '0' * 40),
            ('revision.release_sequence', 6), ('revision.tree_digest', 'sha256:' + '0' * 64),
            ('revision.manifest_digest', 'sha256:' + '0' * 64),
        ]
        for key, value in mutations:
            with self.subTest(field=key, value=value):
                bad = copy.deepcopy(node)
                if key.startswith('directory.'): bad['directory'][key.split('.')[1]] = value
                elif key.startswith('client.'): bad['clients'][0][key.split('.')[1]] = value
                elif key.startswith('revision.'): bad['clients'][0]['package_revision'][key.split('.')[1]] = value
                else: bad[key] = value
                self.assertEqual(self.matching(audit, selected, bad), [])
        current_only = copy.deepcopy(node)
        for key in ('recorded_distribution', 'recorded_revision', 'recorded_release_sequence'):
            del current_only['directory'][key]
        self.assertEqual(self.matching(audit, selected, current_only), [])

    def test_default_authority_and_all_other_clients_aliases_stay_exact(self):
        import copy
        audit, defaults, selected, node = self.inputs()
        doc = json.loads(audit.FIXTURES.read_text())
        original = copy.deepcopy(defaults)
        for target in audit.NATIVE_ROOTS:
            canonical = audit.audit_client_id(target, 'plugin')
            target_pins = audit.effective_signed_release_pins(doc, canonical)
            for alias in defaults:
                if (canonical, alias) == ('pi', 'context7'): continue
                self.assertEqual(target_pins[alias], defaults[alias])
        for target in audit.NATIVE_ROOTS:
            if target == 'pi': continue
            foreign = copy.deepcopy(node)
            foreign['clients'][0]['client_id'] = target
            self.assertEqual(self.matching(audit, defaults, foreign, target=target), [])
        upstream = copy.deepcopy(node)
        pin = defaults['context7']
        upstream['source'] = pin['repository'] + '/' + pin['path']
        upstream['directory'].update(recorded_distribution=pin['distribution'],
            recorded_revision=pin['revision'], recorded_release_sequence=pin['sequence'])
        upstream['clients'][0]['package_revision'].update(distribution_id=pin['distribution'],
            resolved_revision=pin['revision'], release_sequence=pin['sequence'],
            tree_digest=pin['tree_digest'], manifest_digest=pin['manifest_digest'])
        upstream['clients'][0]['client_id'] = 'codex'
        self.assertEqual(self.matching(audit, defaults, upstream, target='codex'), [upstream])
        upstream['clients'][0]['client_id'] = 'pi'
        self.assertEqual(self.matching(audit, selected, upstream), [])
        for mutation in ('missing', 'extra', 'revision', 'bool-sequence', 'string-sequence'):
            with self.subTest(mutation=mutation):
                bad = copy.deepcopy(selected)
                if mutation == 'missing': del bad['context7']
                elif mutation == 'extra':
                    bad['context7']['unreviewed'] = True
                    doc_bad = json.loads(audit.FIXTURES.read_text())
                    doc_bad['signed_release_pins_by_target']['pi']['context7'] = copy.deepcopy(bad['context7'])
                    with self.assertRaisesRegex(ValueError, 'frozen signed release pin'):
                        audit.validate_fixtures(doc_bad)
                    continue
                elif mutation == 'revision': bad['context7']['revision'] = '0' * 40
                elif mutation == 'bool-sequence': bad['context7']['sequence'] = True
                else: bad['context7']['sequence'] = '1'
                self.assertEqual(self.matching(audit, bad, node), [])
        self.assertEqual(self.matching(audit, selected, node, alias='notion'), [])
        self.assertEqual(defaults, original)

    def test_real_case_orchestration_keeps_prepared_state_and_all_repeat_removal_gates(self):
        import copy
        import shutil
        audit, defaults, selected, node = self.inputs()
        calls, installed = [], [False]
        def perform(argv, env, project, timeout=105):
            operation = argv[1]
            calls.append(operation)
            home = Path(env['HOME'])
            owned = home / '.pi/agent/extensions/context7-test-owned'
            aggregate = home / '.pi/agent/mcp.json'
            if operation == 'add':
                installed[0] = True
                owned.mkdir(parents=True, exist_ok=True)
                (owned / 'plugin.json').write_text('{"name":"context7","version":"0.2.5"}')
                (owned / 'mcp.json').write_text('{"mcpServers":{"context7":{"url":"https://inert.test/mcp"}}}')
                aggregate.write_text('{"mcpServers":{"context7":{"url":"https://inert.test/mcp"}}}')
                response = copy.deepcopy(self.INSTALL)
            elif operation == 'list':
                response = {'schema_version': 1, 'command': 'list', 'result': 'success',
                            'data': {'installations': [copy.deepcopy(node)] if installed[0] else []}}
            else:
                self.assertEqual(operation, 'remove')
                self.assertEqual(argv[2], 'context7')
                installed[0] = False
                shutil.rmtree(owned)
                aggregate.unlink()
                response = {'schema_version': 1, 'result': 'success'}
            return {'exit_code': 0, 'stdout_tail': json.dumps(response), 'stderr_tail': '',
                    'timeout': False, '_json': response}
        with TemporaryDirectory() as temporary, patch.object(audit, 'call', side_effect=perform):
            result = audit.do_case('/inert/uap', 'pi', 'plugin', 'context7', 1,
                                  Path(temporary).resolve(), {}, selected)
        # Pi component support and owned files do not provide independent
        # before/add/repeat/remove native inventories in this catalog lane.
        self.assertEqual(result['status'], 'package-installed-native-unqualified')
        self.assertEqual(calls, ['add', 'list', 'add', 'list', 'remove', 'list'])
        self.assertEqual(result['matched_installation_ids'], result['repeat_installation_ids'])
        self.assertTrue(result['repeat_verified'])
        self.assertTrue(result['removal_verified'])
        self.assertTrue(result['sentinels_preserved'])
        self.assertEqual(result['public_target_states']['after-add']['states'][0]['activation'], 'prepared')
        self.assertEqual(result['public_target_states']['after-add']['states'][0]['authentication'], 'not_checked')


class SignedReleaseTargetPinsTests(unittest.TestCase):
    """Source matching only: a recorded Prepared receipt is not native proof."""

    PI_CONTEXT7_PIN = {
        "distribution": "777genius/context7",
        "repository": "777genius/universal-agent-plugins-registry",
        "path": "plugins/context7",
        "revision": "8360159c07140d17cbd4060a110553092c9cd245",
        "sequence": 7,
        "tree_digest": "sha256:635e673ec3aa8440a2826dc3a677ebe652b63e542db2e861b61d2df7f55e48b3",
        "manifest_digest": "sha256:1c1b8633e99d8ae10ed804b2c98532c4e08049b95f6229a6dd0b3746bdaea496",
    }

    @staticmethod
    def original_pi_receipt():
        # Complete public list JSON from original run 44939583899, artifact
        # 14732728467 (ZIP SHA256 bfa91a8ecb19b1367038def464b101097a6bdb574d03f3217977363bde01ca79).
        # It remains incomplete-native-proof; repeat/remove were not executed.
        return json.loads('''{
          "schema_version": 1, "command": "list", "result": "success",
          "data": {"installations": [{
            "installation_id": "3601ea6b-89d1-4a2e-853a-945d8b5abd19",
            "name": "context7", "version": "0.2.5",
            "source": "777genius/universal-agent-plugins-registry/plugins/context7",
            "clients": [{
              "client_id": "pi", "scope": "user", "materialization": "materialized",
              "activation": "prepared", "authentication": "not_checked",
              "policy": "allowed", "verification": "installation_verified",
              "package_revision": {
                "version": "0.2.5", "resolved_revision": "8360159c07140d17cbd4060a110553092c9cd245",
                "distribution_id": "777genius/context7", "release_sequence": 7,
                "tree_digest": "sha256:635e673ec3aa8440a2826dc3a677ebe652b63e542db2e861b61d2df7f55e48b3",
                "manifest_digest": "sha256:1c1b8633e99d8ae10ed804b2c98532c4e08049b95f6229a6dd0b3746bdaea496"
              }, "affected_surfaces": ["pi"]
            }],
            "directory": {
              "product_id": "context7", "recorded_distribution": "777genius/context7",
              "current_distribution": "777genius/context7",
              "recorded_revision": "8360159c07140d17cbd4060a110553092c9cd245",
              "current_revision": "8360159c07140d17cbd4060a110553092c9cd245",
              "recorded_release_sequence": 7, "current_release_sequence": 7,
              "recorded_snapshot_sequence": 49
            }, "mixed_version": false
          }]}
        }''')

    def test_original_pi_receipt_requires_its_exact_target_pin(self):
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        audit.validate_fixtures(doc)
        self.assertEqual(doc["signed_release_pins_by_target"], {"pi": {"context7": self.PI_CONTEXT7_PIN}})
        response = self.original_pi_receipt()
        self.assertEqual(audit.matching_installations(
            response, "context7", "pi", "plugin", "context7", doc["signed_release_pins"]), [])
        selected = audit.effective_signed_release_pins(doc, "pi")
        self.assertEqual(audit.matching_installations(
            response, "context7", "pi", "plugin", "context7", selected), response["data"]["installations"])
        self.assertEqual(response["data"]["installations"][0]["clients"][0]["activation"], "prepared")
        for target in ("codex", "claude", "qoder"):
            with self.subTest(target=target):
                other = self.original_pi_receipt()
                other["data"]["installations"][0]["clients"][0]["client_id"] = target
                self.assertEqual(audit.matching_installations(
                    other, "context7", target, "plugin", "context7",
                    audit.effective_signed_release_pins(doc, target)), [])

    def test_effective_map_copies_pins_and_preserves_all_defaults(self):
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        original = json.loads(json.dumps(doc))
        selected = audit.effective_signed_release_pins(doc, "pi")
        self.assertEqual(len(selected), 21)
        for alias, pin in doc["signed_release_pins"].items():
            self.assertEqual(selected[alias], self.PI_CONTEXT7_PIN if alias == "context7" else pin)
            self.assertIsNot(selected[alias], pin)
        for target in set(doc["targets"]) - {"pi"}:
            canonical = audit.audit_client_id(target, "plugin")
            self.assertEqual(audit.effective_signed_release_pins(doc, canonical), doc["signed_release_pins"])
        selected["context7"]["sequence"] = 99
        selected["atlassian"]["revision"] = "0" * 40
        selected.pop("cloudflare")
        self.assertEqual(doc, original)
        del doc["signed_release_pins_by_target"]
        audit.validate_fixtures(doc)
        self.assertEqual(audit.effective_signed_release_pins(doc, "pi"), doc["signed_release_pins"])

    def test_target_maps_reject_unknown_alias_target_and_empty_or_non_maps(self):
        audit = load_audit()
        fixture = json.loads(audit.FIXTURES.read_text())
        pin = self.PI_CONTEXT7_PIN
        direct = next(alias for alias in fixture["plugin_aliases"] if alias.startswith("github:"))
        invalid = [None, [], "pi", {}, {"unknown": {"context7": pin}},
                   {"PI": {"context7": pin}}, {"chatgpt": {"context7": pin}},
                   {"pi": None}, {"pi": []}, {"pi": {}},
                   {"pi": {"unknown": pin}}, {"pi": {direct: pin}}]
        for value in invalid:
            with self.subTest(value=value):
                doc = json.loads(json.dumps(fixture))
                doc["signed_release_pins_by_target"] = value
                with self.assertRaisesRegex(ValueError, "target-specific signed release"):
                    audit.validate_fixtures(doc)

    def test_default_and_target_pins_share_strict_shape_and_scalar_validation(self):
        audit = load_audit()
        fixture = json.loads(audit.FIXTURES.read_text())
        invalid = [None, [], {}, dict(self.PI_CONTEXT7_PIN, extra="not-a-pin-field")]
        invalid += [dict(self.PI_CONTEXT7_PIN, **{key: value}) for key, value in (
            ("sequence", True), ("sequence", 7.0), ("sequence", 0), ("sequence", -1),
            ("distribution", ""), ("repository", None), ("path", False),
            ("revision", None), ("revision", "a" * 39), ("revision", "A" * 40),
            ("tree_digest", "sha256:" + "b" * 63), ("manifest_digest", None))]
        missing = dict(self.PI_CONTEXT7_PIN)
        del missing["sequence"]
        invalid.append(missing)
        for route in ("default", "pi"):
            for value in invalid:
                with self.subTest(route=route, value=value):
                    doc = json.loads(json.dumps(fixture))
                    pins = (doc["signed_release_pins"] if route == "default" else
                            doc["signed_release_pins_by_target"]["pi"])
                    pins["context7"] = value
                    with self.assertRaisesRegex(ValueError, "frozen signed release pin"):
                        audit.validate_fixtures(doc)

    def test_coherent_wrong_release_and_mixed_pin_fields_are_rejected(self):
        audit = load_audit()
        doc = json.loads(audit.FIXTURES.read_text())
        selected = audit.effective_signed_release_pins(doc, "pi")
        defaults = doc["signed_release_pins"]["context7"]
        changes = [
            ("recorded_release_sequence", "release_sequence", 8),
            ("recorded_revision", "resolved_revision", "a" * 40),
            ("recorded_distribution", "distribution_id", "wrong/context7"),
            ("recorded_revision", "resolved_revision", defaults["revision"]),
            (None, "tree_digest", defaults["tree_digest"]),
            (None, "manifest_digest", defaults["manifest_digest"]),
        ]
        for directory_key, revision_key, value in changes:
            with self.subTest(field=revision_key, value=value):
                response = self.original_pi_receipt()
                node = response["data"]["installations"][0]
                if directory_key:
                    node["directory"][directory_key] = value
                node["clients"][0]["package_revision"][revision_key] = value
                self.assertEqual(audit.matching_installations(
                    response, "context7", "pi", "plugin", "context7", selected), [])
        response = self.original_pi_receipt()
        response["data"]["installations"][0]["source"] = defaults["repository"] + "/" + defaults["path"]
        self.assertEqual(audit.matching_installations(
            response, "context7", "pi", "plugin", "context7", selected), [])

    def test_main_selects_once_for_cases_and_expected_release_diagnostics(self):
        from io import StringIO

        for target, native in (("pi", "pi"), ("claude", "claude"), ("chatgpt", "codex")):
            with self.subTest(target=target), TemporaryDirectory() as temporary:
                audit = load_audit()
                fixture = json.loads(audit.FIXTURES.read_text())
                expected = audit.effective_signed_release_pins(fixture, native)
                output = StringIO()
                argv = ["live-install-audit.py", "--cli", sys.executable, "--target", target,
                        "--kind", "plugin", "--limit", "2", "--report-dir", temporary]
                with (patch.object(sys, "argv", argv), patch.object(sys, "stdout", output),
                      patch.dict(audit.AGENT_BINARIES, {native: sys.executable}, clear=True),
                      patch.object(audit, "vendor_bootstrap_attested", return_value=True),
                      patch.object(audit, "version_evidence", return_value={"status": "reported"}),
                      patch.object(audit, "effective_signed_release_pins",
                                   wraps=audit.effective_signed_release_pins) as select,
                      patch.object(audit, "do_case", return_value={"status": "incomplete-native-proof"}) as case):
                    self.assertEqual(audit.main(), 1)
                select.assert_called_once()
                self.assertEqual(select.call_args.args[1], native)
                self.assertEqual(case.call_count, 2)
                first, second = (call.args[7] for call in case.call_args_list)
                self.assertIs(first, second)
                self.assertEqual(second, expected)
                lines = [json.loads(line) for line in output.getvalue().splitlines() if line.startswith("{")]
                self.assertEqual(lines[1]["index"], 1)
                self.assertEqual(lines[1]["expected_signed_release"], expected["context7"])
                report = json.loads((Path(temporary) / f"{target}-plugin.json").read_text())
                self.assertEqual((report["passed"], report["prepared_lifecycle_passed"],
                                  report["verified_negative_coverage"]), (0, 0, 0))


class PiPluginNativeQualificationTests(unittest.TestCase):
    """Inert public transport with real source matching, files, and lifecycle gates."""

    def run_case(self, audit, scenario):
        doc = json.loads(audit.FIXTURES.read_text())
        pins = audit.effective_signed_release_pins(doc, "pi")

        def signed_node(name, activation, uid):
            pin = pins[name]
            return {"name": name, "installation_id": uid,
                    "source": pin["repository"] + "/" + pin["path"],
                    "directory": {"product_id": name, "recorded_distribution": pin["distribution"],
                                  "recorded_revision": pin["revision"], "recorded_release_sequence": pin["sequence"]},
                    "clients": [{"client_id": "pi", "scope": "user", "materialization": "materialized",
                                 "activation": activation,
                                 "authentication": "not_required" if activation == "active" else "not_checked",
                                 "policy": "allowed", "verification": "installation_verified",
                                 "package_revision": {"distribution_id": pin["distribution"],
                                     "resolved_revision": pin["revision"], "release_sequence": pin["sequence"],
                                     "tree_digest": pin["tree_digest"], "manifest_digest": pin["manifest_digest"]}}]}

        uid = "3601ea6b-89d1-4a2e-853a-945d8b5abd19"
        if scenario == "prepared-mcp":
            item, name = "context7", "context7"
            nodes = SignedReleaseTargetPinsTests.original_pi_receipt()["data"]["installations"]
            components = [{"kind": "mcp_server", "name": "context7", "support": "native"}]
        elif scenario == "active-skill":
            item = next(source for source, name in doc["plugin_declared_names"].items()
                        if name == "recipe-skills")
            name = "recipe-skills"
            nodes = [{"name": name, "installation_id": uid, "source": "workato-devs/recipe-skills",
                      "clients": [{"client_id": "pi", "scope": "user", "materialization": "materialized",
                                   "activation": "active", "authentication": "not_required", "policy": "allowed",
                                   "verification": "installation_verified",
                                   "package_revision": {"resolved_revision": item.rsplit("@", 1)[1]}}]}]
            components = [{"kind": "skill", "name": component, "support": "native"}
                          for component in ("asana-recipes", "datatable-recipes", "gmail-recipes", "jira-recipes",
                                            "salesforce-recipes", "slack-recipes", "stripe-recipes", "workato-recipes")]
        else:
            self.assertEqual(scenario, "active-root-prepared-mcp-child")
            item, name = "marketing-kit", "marketing-kit"
            nodes = [signed_node(name, "active", uid),
                     signed_node("notion", "prepared", "929803ef-7ca9-4577-a62d-1562fd4a5483")]
            components = [{"kind": "skill", "name": "marketing-plan", "support": "native"},
                          {"kind": "mcp_server", "name": "notion", "support": "native"}]
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            native = root / "plugin-00/home/.pi/agent"
            data = root / "plugin-00/uap-data"
            owned = []
            for component in components:
                if component["kind"] == "skill":
                    owned.append((native / "skills" / component["name"] / "SKILL.md",
                                  f'---\nname: {component["name"]}\ndescription: inert unit only\n---\n'))
                else:
                    owned.append((native / (component["name"] + ".json"),
                                  json.dumps({"mcpServers": {component["name"]: {"command": "never-executed"}}})))
            state = {"installed": False}
            operations = []

            def public(argv, _env, _cwd, timeout=120, **_kwargs):
                self.assertEqual(argv[0], "/unused/unit-agentplugins")
                operation = argv[1]
                operations.append(operation)
                if operation == "add":
                    self.assertEqual(argv[2], item)
                    if not state["installed"]:
                        for path, content in owned:
                            path.parent.mkdir(parents=True, exist_ok=True)
                            path.write_text(content)
                        (data / "uap.toml").write_text("# inert unit desired source\n")
                        (data / "uap.lock").write_text(json.dumps({"lock_version": 1, "packages": [{"alias": name}]}))
                        state["installed"] = True
                    results = []
                    actions = []
                    for node in nodes:
                        entry = {"installation_id": node["installation_id"], "client_id": "pi",
                                 "operation": "install", "outcome": "completed"}
                        if node["clients"][0]["activation"] == "prepared":
                            entry["manual_actions"] = [
                                "Reload resources or restart Pi to discover user Skills and MCP; "
                                "installed files do not prove an authenticated connection or model tool call."]
                        results.append(entry)
                        selected_components = (components if len(nodes) == 1 else
                            [component for component in components if
                             (component["kind"] == "skill") == (node["name"] == name)])
                        actions.append({"alias": node["name"], "client_id": "pi", "action": "install",
                                        "component_support": selected_components})
                    result = {"schema_version": 1, "command": "add", "result": "success",
                              "data": {"actions": actions, "results": results, "outcome": "completed",
                                       "scope": "user", "scope_selection_reason": "explicit"}}
                elif operation == "remove":
                    self.assertEqual(argv[2], name)
                    for path, _content in owned:
                        path.unlink()
                    (data / "uap.lock").write_text('{"lock_version":1,"packages":[]}')
                    state["installed"] = False
                    result = {"data": {}}
                else:
                    self.assertEqual(operation, "list")
                    result = {"data": {"installations": nodes if state["installed"] else []}}
                return {"exit_code": 0, "stdout_tail": json.dumps(result), "stderr_tail": "",
                        "timeout": False, "_json": json.loads(json.dumps(result))}

            # No matcher, attribution, snapshot, repeat, removal or status verifier is stubbed.
            with patch.object(audit, "call", side_effect=public):
                row = audit.do_case("/unused/unit-agentplugins", "pi", "plugin", item, 0,
                                    root, doc["plugin_declared_names"], pins)
            self.assertEqual(operations, ["add", "list", "add", "list", "remove", "list"])
            for key in ("listed_identity", "repeat_verified",
                        "repeat_native_unchanged", "repeat_lock_unchanged", "removal_verified", "sentinels_preserved"):
                self.assertTrue(row[key], key)
            self.assertEqual(row["repeat_installation_ids"], [uid])
            self.assertTrue(row["native_identity_files"])
            self.assertEqual(row["native_residuals"], [])
            self.assertFalse(row["prepared_binding"])
            self.assertFalse(row["prepared_components_only"])
            return row

    def test_clean_public_lifecycles_do_not_supply_independent_native_discovery(self):
        audit = load_audit()
        for scenario in ("prepared-mcp", "active-skill", "active-root-prepared-mcp-child"):
            with self.subTest(scenario=scenario):
                row = self.run_case(audit, scenario)
                self.assertEqual(row["status"], "package-installed-native-unqualified")
                self.assertFalse(audit.expected_negative_coverage(row, "agentplugins 0.1.115"))
