"""Validate Claude preflight deduplication from source only; no test methods execute."""
import argparse
import ast
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import subprocess

BASE = "ee6d714f9f684a5baf4b6740e4e8cb0481918be5"
BASE_TREE = "fa9f279164dc3060ebe300db608963060a9d4d19"
WORKFLOW = ".github/workflows/marketing-kit-project-release-e2e.yml"
DISCOVERY = "scripts/test_marketing_kit_claude_discovery.py"
RETIREMENT = "scripts/test_marketing_kit_claude_retirement.py"
OLD_PINS = {
  ".github/workflows/marketing-kit-project-release-e2e.yml": "7d1c957e25d528fddd36734db2b95ee55ccfc994",
  "scripts/claude_cache_retirement_audit.py": "ecb56574b3e892be42cb6c79c3df346268c522c6",
  "scripts/codex_runtime_audit.py": "759b35886a434a7f17e2c36d8fd93d6a12bbe45d",
  "scripts/live-install-audit.py": "ceab34554b6851be09fae9dbc5345fdd753bd0f8",
  "scripts/marketing-kit-project-release-e2e.py": "af2ac520fbd9adee43b411864df73b0ea3b936de",
  "scripts/marketing_kit_claude_discovery.py": "7f1e14c453d7e9f8bcabcfed7bb4343343bf5743",
  "scripts/marketing_kit_claude_retirement.py": "c96774600899745327892d6e24e9a47c68c0ee2a",
  "scripts/marketing_kit_codex_profile.py": "7214510d013d7077fa0cc8adf949ec82778c9574",
  "scripts/native_client_project_artifacts.py": "bfcb69f1393b9b5671062da6e40dce54b3ea7951",
  "scripts/native_client_research.py": "c28e5f88dc26fa58efd45492b41ad899e6335605",
  "scripts/test_live_install_audit_env.py": "1d4c36f2b7e6b64233a037634a644f52013ccf7c",
  "scripts/test_marketing_kit_claude_discovery.py": "1c1d1fa5cde86130ff24dfaf102bcfb8ad8eab58",
  "scripts/test_marketing_kit_claude_retirement.py": "0ad598ed18ba88f3e0589b191b380461c866c7b2",
  "scripts/test_marketing_kit_codex_profile.py": "37159810eb32778cee838d1ec540012c3b2da04a",
  "scripts/test_marketing_kit_codex_sqlite.py": "0f01d6fab0a0fdda7205d418797bafc6a605e947",
  "scripts/test_marketing_kit_copilot_refusal.py": "6f7516aa1e8ec435b572d93190a61ffc57743d55",
  "scripts/test_marketing_kit_peer_initialization.py": "7faacd179627922f0bc48d4a4ea317bafac9d356",
  "scripts/test_marketing_kit_policy_boundary.py": "c17da88d634165cc7de087ae275933ac997f8002"
}
NEW_PINS = {WORKFLOW:"43b74949ae4420b56dbd848f71775338e217e67d",
            DISCOVERY:"7bef17e6cadd821a1a23142d6e0db96ce9ab210c"}
WILDCARD = "python3 -m unittest discover -s scripts -p 'test_marketing_kit_claude_*.py'"
DISCOVERY_COMMAND = "python3 -m unittest discover -s scripts -p 'test_marketing_kit_claude_discovery.py'"
RETIREMENT_COMMAND = "python3 -m unittest discover -s scripts -p test_marketing_kit_claude_retirement.py"
ID_SHA = "1d594ad128a4b1ca4e10eac86ae67811b27d49dd52837931677a2bb428061bcd"

def require(value, reason):
    if not value:
        raise ValueError(reason)

def sha(body):
    return hashlib.sha256(body).hexdigest()

def unique_pairs(items):
    result = {}
    for key,value in items:
        require(key not in result,"duplicate_manifest_key")
        result[key] = value
    return result

def git(root,*args):
    result = subprocess.run(["git","-C",str(root),*args],check=True,
        stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,timeout=30)
    require(len(result.stdout) <= 2 << 20,"bounded_git")
    return result.stdout

def git_text(root,*args):
    return git(root,*args).decode("utf-8").strip()

def blob(body):
    return hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest()

