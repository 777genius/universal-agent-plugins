"""Marketing Kit dependency, receipt, lock and refusal contracts.

Collected once through the historical IsolatedClientEnvironmentTest class.
"""
import hashlib
import json
import os
from pathlib import Path
from runpy import run_path
from tempfile import TemporaryDirectory
from unittest.mock import patch


class MarketingReceiptContracts:
    def test_marketing_kit_rejects_non_success_json_even_with_zero_exit(self):
        # A zero process exit with a refusal/partial response is not lifecycle PASS.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["verified"]
        accepted = {"exit_code": 0, "timeout": False,
                    "_json": {"result": "success", "data": {}}}
        self.assertEqual(check(accepted, "list", "list"), accepted["_json"])
        completed = {**accepted, "_json": {"result": "success",
                                          "outcome": "completed", "data": {}}}
        self.assertEqual(check(completed, "list", "list"), completed["_json"])
        for invalid in (
                {"exit_code": 1},
                {"timeout": True},
                {"_json": None},
                {"_json": {"data": {}}},
                {"_json": {"result": "failure", "error": "not authorized"}},
                {"_json": {"result": "partial", "data": {}}},
                # 'success' must not override an explicitly incomplete outcome.
                {"_json": {"result": "success", "outcome": "pending"}},
                {"_json": {"result": "success", "outcome": "manual_action_required"}},
                {"_json": {"result": "success", "outcome": "unexpected"}},
                {"_json": {"result": "success", "outcome": 42}}):
            with self.subTest(invalid=invalid):
                with self.assertRaisesRegex(AssertionError, "CLI did not succeed"):
                    check({**accepted, **invalid}, "add")

    def test_marketing_kit_add_requires_scoped_dependency_receipts(self):
        # A published add response has two JSON layers. The outer success is
        # not proof that the inner signed dependency closure was applied.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        check = runner["verified"]
        aliases = ("marketing-kit", "notion", "hubspot-crm", "playwright")
        actions = [{"alias": alias, "client_id": "codex", "action": "install"}
                   for alias in aliases]
        results = [{"client_id": "codex", "operation": "install",
                    "installation_id": alias + "-id", "outcome": "completed"}
                   for alias in aliases]
        closure = {"result": "success", "outcome": "completed",
                   "scope": "project", "actions": actions, "results": results}
        envelope = {"result": "success", "data": closure}
        wrapped = {"exit_code": 0, "timeout": False, "_json": envelope}
        self.assertEqual(check(wrapped, "add", "add", "codex", "project"), envelope)
        # A caller-less or scope-less result cannot qualify an add even if
        # every nested signed dependency action otherwise looks complete.
        for chosen_target, chosen_scope in ((None, None), ("codex", None),
                                            (None, "project")):
            with self.subTest(target=chosen_target, scope=chosen_scope):
                with self.assertRaisesRegex(AssertionError, "CLI did not succeed"):
                    check(wrapped, "add", "add", chosen_target, chosen_scope)
        # A public wrapper may itself report completed, but not pending/failure.
        completed = {**envelope, "outcome": "completed"}
        self.assertEqual(check({**wrapped, "_json": completed},
                               "add", "add", "codex", "project"), completed)
        # Repeated add can legitimately converge without active actions.
        no_op = {**closure, "actions": [{**a, "action": "unchanged"} for a in actions],
                 "results": []}
        self.assertEqual(check({**wrapped, "_json": {**envelope, "data": no_op}},
                               "repeat add", "add", "codex", "project"),
                         {**envelope, "data": no_op})
        for bad in (
                *({**envelope, "outcome": status} for status in
                  ("failure", "pending", "manual_action_required", "unexpected", 42)),
                {"result": "success", "data": {}},
                {"result": "success"},
                {**envelope, "data": {**closure, "outcome": "partial"}},
                {**envelope, "data": {**closure, "result": "failure"}},
                {**envelope, "data": {**closure, "scope": "user"}},
                {**envelope, "data": {**closure, "results": results[:-1]}},
                # Duplicate receipts for two different signed child aliases
                # cannot establish that each dependency was actually applied.
                {**envelope, "data": {**closure, "results": [
                    results[0], {**results[1],
                                 "installation_id": results[0]["installation_id"]},
                    *results[2:]]}},
                {**envelope, "data": {**closure, "actions": actions[:-1]}},
                {**envelope, "data": {**closure, "actions": [
                    {**actions[0], "client_id": "claude"}, *actions[1:]]}},
        ):
            with self.subTest(bad=bad), self.assertRaisesRegex(
                    AssertionError, "CLI did not succeed"):
                check({**wrapped, "_json": bad}, "add", "add", "codex", "project")

    def test_marketing_kit_add_receipts_match_native_scope_inventory(self):
        # Cold add plans do not have installation IDs. Even four unique
        # successful result IDs cannot prove they belong to the four installs.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        execute = runner["execute"]
        aliases = ("marketing-kit", "notion", "hubspot-crm", "playwright")
        distributions = runner["REQUIRED_DISTRIBUTIONS"]
        actions = [{"alias": alias, "client_id": "codex", "action": "install"}
                   for alias in aliases]
        results = [{"client_id": "codex", "operation": "install",
                    "installation_id": alias + "-id", "outcome": "completed"}
                   for alias in aliases]
        for scope in ("user", "project"):
            with self.subTest(scope=scope):
                envelope = {"result": "success", "data": {
                    "result": "success", "outcome": "completed",
                    "scope": scope, "actions": actions, "results": results}}
                receipt = {"exit_code": 0, "timeout": False, "_json": envelope}
                installed = {distributions[alias]: alias + "-id"
                             for alias in aliases}
                with patch.dict(execute.__globals__, {
                        "invoke": lambda *args: receipt,
                        "inventory": lambda *args: None,
                        "identities": lambda *args: installed}):
                    args = ("add", "marketing-kit", "--target", "codex",
                            "--scope", scope)
                    if scope == "project":
                        args += ("--project-root", str(Path.cwd()),)
                    self.assertEqual(
                        execute("agentplugins", {}, Path.cwd(), "codex",
                                "add", *args)["result"], "passed")
                    for changed in (
                            # Unique, plausible receipts swapped between
                            # dependencies were previously accepted.
                            [results[1], results[0], *results[2:]],
                            [{**results[0], "installation_id": "foreign-id"},
                             *results[1:]]):
                        bad_receipt = {**receipt, "_json": {**envelope, "data": {
                            **envelope["data"], "results": changed}}}
                        with patch.dict(execute.__globals__, {
                                "invoke": lambda *args: bad_receipt}):
                            with self.assertRaisesRegex(
                                    AssertionError, "receipt does not match"):
                                execute("agentplugins", {}, Path.cwd(), "codex",
                                        "add", *args)

    def test_marketing_kit_unchanged_dependency_actions_match_scoped_inventory(self):
        # A no-op command must not claim four foreign durable receipts while
        # the real selected-scope inventory and signed lock remain unchanged.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        execute = runner["execute"]
        aliases = tuple(runner["REQUIRED_DISTRIBUTIONS"])
        installed = {distribution: alias + "-id"
                     for alias, distribution in runner["REQUIRED_DISTRIBUTIONS"].items()}
        actions = [{"alias": alias, "client_id": "codex", "action": "unchanged",
                    "installation_id": alias + "-id"} for alias in aliases]
        for scope in ("user", "project"):
            for operation in ("add", "update"):
                with self.subTest(scope=scope, operation=operation):
                    data = {"result": "success", "outcome": "completed",
                            "scope": scope, "actions": actions, "results": []}
                    envelope = ({"result": "success", "data": data}
                                if operation == "add" else data)
                    response = {"exit_code": 0, "timeout": False, "_json": envelope}
                    args = (operation, "marketing-kit", "--target", "codex",
                            "--scope", scope)
                    if scope == "project":
                        args += ("--project-root", str(Path.cwd()),)
                    with patch.dict(execute.__globals__, {
                            "invoke": lambda *argv: response,
                            "inventory": lambda *argv: [],
                            "identities": lambda *argv: installed}):
                        self.assertEqual(execute(
                            "agentplugins", {}, Path.cwd(), "codex",
                            "no-op", *args)["result"], "passed")
                        for wrong_id in (None, "", "foreign-installation",
                                         actions[0]["installation_id"]):
                            changed = [dict(action) for action in actions]
                            changed[1]["installation_id"] = wrong_id
                            changed_data = {**data, "actions": changed}
                            bad = ({"result": "success", "data": changed_data}
                                   if operation == "add" else changed_data)
                            with patch.dict(execute.__globals__, {
                                    "invoke": lambda *argv: {
                                        **response, "_json": bad}}):
                                with self.assertRaisesRegex(
                                        AssertionError, "unchanged action does not match"):
                                    execute("agentplugins", {}, Path.cwd(),
                                            "codex", "no-op", *args)

    def test_marketing_kit_lock_requires_real_selected_scope_dependency_graph(self):
        # Four correct source keys can still conceal detached mandatory children.
        from copy import deepcopy
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        verify = runner["lock_ids"]
        required = runner["REQUIRED_DISTRIBUTIONS"]
        selectors = runner["REQUIRED_CHILD_SELECTORS"]
        pins = []
        for alias, distribution in required.items():
            pins.append({
                "alias": alias, "source_key": "directory:" + distribution,
                "source": {"registry": {"distribution": distribution}},
                "targets": ["codex"], "tree_digest": "sha256:" + "a" * 64,
                "manifest_digest": "sha256:" + "b" * 64,
                "required_by": ([] if alias == "marketing-kit" else
                                [{"alias": "marketing-kit",
                                  "selector": dict(selectors[alias])}]),
            })

        with TemporaryDirectory() as temporary:
            root = Path(temporary)
            lock = root / "uap.lock"

            def check(packages, target="codex"):
                lock.write_text(json.dumps({"packages": packages}), encoding="utf-8")
                return verify(root, target)

            self.assertEqual(check(pins),
                             {"directory:" + d for d in required.values()})

            def swap_source_keys(rows):
                # The overall set remains correct, but each signed pin points
                # to a different distribution than its declared alias/source.
                rows[0]["source_key"], rows[1]["source_key"] = (
                    rows[1]["source_key"], rows[0]["source_key"])

            # The old graph check accepted this connected but reparented
            # closure even though Marketing Kit no longer directly requires
            # Notion as recorded in the signed package manifest.
            chained = deepcopy(pins)
            chained[1]["required_by"][0]["alias"] = "hubspot-crm"
            with self.assertRaisesRegex(AssertionError, "direct required dependencies"):
                check(chained)

            # A redundant child-to-child edge still leaves all three signed
            # children direct under Marketing Kit; reachability alone passes.
            extra_edge = deepcopy(pins)
            extra_edge[2]["required_by"].append({"alias": "notion", "selector": {
                "kind": "release", "value": "1"}})
            with self.assertRaisesRegex(AssertionError, "child dependency edge"):
                check(extra_edge)

            for mutate in (
                    swap_source_keys,
                    lambda rows: rows[1].update(required_by=[]),
                    lambda rows: rows[1].update(targets=["claude"]),
                    lambda rows: rows[1]["source"]["registry"].update(
                        distribution="someone/foreign"),
                    lambda rows: rows[1].update(tree_digest="sha256:invalid"),
                    lambda rows: rows[1]["required_by"][0].update(alias="missing"),
                    lambda rows: rows[1]["required_by"][0]["selector"].update(value="0.2.0"),
                    lambda rows: rows[2]["required_by"][0]["selector"].update(
                        kind="release", value="1"),
                    lambda rows: rows[3]["required_by"][0].pop("selector"),
                    lambda rows: rows[1].update(alias="marketing-kit"),
                    lambda rows: rows[0].update(required_by=[
                        {"alias": "notion", "selector": {
                            "kind": "release", "value": "1"}}]),
            ):
                with self.subTest(change=mutate):
                    bad = deepcopy(pins)
                    mutate(bad)
                    with self.assertRaises(AssertionError):
                        check(bad)
            with self.assertRaisesRegex(AssertionError, "signed lock pin"):
                check(pins, "claude")

    def test_marketing_kit_negative_locked_restore_fixture_changes_one_digest(self):
        # The refusal must originate from a genuinely corrupt pin, not a
        # missing lock, invalid command or unavailable upstream package.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        alter = runner["corrupt_locked_child_digest"]
        original = {"packages": [
            {"alias": "marketing-kit", "tree_digest": "sha256:" + "a" * 64},
            {"alias": "notion", "tree_digest": "sha256:" + "b" * 64},
            {"alias": "hubspot-crm", "tree_digest": "sha256:" + "c" * 64},
            {"alias": "playwright", "tree_digest": "sha256:" + "d" * 64}]}
        with TemporaryDirectory() as temp:
            locked = Path(temp) / "uap.lock"
            locked.write_text(json.dumps(original) + "\n", encoding="utf-8")
            alter(locked)
            changed = json.loads(locked.read_text(encoding="utf-8"))
            expected = json.loads(json.dumps(original))
            expected["packages"][1]["tree_digest"] = "sha256:0" + "b" * 63
            self.assertEqual(changed, expected)
            for bad in ({"packages": []}, {"packages": [
                    {"alias": "notion", "tree_digest": "not-sha256"}]}):
                locked.write_text(json.dumps(bad), encoding="utf-8")
                with self.assertRaisesRegex(AssertionError, "negative.test|signed child"):
                    alter(locked)


    def test_marketing_kit_negative_lock_corruption_rejects_replaced_paths(self):
        # The fixture itself must not overwrite a foreign file between its
        # preflight lstat and the deliberate one-digest corruption.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        alter = runner["corrupt_locked_child_digest"]
        original = json.dumps({"packages": [
            {"alias": "notion", "tree_digest": "sha256:" + "b" * 64}]}) + "\n"
        for scope in ("user", "project"):
            for variant in ("replaced", "symlink", "hardlink"):
                with self.subTest(scope=scope, variant=variant), TemporaryDirectory() as temp:
                    root = Path(temp)
                    locked = root / scope / "uap.lock"
                    locked.parent.mkdir()
                    locked.write_text(original, encoding="utf-8")
                    expected_identity = locked.lstat()
                    foreign = root / "foreign"
                    if variant == "replaced":
                        locked.replace(root / "old-lock")
                        locked.write_text(original, encoding="utf-8")
                    elif variant == "symlink":
                        locked.replace(root / "old-lock")
                        foreign.write_text("foreign bytes", encoding="utf-8")
                        try:
                            locked.symlink_to(foreign)
                        except (OSError, NotImplementedError) as error:
                            self.skipTest(f"host cannot create symlinks: {error}")
                    else:
                        try:
                            os.link(locked, foreign)
                        except (OSError, NotImplementedError) as error:
                            self.skipTest(f"host cannot create hardlinks: {error}")
                    with self.assertRaisesRegex(AssertionError, "negative-test lock path"):
                        alter(locked, expected_identity)
                    if variant == "symlink":
                        self.assertEqual(foreign.read_text(encoding="utf-8"), "foreign bytes")
                    else:
                        self.assertEqual(locked.read_text(encoding="utf-8"), original)
                        if variant == "hardlink":
                            self.assertEqual(foreign.read_text(encoding="utf-8"), original)


    def test_marketing_kit_corrupt_locked_restore_refuses_user_and_project(self):
        # Both scopes must reach the real locked CLI refusal (not an invented
        # missing-file error), restore exact portable bytes, and run guards.
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        verify = runner["verify_corrupt_lock_refusal"]
        original = {"packages": [
            {"alias": "marketing-kit", "tree_digest": "sha256:" + "a" * 64},
            {"alias": "notion", "tree_digest": "sha256:" + "b" * 64}]}
        for scope in ("project", "user"):
            with self.subTest(scope=scope), TemporaryDirectory() as temporary:
                root = Path(temporary)
                home, data, project = (root / name for name in ("home", "data", "project"))
                for path in (home, data, project):
                    path.mkdir()
                env = {"HOME": str(home), "AGENTPLUGINS_HOME": str(data)}
                lock_file = (project if scope == "project" else data) / "uap.lock"
                lock_file.write_text(json.dumps(original) + "\n", encoding="utf-8")
                original_bytes = lock_file.read_bytes()
                invoked, checked = [], []

                def refuse(command, command_env, *_):
                    self.assertEqual(command_env["AGENTPLUGINS_HOME"], str(data))
                    expected = ["agentplugins", "install", "--locked", "--yes", "--scope", scope]
                    if scope == "project":
                        expected.extend(["--project-root", str(project)])
                    self.assertEqual(command, expected + ["--format", "json"])
                    invoked.append(command)
                    self.assertEqual(json.loads(lock_file.read_text())["packages"][1][
                        "tree_digest"], "sha256:0" + "b" * 63)
                    return {"exit_code": 1, "timeout": False,
                            "stderr_tail": (
                                "preflight notion/codex: acquired package tree digest "
                                + "sha256:" + "b" * 64 + " does not match expected "
                                + "sha256:0" + "b" * 63)}

                def preserved():
                    checked.append(lock_file.read_bytes())

                with patch.dict(verify.__globals__, {
                        "invoke": refuse,
                        "inventory": lambda *args: [],
                        "identities": lambda *args: {}}):
                    self.assertEqual(verify("agentplugins", env, project, "codex",
                                            scope, (preserved,)), 1)
                    self.assertEqual(lock_file.read_bytes(), original_bytes)
                    self.assertEqual(checked, [original_bytes])
                    self.assertEqual(invoked[0].count("--scope"), 1)
                    self.assertEqual(invoked[0][invoked[0].index("--scope") + 1], scope)
                    self.assertEqual("--project-root" in invoked[0], scope == "project")
                    for failed in (
                            {"exit_code": 0, "stderr_tail": "digest mismatch"},
                            {"exit_code": 1, "timeout": True,
                             "stderr_tail": "digest mismatch"},
                            {"exit_code": 1, "stderr_tail": "native client unavailable"},
                            {"exit_code": 1, "stderr_tail": "launcher cache lock timed out"},
                            {"exit_code": 1, "stderr_tail": "signed lock digest mismatch"},
                            {"exit_code": 1, "stderr_tail": "verify notion pinned manifest: remote download failed"},
                            {"exit_code": 1, "stderr_tail": "verify hubspot-crm pinned manifest; signed Directory publication differs from exact lock"},
                            {"exit_code": 1, "stderr_tail": (
                                "preflight notion/codex: acquired package tree digest "
                                + "sha256:" + "a" * 64 + " does not match expected "
                                + "sha256:0" + "b" * 63)},
                            {"exit_code": 1, "stderr_tail": (
                                "preflight notion/codex: acquired package tree digest "
                                + "sha256:" + "b" * 64 + " does not match expected "
                                + "sha256:1" + "b" * 63)}):
                        with self.subTest(failed=failed), patch.dict(
                                verify.__globals__, {
                                    "invoke": lambda *args: failed}):
                            with self.assertRaisesRegex(AssertionError, "corrupt"):
                                verify("agentplugins", env, project, "codex",
                                       scope, (preserved,))
                            self.assertEqual(lock_file.read_bytes(), original_bytes)
                    self.assertEqual(len(checked), 10)

    def test_marketing_kit_refusal_allows_only_derived_own_cache_additions(self):
        from runpy import run_path
        import hashlib

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        snapshot, check = runner["refusal_profile_snapshot"], runner["check_refusal_profile_unchanged"]
        for absent in (False, True):
            with self.subTest(absent_data=absent), TemporaryDirectory() as temporary:
                root = Path(temporary)
                home, data, project = (root / name for name in ("home", "data", "project"))
                home.mkdir()
                project.mkdir()
                if not absent:
                    data.mkdir(mode=0o700)
                env = {"HOME": str(home), "AGENTPLUGINS_HOME": str(data)}
                pin = {"tree_digest": "sha256:" + "b" * 64,
                       "manifest_digest": "sha256:" + "c" * 64}
                before = snapshot(env, project, {"packages": [pin]})
                own_before = runner["profile_snapshot"](env, project)
                if absent:
                    data.mkdir(mode=0o700)
                name, subject = next(iter(before["subjects"].items()))
                assessment = {"schema_version": 1, "subject": subject,
                              "scanner": {"id": "lintai", "version": "0.1.3"},
                              "policy": runner["REFUSAL_CACHE_POLICY"]}
                scanner = data / runner["REFUSAL_SCANNER_PATH"]
                files = {data / "directory-v1-cache.json": b"verified signed cache",
                         data / "directory-v1-cache.json.lock": b"",
                         data / name: json.dumps(assessment).encode(), scanner: b"pinned test binary"}
                for path, body in files.items():
                    for parent in reversed(path.relative_to(data).parents):
                        (data / parent).mkdir(mode=0o700, exist_ok=True)
                    path.write_bytes(body)
                    path.chmod(0o700 if path == scanner else 0o600)
                with patch.dict(check.__globals__, {
                        "REFUSAL_SCANNER_SHA256": hashlib.sha256(files[scanner]).hexdigest()}):
                    check(env, project, before)
                    # The peer guard keeps its full snapshot contract; even
                    # legitimate additions must fail if attributed to a peer.
                    with self.assertRaisesRegex(AssertionError, "isolated profile changed"):
                        runner["check_profile_unchanged"](env, project, own_before, "peer")
                    protected = snapshot(env, project, {"packages": [pin]})
                    cache = data / name
                    replacement = data / "replacement"
                    replacement.write_bytes(cache.read_bytes())
                    replacement.chmod(0o600)
                    replacement.replace(cache)
                    with self.assertRaisesRegex(AssertionError, "existing data entry"):
                        check(env, project, protected)

    def test_marketing_kit_refusal_rejects_state_native_foreign_and_unknown_cache(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        mutations = (
            "data/state-v2.json", "data/store/package", "data/managed/package",
            "data/operations-v2/receipt", "data/uap.toml", "data/uap.lock",
            "home/.codex/config.toml", "project/.uap/state-v2.json",
            "home/foreign.txt", "project/foreign.txt",
            "data/security/unknown", "data/security/assessments/" + "a" * 64 + ".json",
            "data/security/assessments/.assessment-temp.tmp",
            "data/security/lintai/0.1.4/linux-amd64/lintai",
        )
        for relative in mutations:
            with self.subTest(path=relative), TemporaryDirectory() as temporary:
                root = Path(temporary)
                home, data, project = (root / name for name in ("home", "data", "project"))
                for directory in (home, data, project):
                    directory.mkdir(mode=0o700)
                env = {"HOME": str(home), "AGENTPLUGINS_HOME": str(data)}
                path = root / relative
                if path.name in ("foreign.txt", "uap.toml", "uap.lock"):
                    path.write_text("original")
                before = runner["refusal_profile_snapshot"](env, project, {})
                path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
                path.write_text("unexpected")
                path.chmod(0o600)
                with self.assertRaises(AssertionError):
                    runner["check_refusal_profile_unchanged"](env, project, before)

    def test_marketing_kit_refusal_rejects_unsafe_cache_entries(self):
        from runpy import run_path

        runner = run_path(str(Path(__file__).resolve().parent /
                              "marketing-kit-project-release-e2e.py"))
        for mutation in ("symlink-file", "symlink-directory", "fifo", "scanner",
                         "assessment-subject", "assessment-policy", "mode", "root-mode"):
            with self.subTest(mutation=mutation), TemporaryDirectory() as temporary:
                if mutation in ("mode", "root-mode") and os.name != "posix":
                    self.skipTest("POSIX permission bits are not observable on this host")
                root = Path(temporary)
                home, data, project = (root / name for name in ("home", "data", "project"))
                for directory in (home, data, project):
                    directory.mkdir(mode=0o700)
                env = {"HOME": str(home), "AGENTPLUGINS_HOME": str(data)}
                pin = {"tree_digest": "sha256:" + "b" * 64,
                       "manifest_digest": "sha256:" + "c" * 64}
                before = runner["refusal_profile_snapshot"](env, project, {"packages": [pin]})
                if mutation == "root-mode":
                    data.chmod(0o755)
                elif mutation == "symlink-directory":
                    outside = root / "outside"
                    outside.mkdir()
                    try:
                        (data / "security").symlink_to(outside, target_is_directory=True)
                    except (OSError, NotImplementedError) as error:
                        self.skipTest(f"host cannot create symlinks: {error}")
                elif mutation.startswith("assessment-"):
                    name, subject = next(iter(before["subjects"].items()))
                    path = data / name
                    for parent in reversed(path.relative_to(data).parents):
                        (data / parent).mkdir(mode=0o700, exist_ok=True)
                    body = {"schema_version": 1, "subject": subject,
                            "scanner": {"id": "lintai", "version": "0.1.3"},
                            "policy": dict(runner["REFUSAL_CACHE_POLICY"])}
                    if mutation == "assessment-subject":
                        body["subject"] = {**subject, "tree_digest": "sha256:" + "d" * 64}
                    else:
                        body["policy"]["version"] = 99
                    path.write_text(json.dumps(body))
                    path.chmod(0o600)
                else:
                    path = data / (runner["REFUSAL_SCANNER_PATH"] if mutation == "scanner"
                                   else "directory-v1-cache.json")
                    for parent in reversed(path.relative_to(data).parents):
                        (data / parent).mkdir(mode=0o700, exist_ok=True)
                    if mutation == "symlink-file":
                        outside = root / "outside"
                        outside.write_text("foreign")
                        try:
                            path.symlink_to(outside)
                        except (OSError, NotImplementedError) as error:
                            self.skipTest(f"host cannot create symlinks: {error}")
                    elif mutation == "fifo":
                        if not hasattr(os, "mkfifo"):
                            self.skipTest("host cannot create FIFO")
                        os.mkfifo(path, mode=0o600)
                    else:
                        path.write_text("untrusted")
                        path.chmod(0o700 if mutation == "scanner" else 0o644)
                with self.assertRaises(AssertionError):
                    runner["check_refusal_profile_unchanged"](env, project, before)
