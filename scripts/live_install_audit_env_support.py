"""Shared disposable fixtures for the live-install audit contract suite."""
import importlib.util
import os
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
COPILOT_TRUST_FIXTURE_SUPPORTED = (hasattr(os, "getuid") and os.open in os.supports_dir_fd
                                   and hasattr(os, "O_NOFOLLOW") and hasattr(os, "O_DIRECTORY"))


def load_audit():
    file = Path(__file__).resolve().parent / "live-install-audit.py"
    spec = importlib.util.spec_from_file_location("live_install_audit", file)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    # Unit fixtures inject native executables explicitly, never from the host.
    module.AGENT_BINARIES.clear()
    return module
