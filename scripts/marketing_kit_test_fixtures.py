"""Owned inert executable fixtures; never depend on host interpreter custody."""
from pathlib import Path


def private_codex_executable(root):
    """Create one fresh canonical image for mocked native version/inventory calls.

    Tests do not execute this image. An accidental execution fails closed;
    externally managed Python permissions and hardlinks supply no authority.
    """
    path = Path(root).resolve(strict=True) / "unit-codex-fixture"
    with path.open("xb") as stream:
        stream.write(b"#!/bin/sh\nexit 97\n")
    path.chmod(0o755)
    return str(path)
