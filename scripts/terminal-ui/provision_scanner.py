#!/usr/bin/env python3
"""Provision only the pinned scanner; never provision or execute clients."""
import argparse
import importlib.util
import json
from pathlib import Path
import time
import urllib.error
import urllib.request


MAX_ATTEMPTS = 3
RETRY_DELAYS = (0.2, 0.4)
MAX_ARCHIVE_BYTES = 100 << 20


def download_release_asset(url, timeout=120):
    """Fetch the original pinned URL, refreshing only an expired GitHub redirect.

    HTTP 618 is the observed expired signed-release redirect response. A retry
    always starts at the original public URL (never the expired CDN URL), adds
    Cache-Control: no-cache, and remains within the original total time budget.
    All other HTTP statuses fail immediately; callers still verify the pinned
    SHA-256 before writing any bytes.
    """
    deadline = time.monotonic() + timeout
    for attempt in range(MAX_ATTEMPTS):
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            raise TimeoutError("pinned scanner download exceeded its time budget")
        headers = {"Cache-Control": "no-cache"} if attempt else {}
        request = urllib.request.Request(url, headers=headers)
        try:
            with urllib.request.urlopen(request, timeout=remaining) as response:
                return response.read(MAX_ARCHIVE_BYTES)
        except urllib.error.HTTPError as error:
            if error.code != 618 or attempt == MAX_ATTEMPTS - 1:
                raise
            error.close()
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise TimeoutError("pinned scanner download exceeded its time budget") from error
            time.sleep(min(RETRY_DELAYS[attempt], remaining))
    raise AssertionError("unreachable scanner download retry state")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--target', required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    spec = importlib.util.spec_from_file_location('native_matrix', Path(__file__).resolve().parents[1] / 'run-native-client-matrix.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    _, repo, version, archive, digest, basename = module.PINS[args.target]['lintai']
    url = f'https://github.com/{repo}/releases/download/{version}/{archive}'
    body = download_release_asset(url)
    module.verify_digest(body, digest)
    args.output.mkdir(parents=True, exist_ok=True)
    (args.output / archive).write_bytes(body)
    (args.output / 'scanner.json').write_text(json.dumps({'url': url, 'digest': digest}))


if __name__ == '__main__':
    main()
