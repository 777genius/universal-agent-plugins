#!/usr/bin/env python3
"""Fetch only the digest-pinned upstream bubblewrap archive for Grok CI."""
import argparse
import hashlib
from pathlib import Path
import subprocess
import tempfile
import time


URL = "https://github.com/containers/bubblewrap/releases/download/v0.13.1/bubblewrap-0.13.1.tar.xz"
ARCHIVE_BYTES = 129472
ARCHIVE_SHA256 = "0e85c8702248b8dd64144f594147553650cdd0e4c951690345faace79c217c4d"
MAX_ATTEMPTS = 3
TIMEOUT_SECONDS = 120


def fetch_archive(output):
    # Match the pinned-scanner fetch policy: retry only expired GitHub release
    # redirects, always from the original public URL, with one total deadline.
    deadline = time.monotonic() + TIMEOUT_SECONDS
    with tempfile.TemporaryDirectory(prefix="grok-bubblewrap-fetch-", dir=output.parent) as temporary:
        archive = Path(temporary) / "archive.tar.xz"
        for attempt in range(MAX_ATTEMPTS):
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise TimeoutError("pinned bubblewrap download exceeded its time budget")
            command = [
                "curl", "--fail", "--location", "--silent", "--show-error",
                "--proto", "=https", "--proto-redir", "=https", "--tlsv1.2",
                "--max-redirs", "5", "--max-time", str(remaining),
                "--max-filesize", str(ARCHIVE_BYTES), "--write-out", "%{http_code}",
                "--output", str(archive),
            ]
            if attempt:
                command += ["--header", "Cache-Control: no-cache"]
            command.append(URL)
            result = subprocess.run(command, capture_output=True, text=True, timeout=remaining, check=False)
            if result.returncode == 0 and result.stdout == "200":
                break
            if result.returncode != 22 or result.stdout != "618" or attempt == MAX_ATTEMPTS - 1:
                raise RuntimeError(f"pinned bubblewrap download failed: curl exit {result.returncode}, HTTP {result.stdout!r}")
        if time.monotonic() >= deadline:
            raise TimeoutError("pinned bubblewrap download exceeded its time budget")
        if archive.stat().st_size != ARCHIVE_BYTES:
            raise ValueError("pinned bubblewrap archive size changed")
        body = archive.read_bytes()
        if hashlib.sha256(body).hexdigest() != ARCHIVE_SHA256:
            raise ValueError("pinned bubblewrap archive digest changed")
        # Never replace an existing output, including a symlink. Publish only
        # after the original size and digest have both been verified.
        with output.open("xb") as destination:
            destination.write(body)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, type=Path)
    fetch_archive(parser.parse_args().output)


if __name__ == "__main__":
    main()
