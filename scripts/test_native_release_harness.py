"""Controlled subprocess regressions; no vendor app, model or external MCP call."""
import importlib.util
import json
import os
import select
import subprocess
import tempfile
import unittest
from pathlib import Path

def load(name, leaf):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).parent / "e2e" / leaf)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

class NativeHarnessTests(unittest.TestCase):
    def test_openclaw_node_override_with_another_basename(self):
        module = load("openclaw_native", "openclaw-native.py")
        with tempfile.TemporaryDirectory() as parent:
            root = Path(parent)
            node = root / "node22"
            node.write_text("#!/bin/sh\nprintf selected-node\n")
            node.chmod(0o700)
            run = module.Run(root / "run", Path("/bin/true"), Path("/bin/true"), node, Path("/bin/true"))
            result = subprocess.run(["node"], cwd=run.work, env=run.env, capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0)
            self.assertEqual(result.stdout, b"selected-node")
            self.assertEqual((run.root / "bin" / "node").resolve(), node.resolve())

    def test_zed_proof_checks_real_argv_boundaries(self):
        module = load("zed_native", "zed-native.py")
        probe = os.environ.get("AGENTPLUGINS_NATIVE_PROBE_BIN")
        if not probe:
            self.skipTest("explicit controlled native probe binary required")
        for args, accepted in [(["&&", "$HOME", "<x>"], True), (["&& $HOME <x>"], False)]:
            with self.subTest(args=args), tempfile.TemporaryDirectory() as parent:
                root = Path(parent)
                run = module.Run.__new__(module.Run)
                run.root, run.events, run.nonce = root, root / "events.jsonl", "proof"
                run.env = {"PATH": "/usr/bin:/bin"}
                env = {"UAP_TEST_ROOT": str(root), "UAP_TEST_EVENTS": str(run.events),
                       "UAP_TEST_NONCE": "proof-r1", "UAP_TEST_REPORT_ARGV": "1"}
                proc = subprocess.Popen([probe, *args], cwd=root, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE)
                try:
                    message = {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {"protocolVersion": "2025-11-25"}}
                    proc.stdin.write((json.dumps(message) + "\n").encode())
                    proc.stdin.flush()
                    self.assertTrue(select.select([proc.stdout], [], [], 10)[0], "probe initialization timed out")
                    self.assertIn("result", json.loads(proc.stdout.readline()))
                    event = json.loads(run.events.read_text().splitlines()[0])
                    self.assertEqual(event["argv"], args)
                    if accepted:
                        run.literal_argv(proc.pid, "r1")
                    else:
                        with self.assertRaisesRegex(RuntimeError, "argument array"):
                            run.literal_argv(proc.pid, "r1")
                finally:
                    proc.stdin.close()
                    proc.wait(timeout=5)
                    proc.stdout.close()

if __name__ == "__main__":
    unittest.main()
