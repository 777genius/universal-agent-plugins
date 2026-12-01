"""Codex SQLite lifecycle and Marketing Kit custody contracts.

Plain mixins keep the original unittest classes, names and discovery selectors
in test_live_install_audit_env.
"""
from contextlib import closing
import os
from pathlib import Path
from runpy import run_path
import sqlite3
import sys
from tempfile import TemporaryDirectory
from unittest.mock import Mock, patch

if __package__:
    from .live_install_audit_env_support import load_audit
    from .marketing_kit_test_fixtures import private_codex_executable
else:
    from live_install_audit_env_support import load_audit
    from marketing_kit_test_fixtures import private_codex_executable


class CodexPluginSQLiteContracts:
    def run_case(self, mutation=None, system=False, kind="plugin", historical=False):
        import sqlite3
        from contextlib import closing
        audit = load_audit()
        source = "github:example/agent-plugin@" + "a" * 40
        identity = "skill-creator" if kind == "skill" else "github" if system else "atlassian"
        matched = [{"name": identity, "installation_id": "one",
                    "clients": [{"client_id": "codex",
                                 "scope": "project" if kind == "skill" else "user",
                                 "materialization": "materialized", "activation": "active",
                                 "authentication": "not_required", "policy": "allowed",
                                 "verification": "installation_verified"}]}]
        with TemporaryDirectory() as temporary:
            root = Path(temporary).resolve()
            case = root / (kind + "-00")
            profile = case / "home/.codex"
            database = case / "home/.local/state/codex-sqlite/state_5.sqlite"
            commands, registered = [], [False]
            system_relative = "skill-creator/scripts/generate_openai_yaml.py"
            system_body = b'ACRONYMS = {\n    "github": "GitHub",\n}\n'
            system_file = profile / "skills/.system" / system_relative
            def write_system():
                system_file.parent.mkdir(parents=True, exist_ok=True)
                system_file.write_bytes(system_body)
                (profile / "skills/.system/.codex-system-skills.marker").write_bytes(
                    audit.CODEX_RUNTIME_AUDIT["SYSTEM_SKILL_MARKER"])
            ambient = root / "ambient-profile"
            ambient.mkdir()
            (ambient / "foreign.txt").write_text("ambient untouched")
            ambient_before = audit.scoped_snapshot((ambient,))
            async def discover(binary, project, native_profile, environment, **kwargs):
                self.assertEqual(native_profile, profile)
                self.assertEqual(environment["CODEX_HOME"], str(profile))
                self.assertEqual(kwargs, {"sqlite_baseline": True} if kind == "plugin" else {})
                if kind == "plugin":
                    installation_id = (profile / "installation_id").read_bytes()
                    parsed = audit.uuid.UUID(installation_id.decode("ascii"))
                    self.assertEqual(installation_id, str(parsed).encode("ascii"))
                    self.assertEqual(parsed.version, 4)
                    self.assertEqual(list((profile / "tmp/arg0").iterdir()), [])
                    if os.name != "nt":
                        self.assertEqual((profile / "installation_id").stat().st_mode & 0o777, 0o644)
                        self.assertEqual((profile / "tmp/arg0").stat().st_mode & 0o777, 0o700)
                if not database.exists():
                    with closing(sqlite3.connect(database)) as connection:
                        connection.execute("CREATE TABLE fixture_rows (value TEXT)")
                        connection.execute("INSERT INTO fixture_rows VALUES ('stable')")
                        connection.commit()
                if mutation == "prebaseline-config":
                    (profile / "config.toml").write_text('sqlite_home = "/foreign"\n')
                elif mutation == "prebaseline-foreign":
                    self.assertTrue((profile / "foreign-neighbor.txt").is_file())
                    (profile / "foreign-neighbor.txt").write_text("changed")
                elif mutation == "prebaseline-foreign-new":
                    foreign = profile / "foreign-prebaseline-new.txt"
                    self.assertFalse(foreign.exists())
                    foreign.write_text("new foreign bytes")
                elif mutation == "prebaseline-foreign-nested":
                    foreign = profile / "foreign-prebaseline-directory"
                    self.assertFalse(foreign.exists())
                    foreign.mkdir()
                    (foreign / "nested.txt").write_text("new foreign bytes")
                elif mutation == "prebaseline-runtime-foreign":
                    (database.parent / "foreign-prebaseline-new.txt").write_text("foreign SQLite neighbor")
                elif mutation == "prebaseline-home-new":
                    (case / "home/foreign-prebaseline-new.txt").write_text("new foreign bytes")
                elif mutation == "prebaseline-managed":
                    (case / "uap-data/foreign-managed.txt").write_text("changed")
                elif mutation == "prebaseline-installation-id":
                    (profile / "installation_id").write_text(str(audit.uuid.uuid4()))
                elif mutation == "prebaseline-arg0-child":
                    (profile / "tmp/arg0/foreign").write_text("unowned residue")
                if system and system != "absent" and not system_file.exists():
                    write_system()
                skills = []
                if kind == "skill":
                    for name in ("foreign-neighbor", identity):
                        path = project / ".agents/skills" / name / "SKILL.md"
                        if path.is_file():
                            skills.append({"name": name, "path": str(path), "enabled": True,
                                           "scope": "repo", "pluginId": None})
                return {"data": [{"cwd": str(project), "errors": [], "skills": skills}]}
            class HistoricalObserver:
                def __init__(self, launcher, environment, project):
                    self.environment, self.project = environment, project
                    self.launcher, self.commands, self.proof = launcher, 0, None
                def after_command(self):
                    self.commands += 1
                    self.proof = {"commands_verified": self.commands}
            def prepare_archive(observer, invoke, selected_source, pin):
                self.assertEqual(selected_source, identity if historical else source)
                self.assertEqual(pin, {"integration": "selected-fixture"})
                self.assertFalse((profile / "config.toml").exists())
                for _ in range(2):
                    output = invoke([observer.launcher, "info", source], observer.environment,
                                    observer.project, 80, capture_full=True)
                    self.assertEqual(output["stdout_full"], "complete info fixture")
                    self.assertEqual(output["stderr_full"], "")
                return {"integration": "archive prepared before native bootstrap"}
            def perform(argv, environment, cwd, timeout=105, **options):
                commands.append(list(argv))
                self.assertNotIn("--disable", argv)
                command = argv[1]
                if historical:
                    self.assertIs(options.get("capture_full"), True)
                    if command == "info":
                        return {"exit_code": 0, "timeout": False, "stdout_tail": "info fixture", "stderr_tail": "",
                                "stdout_full": "complete info fixture", "stderr_full": "", "_json": {"result": "success"}}
                config = profile / "config.toml"
                self.assertNotIn("features", audit.tomllib.loads(config.read_text()))
                if command == "skills":
                    selected = case / "project/.agents/skills" / identity / "SKILL.md"
                    selected.parent.mkdir(parents=True, exist_ok=True)
                    selected.write_text("---\nname: " + identity + "\n---\n")
                    (case / "project/uap.toml").write_text("saved")
                    (case / "project/uap.lock").write_text("pinned")
                    registered[0] = True
                    return {"exit_code": 0, "stdout_tail": "", "stderr_tail": "", "timeout": False,
                            "_json": {"schema_version": 1, "command": "skills add", "result": "success",
                                      "status": "succeeded", "scope": "project", "next_actions": [],
                                      "readiness": "needs_action" if mutation == "system-needs-action" else "ready",
                                      "items": [{"alias": identity, "targetId": "codex", "status": "succeeded"}]}}
                if command == "add":
                    if not registered[0]:
                        with config.open("a") as stream:
                            stream.write(f'\n[plugins."{identity}@agentplugins-aaaaaaaaaaaa"]\nenabled = true\n')
                    registered[0] = True
                    if mutation == "sqlite-row":
                        with closing(sqlite3.connect(database)) as connection:
                            connection.execute("UPDATE fixture_rows SET value='changed'")
                            connection.commit()
                elif command == "remove":
                    registered[0] = False
                    if kind == "skill":
                        selected = case / "project/.agents/skills" / identity / "SKILL.md"
                        selected.unlink()
                        selected.parent.rmdir()
                        (case / "project/uap.lock").unlink()
                    if mutation == "system-changed":
                        system_file.write_bytes(system_body + b"# changed\n")
                    elif mutation == "system-extra":
                        (system_file.parent / "unknown.py").write_text("foreign")
                    elif mutation == "system-swapped":
                        replacement = system_file.with_suffix(".replacement")
                        replacement.write_bytes(system_body)
                        replacement.replace(system_file)
                    elif mutation == "system-late-presence":
                        write_system()
                    elif mutation == "system-unrelated-identity":
                        (profile / "foreign.json").write_text('{"name":"github"}')
                    if mutation == "profile-wal":
                        (profile / "state_5.sqlite-wal").write_bytes(b"x" * ((1 << 20) + 1))
                return {"exit_code": 0, "stdout_tail": "", "stderr_tail": "",
                        **({"stdout_full": "private complete receipt", "stderr_full": ""} if historical else {}),
                        "timeout": False, "_json": {"data": {"installations":
                            matched if registered[0] else []}}}
            def uninstall(*args):
                commands.append(["/inert/codex", "native-uninstall"])
                config = profile / "config.toml"
                config.write_text(config.read_text().split("\n[plugins.", 1)[0] + "\n")
                return {"completed": True, "native_plugin_absent": True,
                        "native_marketplace_absent": True}
            exchange_globals = audit.CODEX_RUNTIME_AUDIT["CodexPluginSQLiteAudit"].__init__.__globals__
            manifest = {system_relative: (len(system_body), audit.hashlib.sha256(system_body).hexdigest())}
            original_scan = audit.native_identity_residuals
            def scan(*args, **kwargs):
                result = original_scan(*args, **kwargs)
                if mutation == "system-scan-swap":
                    replacement = system_file.with_suffix(".replacement")
                    replacement.write_bytes(system_body)
                    replacement.replace(system_file)
                return result
            with (patch.dict(exchange_globals, {"_exchange": discover}),
                  patch.dict(exchange_globals, {
                      "SYSTEM_SKILL_FILES": manifest if system else exchange_globals["SYSTEM_SKILL_FILES"],
                      "SYSTEM_SKILL_DIRECTORIES": frozenset(("skill-creator", "skill-creator/scripts"))
                      if system else exchange_globals["SYSTEM_SKILL_DIRECTORIES"]}),
                  patch.object(audit, "native_identity_residuals", side_effect=scan),
                  patch.dict(audit.AGENT_BINARIES, {"codex": "/inert/codex"}, clear=True),
                  patch.object(audit, "call", side_effect=perform),
                  patch.object(audit, "matching_installations", return_value=matched),
                  patch.object(audit, "locked_skill_is_pinned", return_value=True),
                  patch.object(audit, "matches_pinned_skill_bytes", return_value=True),
                  patch.object(audit, "uninstall_native_codex_plugin", side_effect=uninstall),
                  patch.dict(audit.HISTORICAL_CODEX, {"PublishedBaseline": HistoricalObserver,
                      "prepare_plugin_archive": prepare_archive} if historical else {}),
                  patch.dict(os.environ, {"HOME": str(ambient), "USERPROFILE": str(ambient)})):
                try:
                    item = {"name": identity, "repo": "example/skills", "folder": identity,
                            "source": source, "skill_md_git_blob_sha1": "b" * 40}
                    return audit.do_case("/inert/uap", "codex", kind,
                                         (identity if historical else
                                          (item if kind == "skill" else source)), 0, root,
                                         {source: identity},
                                         {(identity if historical else source): {"integration": "selected-fixture"}},
                                         **({"historical_plugin_archive": True} if historical else {})), commands
                finally:
                    if mutation and mutation.startswith("prebaseline-"):
                        self.assertEqual(commands, [])
                    self.assertEqual(audit.scoped_snapshot((ambient,)), ambient_before)

    def test_plugin_baseline_and_every_command_checkpoint_preserve_raw_scanner(self):
        row, commands = self.run_case()
        self.assertEqual(row["status"], "passed")
        proof = row["codex_plugin_sqlite_proof"]
        self.assertEqual(proof["native_version"], "0.153.4")
        self.assertTrue(proof["runtime_semantics_unchanged"])
        self.assertEqual([observation["phase"] for observation in proof["observations"]],
                         ["before-install"] + ["after-public-command"] * 4
                         + ["after-native-uninstall"] + ["after-public-command"] * 2)
        self.assertEqual([argv[1] for argv in commands],
                         ["add", "list", "add", "list", "native-uninstall", "remove", "list"])
        self.assertTrue(row["native_uninstall"]["completed"])
        self.assertTrue(row["repeat_verified"])
        self.assertTrue(row["removal_verified"])
        self.assertTrue(row["sentinels_preserved"])
        row, _ = self.run_case("profile-wal")
        self.assertEqual(row["status"], "cleanup-failed")
        self.assertIn(".codex/state_5.sqlite-wal: unscanned-too-large", row["native_residuals"])

    def test_changed_rows_pin_and_prebaseline_foreign_authority_refuse(self):
        with self.assertRaisesRegex(ValueError, "table contents changed"):
            self.run_case("sqlite-row")
        with self.assertRaisesRegex(ValueError, "config authority changed"):
            self.run_case("prebaseline-config")
        with self.assertRaisesRegex(ValueError, "unexpected member"):
            self.run_case("prebaseline-runtime-foreign")
        for mutation in ("prebaseline-foreign", "prebaseline-foreign-new",
                         "prebaseline-foreign-nested", "prebaseline-home-new", "prebaseline-managed",
                         "prebaseline-installation-id", "prebaseline-arg0-child"):
            with self.subTest(mutation=mutation), self.assertRaisesRegex(
                    ValueError, "changed protected fixture authority"):
                self.run_case(mutation)

    def test_historical_archive_keeps_eight_public_probes_and_native_sqlite_checkpoints(self):
        row, commands = self.run_case(historical=True)
        self.assertEqual([argv[1] for argv in commands],
                         ["info", "info", "add", "list", "add", "list", "native-uninstall", "remove", "list"])
        self.assertEqual(row["historical_npm_proof"], {"commands_verified": 8})
        self.assertEqual(row["historical_plugin_feed"], {"integration": "archive prepared before native bootstrap"})
        self.assertEqual(row["historical_archive_status"], "passed")
        self.assertEqual(row["status"], "historical-archive-lifecycle-observed")
        self.assertEqual([item["phase"] for item in row["codex_plugin_sqlite_proof"]["observations"]],
                         ["before-install"] + ["after-public-command"] * 4
                         + ["after-native-uninstall"] + ["after-public-command"] * 2)
        for phase in ("install", "list", "repeat_add", "repeat_list", "cleanup", "post_remove_list"):
            self.assertTrue({"stdout_full", "stderr_full", "_json"}.isdisjoint(row[phase]), phase)
        row, _ = self.run_case("profile-wal", historical=True)
        self.assertEqual(row["status"], "cleanup-failed")
        self.assertEqual(row["historical_archive_status"], "cleanup-failed")


    def test_pinned_system_github_literal_is_retained_only_with_complete_unchanged_proof(self):
        row, _ = self.run_case(system=True)
        residual = f".codex/{Path('skills/.system/skill-creator/scripts/generate_openai_yaml.py')}"
        self.assertEqual(row["native_residuals"], [residual])
        self.assertEqual(row["status"], "passed")
        self.assertTrue(row["removal_verified"])
        proof = row["codex_system_skill_retention"]
        self.assertEqual(proof["status"], "verified-unchanged-pinned-system-files-at-checkpoint")
        self.assertEqual(set(proof["residuals"]), {residual})
        self.assertFalse(proof["writer_closure_claimed"])
        self.assertFalse(proof["atomic_snapshot_claimed"])
        for mutation in ("system-changed", "system-extra", "system-swapped", "system-scan-swap"):
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                self.run_case(mutation, system=True)
        with self.assertRaisesRegex(ValueError, "authority changed"):
            self.run_case("system-late-presence", system="absent")
        row, _ = self.run_case("system-unrelated-identity", system=True)
        self.assertEqual(row["status"], "cleanup-failed")
        self.assertIn(".codex/foreign.json", row["native_residuals"])
        self.assertNotIn("codex_system_skill_retention", row)


    def test_skill_builtin_retention_never_upgrades_public_needs_action(self):
        row, _ = self.run_case(system=True, kind="skill")
        self.assertEqual(row["status"], "passed")
        self.assertTrue(row["removal_verified"])
        self.assertTrue(row["native_residuals"])
        self.assertIn("codex_system_skill_retention", row)
        self.assertTrue(row["codex_public_add_ready"])
        self.assertTrue(row["codex_public_repeat_ready"])
        row, _ = self.run_case("system-needs-action", system=True, kind="skill")
        self.assertEqual(row["status"], "incomplete-native-proof")
        self.assertFalse(row["codex_public_add_ready"])
        self.assertFalse(row["codex_public_repeat_ready"])
        self.assertTrue(row["removal_verified"])
        self.assertIn("codex_system_skill_retention", row)