def source_ids(body,path):
    """Only direct unittest.TestCase methods; never import or execute source."""
    tree = ast.parse(body.decode("utf-8"),filename=path)
    require(not any(isinstance(node,(ast.FunctionDef,ast.AsyncFunctionDef))
                    and node.name == "load_tests" for node in tree.body),"no_load_tests")
    for node in tree.body:
        if isinstance(node,ast.ImportFrom):
            require(not (node.module == "unittest"
                         and any(alias.name in ("TestCase","*") for alias in node.names)),
                    "no_imported_testcase")
    ids = []
    module = Path(path).stem
    for node in tree.body:
        if not isinstance(node,ast.ClassDef):
            continue
        methods = [child for child in node.body
                   if isinstance(child,(ast.FunctionDef,ast.AsyncFunctionDef))
                   and child.name.startswith("test_")]
        if not methods:
            continue
        require(len(node.bases) == 1 and isinstance(node.bases[0],ast.Attribute)
                and isinstance(node.bases[0].value,ast.Name)
                and node.bases[0].value.id == "unittest" and node.bases[0].attr == "TestCase"
                and not node.keywords,"direct_unittest_class")
        for method in methods:
            require(isinstance(method,ast.FunctionDef),"synchronous_test_method")
            ids.append(module + "." + node.name + "." + method.name)
    require(len(ids) == len(set(ids)),"unique_direct_ids")
    return sorted(ids)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source",required=True,type=Path)
    parser.add_argument("--manifest",required=True,type=Path)
    parser.add_argument("--manifest-sha256",required=True)
    args = parser.parse_args()
    manifest_bytes = args.manifest.read_bytes()
    require(len(manifest_bytes) <= 8192 and sha(manifest_bytes) == args.manifest_sha256,
            "immutable_manifest")
    m = json.loads(manifest_bytes,object_pairs_hook=unique_pairs)
    require(m["schema_version"] == 1 and m["base_commit"] == BASE and m["base_tree"] == BASE_TREE
            and m["files"] == NEW_PINS,"closed_manifest")
    require(all(type(m[key]) is str and re.fullmatch("[0-9a-f]{40}",m[key])
                for key in ("candidate_commit","candidate_tree")),"actual_candidate_fields")
    root = args.source.resolve(strict=True)
    require(git_text(root,"rev-parse","HEAD") == m["candidate_commit"]
            and git_text(root,"rev-parse","HEAD^{tree}") == m["candidate_tree"]
            and git_text(root,"show","-s","--format=%P","HEAD") == BASE,"candidate_identity")
    require(not git_text(root,"status","--porcelain","--untracked-files=all"),"clean_candidate")
    require(git_text(root,"rev-parse",BASE + "^{tree}") == BASE_TREE,"exact_base_tree")
    require(set(git_text(root,"diff-tree","--no-commit-id","--name-only","-r","HEAD").splitlines())
            == set(NEW_PINS),"exact_two_file_delta")
    old,new = {},{}
    for path,pin in OLD_PINS.items():
        old[path] = git(root,"show",BASE + ":" + path)
        new[path] = git(root,"show","HEAD:" + path)
        require(blob(old[path]) == pin and blob(new[path]) == NEW_PINS.get(path,pin)
                and blob((root/path).read_bytes()) == NEW_PINS.get(path,pin),"exact_source_pins")
    old_workflow,new_workflow = old[WORKFLOW].decode(),new[WORKFLOW].decode()
    require(old_workflow.count(WILDCARD) == 1
            and old_workflow.replace(WILDCARD,DISCOVERY_COMMAND) == new_workflow,
            "exact_workflow_replacement")
    old_assert = '        self.assertIn("' + WILDCARD + '", workflow)\n'
    new_asserts = ('        self.assertIn("' + RETIREMENT_COMMAND + '", workflow)\n'
                   '        self.assertIn("' + DISCOVERY_COMMAND + '", workflow)\n')
    require(old[DISCOVERY].count(old_assert.encode()) == 1
            and old[DISCOVERY].replace(old_assert.encode(),new_asserts.encode()) == new[DISCOVERY],
            "exact_contract_replacement")
    expected_paths = {DISCOVERY,RETIREMENT}
    for revision in (BASE,"HEAD"):
        paths = git_text(root,"ls-tree","-r","--name-only",revision,"scripts").splitlines()
        matching = {p for p in paths if re.fullmatch(r"scripts/test_marketing_kit_claude_.*\.py",p)}
        require(matching == expected_paths,"exact_wildcard_namespace")
    old_ids = {p:source_ids(old[p],p) for p in expected_paths}
    new_ids = {p:source_ids(new[p],p) for p in expected_paths}
    require(old_ids == new_ids and len(old_ids[RETIREMENT]) == 78
            and len(old_ids[DISCOVERY]) == 11,"same_canonical_ids")
    canonical = sorted(old_ids[RETIREMENT] + old_ids[DISCOVERY])
    require(len(set(canonical)) == 89,"unique_claude_ids")
    identity_bytes = ("\n".join(canonical) + "\n").encode()
    require(len(identity_bytes) == 12546 and sha(identity_bytes) == ID_SHA,"pinned_id_inventory")
    old_selected = old_ids[RETIREMENT] + canonical
    new_selected = new_ids[RETIREMENT] + new_ids[DISCOVERY]
    require(set(old_selected) == set(new_selected) == set(canonical)
            and len(new_selected) == len(set(new_selected)),"same_unique_coverage")
    counts = Counter(old_selected)
    require(all(counts[i] == 2 for i in old_ids[RETIREMENT])
            and all(counts[i] == 1 for i in old_ids[DISCOVERY]),"only_duplicate_retirement")
    genuine = ("test_marketing_kit_claude_retirement.SignedClosureRetirementContracts."
               "test_real_native_four_plugin_initialize_retains_only_bound_passive_usage")
    require(new_selected.count(genuine) == 1,"genuine_fixture_exactly_once")
    pattern = re.compile(r"^\s*(python3 -m unittest[^\n]*)$",re.M)
    old_commands,new_commands = pattern.findall(old_workflow),pattern.findall(new_workflow)
    require(len(old_commands) == len(new_commands) == 8
            and [c.replace(WILDCARD,DISCOVERY_COMMAND) for c in old_commands] == new_commands,
            "all_original_preflight_commands")
    unchanged_commands = [(a,b) for a,b in zip(old_commands,new_commands) if
                          not a.startswith(RETIREMENT_COMMAND) and not a.startswith(WILDCARD)]
    require(len(unchanged_commands) == 6 and all(a == b for a,b in unchanged_commands),
            "other_six_commands_byte_identical")
    others = [
        ("scripts/test_live_install_audit_env.py",174,"marketing_kit_"),
        ("scripts/test_marketing_kit_codex_sqlite.py",5,None),
        ("scripts/test_marketing_kit_codex_profile.py",12,None),
        ("scripts/test_marketing_kit_policy_boundary.py",4,None),
        ("scripts/test_marketing_kit_copilot_refusal.py",21,None),
        ("scripts/test_marketing_kit_peer_initialization.py",2,None)]
    other_ids = []
    for path,count,filter_ in others:
        selected = source_ids(new[path],path)
        if filter_:
            selected = [identity for identity in selected if filter_ in identity]
        require(len(selected) == count,"unchanged_selected_test_count")
        other_ids.extend(selected)
    require(len(other_ids) == 218 and len(set(other_ids)) == 218
            and not set(other_ids).intersection(canonical),"all_unique_other_tests")
    require(len(old_selected)+len(other_ids) == 385
            and len(new_selected)+len(other_ids) == 307,"old_new_selected_totals")
    receipt = {"kind":"claude_preflight_dedup_source_validation","status":"source-verified",
        "candidate":{"head":m["candidate_commit"],"tree":m["candidate_tree"],"parent":BASE},
        "manifest_sha256":sha(manifest_bytes),"changed_files":NEW_PINS,
        "unchanged_marketing_pins":{p:v for p,v in OLD_PINS.items() if p not in NEW_PINS},
        "claude_unique_ids":89,"claude_id_bytes":12546,"claude_id_sha256":ID_SHA,
        "old_selected_count":385,"new_selected_count":307,"all_unique_count":307,
        "retirement_tests":78,"discovery_tests":11,"genuine_fixture_selected_once":True,
        "other_six_commands_byte_identical":True,"test_methods_executed":False,
        "native_calls_performed":False,"runtime_pass_qualified":False,
        "boundary":"Source-only exact coverage deduplication; does not prove or fix the original native empty-temporary cause."}
    print(json.dumps(receipt,sort_keys=True),flush=True)

if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        reason = error.args[0] if error.args else ""
        print(json.dumps({"status":"source-validation-failed",
            "reason":reason if isinstance(reason,str) and re.fullmatch("[A-Za-z][A-Za-z0-9_]{0,95}",reason) else "redacted",
            "error_type":type(error).__name__,"runtime_pass_qualified":False}),flush=True)
        raise SystemExit(1)