class MarketingKitCodexSQLiteContracts:
    def setUp(self):
        self.runner = run_path(str(Path(__file__).with_name('marketing-kit-project-release-e2e.py')))
        self.runtime = self.runner['audit']['CODEX_RUNTIME_AUDIT']
        temporary = TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name).resolve()
        self.env, self.project, self.foreign, _, _ = self.runner['run_case'](
            'unused-cli', 'codex', self.root, 'A')
        self.home = Path(self.env['HOME'])
        self.database = self.home / '.local/state/codex-sqlite/state_5.sqlite'
        self.bootstrap_mutation = None
        self.native_binary = private_codex_executable(self.root)

    async def discover(self, binary, project, profile, environment, **kwargs):
        self.assertEqual(kwargs, {'sqlite_baseline': True})
        self.assertEqual(environment['CODEX_HOME'], str(self.home / '.codex'))
        with closing(sqlite3.connect(self.database)) as connection:
            connection.execute('PRAGMA page_size=4096')
            connection.execute('CREATE TABLE fixture_rows (value TEXT)')
            connection.execute("INSERT INTO fixture_rows VALUES ('stable')")
            connection.commit()
        if self.bootstrap_mutation:
            self.bootstrap_mutation()
        return {'data': [{'cwd': str(project), 'errors': [], 'skills': []}]}

    def prepare(self, version_probe=None, *, wrapped=False):
        observer_type = self.runtime['CodexPluginSQLiteAudit']
        with patch.dict(observer_type.__init__.__globals__, {'_exchange': self.discover}), \
                patch.dict(self.runner['prepare_codex_sqlite'].__globals__, {
                    'invoke': version_probe or (lambda *args, **kwargs: {'exit_code': 0, 'timeout': False,
                                            'stdout_full': 'codex-cli 0.153.4\n'})}):
            with patch.dict(self.runner['audit']['AGENT_BINARIES'], {'codex': self.native_binary}):
                proof = self.runner['prepare_codex_sqlite'](self.native_binary, self.env, self.project)
                return proof if wrapped else proof.runtime

    def test_marketing_kit_version_probe_uses_removed_separate_native_profile(self):
        profiles = []

        def probe(argv, env, project, timeout, *, capture_full=False):
            self.assertTrue(capture_full)
            self.assertEqual(argv, [self.native_binary, '--version'])
            self.assertEqual(project, self.project)
            self.assertEqual(env['HOME'], str(self.home))
            version_home = Path(env['CODEX_HOME'])
            self.assertEqual(version_home.parent, self.project.parent)
            self.assertNotEqual(version_home, self.home / '.codex')
            self.assertTrue(version_home.is_dir())
            # Real pinned --version creates arg0 files even with existing
            # lifecycle tmp/arg0 parents. They belong only to this profile.
            (version_home / 'tmp/arg0/native-version-helper').mkdir(parents=True)
            profiles.append(version_home)
            return {'exit_code': 0, 'timeout': False, 'stdout_full': 'codex-cli 0.153.4\n'}

        observer = self.prepare(probe)
        self.assertEqual(len(profiles), 1)
        self.assertFalse(profiles[0].exists())
        self.assertEqual(list((self.home / '.codex/tmp/arg0').iterdir()), [])
        observer.checkpoint('after-isolated-version')

    def test_marketing_kit_version_probe_still_refuses_wrong_version_or_lifecycle_writes(self):
        original = self.foreign.read_bytes()
        for mutation in (
            'wrong-version', 'hidden-banner', 'timeout', 'exit', 'foreign-write',
            'new-home-file', 'project-write', 'data-write', 'raised-invoke',
        ):
            with self.subTest(mutation=mutation):
                version_profiles = []
                def probe(*args, **kwargs):
                    self.assertIs(kwargs.get('capture_full'), True)
                    version_profiles.append(Path(args[1]['CODEX_HOME']))
                    result = {'exit_code': 0, 'timeout': False, 'stdout_full': 'codex-cli 0.153.4\n'}
                    if mutation == 'wrong-version':
                        result['stdout_full'] = 'codex-cli 0.153.4-dev\n'
                    elif mutation == 'hidden-banner':
                        result['stdout_tail'] = 'codex-cli 0.153.4\n'
                        result['stdout_full'] = 'unsafe banner\n' + ' ' * 1900 + result['stdout_tail']
                    elif mutation == 'timeout':
                        result['timeout'] = True
                    elif mutation == 'exit':
                        result['exit_code'] = 1
                    elif mutation == 'foreign-write':
                        self.foreign.write_text('changed by metadata probe')
                    elif mutation == 'project-write':
                        (self.project / 'unexpected-version-write').write_text('forbidden')
                    elif mutation == 'data-write':
                        (Path(self.env['AGENTPLUGINS_HOME']) / 'unexpected-version-write').write_text('forbidden')
                    elif mutation == 'raised-invoke':
                        raise RuntimeError('native version invocation failed')
                    else:
                        (self.home / 'unexpected-version-write').write_text('forbidden')
                    return result
                expected = RuntimeError if mutation == 'raised-invoke' else AssertionError
                diagnostic = 'native version invocation failed' if mutation == 'raised-invoke' else 'unchanged native 0.153.4 version probe'
                with self.assertRaisesRegex(expected, diagnostic):
                    self.prepare(probe)
                self.assertEqual(len(version_profiles), 1)
                self.assertFalse(version_profiles[0].exists())
                self.foreign.write_bytes(original)
                for root in (self.home, self.project, Path(self.env['AGENTPLUGINS_HOME'])):
                    (root / 'unexpected-version-write').unlink(missing_ok=True)
                self.assertFalse((self.home / '.codex/config.toml').exists())
                self.assertFalse((self.home / '.codex/installation_id').exists())

    def test_marketing_kit_large_wal_requires_audited_separate_root_and_native_absence(self):
        observer = self.prepare()
        with closing(sqlite3.connect(self.database)) as connection:
            connection.execute('PRAGMA journal_mode=WAL')
            connection.execute('PRAGMA wal_autocheckpoint=0')
            for _ in range(300):
                connection.execute("UPDATE fixture_rows SET value='temporary'")
                connection.execute("UPDATE fixture_rows SET value='stable'")
                connection.commit()
            wal = Path(str(self.database) + '-wal')
            self.assertGreater(wal.stat().st_size, 1 << 20)
            observer.checkpoint('after-remove')
            self.runner['check_removed_native_components']('codex', self.home, self.root, 'audited-remove')
            evidence = observer.evidence()
            self.assertTrue(evidence['runtime_semantics_unchanged'])
            self.assertGreater(evidence['observations'][-1]['runtime_files_fully_read']['state_5.sqlite-wal']['bytes'], 1 << 20)
            # The same bytes under the raw native authority still fail closed.
            (self.home / '.codex/state_5.sqlite-wal').write_bytes(wal.read_bytes())
            with self.assertRaisesRegex(AssertionError, 'unscanned-too-large'):
                self.runner['check_removed_native_components']('codex', self.home, self.root, 'unowned-wal')

    def test_marketing_kit_runtime_schema_or_row_change_refuses(self):
        observer = self.prepare()
        with closing(sqlite3.connect(self.database)) as connection:
            connection.execute("UPDATE fixture_rows SET value='changed'")
            connection.commit()
            with self.assertRaisesRegex(ValueError, 'table contents changed'):
                observer.checkpoint('changed-row')
            connection.execute("UPDATE fixture_rows SET value='stable'")
            connection.execute('CREATE TABLE unexpected (value TEXT)')
            connection.commit()
            with self.assertRaisesRegex(ValueError, 'schema changed'):
                observer.checkpoint('changed-schema')

    def test_marketing_kit_runtime_config_and_root_replacement_refuse(self):
        observer = self.prepare()
        original = observer.config.read_bytes()
        observer.config.write_text('sqlite_home = "/foreign"\n')
        with self.assertRaisesRegex(ValueError, 'config authority changed'):
            observer.checkpoint('changed-config')
        observer.config.write_bytes(original)
        observer.runtime.rename(observer.runtime.with_name('held-runtime'))
        observer.runtime.mkdir()
        with self.assertRaisesRegex(ValueError, 'authority root changed'):
            observer.checkpoint('replaced-root')

    def test_marketing_kit_native_bootstrap_cannot_mutate_foreign_or_add_config(self):
        self.bootstrap_mutation = lambda: self.foreign.write_text('changed')
        with self.assertRaisesRegex(ValueError, 'initialization changed protected'):
            self.prepare()

    def test_marketing_kit_native_bootstrap_cannot_add_extra_config_keys(self):
        def mutate():
            with (self.home / '.codex/config.toml').open('a') as stream:
                stream.write('unexpected = true\n')
        self.bootstrap_mutation = mutate
        with self.assertRaisesRegex(ValueError, 'preinstall changed the authored config'):
            self.prepare()

    def test_marketing_kit_mutating_command_checkpoint_precedes_inventory_even_on_failure(self):
        observer = self.prepare()
        execute = self.runner['execute']
        inventory = Mock()

        def changed_runtime(*_args):
            with closing(sqlite3.connect(self.database)) as connection:
                connection.execute("UPDATE fixture_rows SET value='changed'")
                connection.commit()
            return {'exit_code': 0}

        with patch.dict(execute.__globals__, {'invoke': changed_runtime, 'inventory': inventory}):
            with self.assertRaisesRegex(ValueError, 'table contents changed'):
                execute('cli', self.env, self.project, 'codex', 'add',
                        'add', 'marketing-kit', '--scope', 'user', checkpoint=observer.checkpoint)
        inventory.assert_not_called()
        phases = []
        with patch.dict(execute.__globals__, {'invoke': Mock(side_effect=RuntimeError('command failed'))}):
            with self.assertRaisesRegex(RuntimeError, 'command failed'):
                execute('cli', self.env, self.project, 'codex', 'failed-add',
                        'add', 'marketing-kit', '--scope', 'user', checkpoint=phases.append)
        self.assertEqual(phases, ['after-public-mutation-failed-add'])

    def test_marketing_kit_profile_calls_check_failed_commands_and_exclude_E(self):
        profiles = self.runner['MarketingCodexSQLiteProfiles']('codex')
        observer = self.prepare()
        profiles.profiles['A'] = observer
        with self.assertRaisesRegex(RuntimeError, 'command failed'):
            profiles.call('failed-command', lambda: (_ for _ in ()).throw(RuntimeError('command failed')))
        self.assertEqual(observer.observations[-1]['phase'], 'after-failed-command')
        with self.assertRaisesRegex(AssertionError, 'fresh lifecycle profile'):
            profiles.prepare('E', self.env, self.project)
        self.assertEqual(set(profiles.evidence()), {'A'})


    def test_marketing_kit_profile_evidence_distinguishes_failure_from_unrun_final(self):
        profiles = self.runner['MarketingCodexSQLiteProfiles']('codex')
        observer = self.prepare()
        profiles.profiles['A'] = observer
        initial = profiles.evidence()['A']
        self.assertFalse(initial['runtime_semantics_unchanged'])
        self.assertEqual(initial['final_checkpoint'], 'not_run')
        self.assertIsNone(initial['failed_phase'])
        with closing(sqlite3.connect(self.database)) as connection:
            connection.execute("UPDATE fixture_rows SET value='changed'")
            connection.commit()
        with self.assertRaisesRegex(ValueError, 'table contents changed'):
            profiles.checkpoint('after-public-mutation-add')
        failed = profiles.evidence()['A']
        self.assertFalse(failed['runtime_semantics_unchanged'])
        self.assertEqual(failed['final_checkpoint'], 'failed')
        self.assertEqual(failed['failed_phase'], 'after-public-mutation-add')

    def test_marketing_kit_profile_evidence_pass_requires_final_checkpoint(self):
        profiles = self.runner['MarketingCodexSQLiteProfiles']('codex')
        profiles.profiles['A'] = self.prepare(wrapped=True)
        profiles.checkpoint('final-qualification')
        intermediate = profiles.evidence()['A']
        self.assertEqual(intermediate['final_checkpoint'], 'not_run')
        self.assertFalse(intermediate['runtime_semantics_unchanged'])
        profiles.profiles['A'].checkpoint('final-lifecycle')
        recorded = profiles.evidence()['A']
        self.assertTrue(recorded['runtime_semantics_unchanged'])
        self.assertEqual(recorded['final_checkpoint'], 'passed')
        self.assertIsNone(recorded['failed_phase'])
