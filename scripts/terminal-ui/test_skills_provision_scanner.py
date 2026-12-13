"""Bounded tests for refreshing expired pinned scanner release redirects."""
import io
import urllib.error
import unittest
from unittest.mock import call, patch

import provision_scanner as scanner


class Response:
    def __init__(self, body):
        self.body = body
        self.closed = False

    def __enter__(self):
        return self

    def __exit__(self, *_):
        self.closed = True

    def read(self, limit):
        return self.body[:limit]


def expired(url):
    return urllib.error.HTTPError(url, 618, "expired signed release redirect", {}, io.BytesIO(b"jwt:expired"))


class ProvisionScannerRetryTests(unittest.TestCase):
    def test_618_retries_original_url_with_no_cache_and_returns_pinned_bytes(self):
        url = "https://github.com/777genius/lintai/releases/download/v0.1.3/scanner.tar.gz"
        requests = []
        response = Response(b"exact pinned archive bytes")

        def open_url(request, timeout):
            requests.append((request.full_url, request.get_header("Cache-control"), timeout))
            if len(requests) == 1:
                # The 618 belongs to the redirected, time-limited asset URL. The
                # next request must restart at the original GitHub release URL.
                raise expired("https://release-assets.githubusercontent.com/signed?jwt=expired")
            return response

        with patch.object(scanner.urllib.request, "urlopen", side_effect=open_url), \
             patch.object(scanner.time, "sleep") as sleep, \
             patch.object(scanner.time, "monotonic", side_effect=(10.0, 10.0, 10.1, 10.1)):
            body = scanner.download_release_asset(url, timeout=120)

        self.assertEqual(body, b"exact pinned archive bytes")
        self.assertEqual([x[0] for x in requests], [url, url])
        self.assertIsNone(requests[0][1])
        self.assertEqual(requests[1][1], "no-cache")
        self.assertLessEqual(requests[1][2], requests[0][2])
        sleep.assert_called_once_with(0.2)
        self.assertTrue(response.closed)

    def test_repeated_618_is_bounded_and_fails_closed(self):
        url = "https://github.com/777genius/lintai/releases/download/v0.1.3/scanner.tar.gz"
        requests = []

        def open_url(request, timeout):
            requests.append((request.full_url, request.get_header("Cache-control")))
            raise expired(request.full_url)

        with patch.object(scanner.urllib.request, "urlopen", side_effect=open_url), \
             patch.object(scanner.time, "sleep") as sleep:
            with self.assertRaises(urllib.error.HTTPError) as caught:
                scanner.download_release_asset(url)

        self.assertEqual(caught.exception.code, 618)
        self.assertEqual(len(requests), 3)
        self.assertTrue(all(request[0] == url for request in requests))
        self.assertEqual([request[1] for request in requests], [None, "no-cache", "no-cache"])
        self.assertEqual(sleep.call_args_list, [call(0.2), call(0.4)])

    def test_permanent_http_statuses_are_not_retried(self):
        url = "https://github.com/777genius/lintai/releases/download/v0.1.3/scanner.tar.gz"
        for status in (401, 403, 404, 429, 500):
            with self.subTest(status=status):
                requests = []

                def open_url(request, timeout):
                    requests.append(request.full_url)
                    raise urllib.error.HTTPError(request.full_url, status, "permanent refusal", {}, io.BytesIO())

                with patch.object(scanner.urllib.request, "urlopen", side_effect=open_url), \
                     patch.object(scanner.time, "sleep") as sleep:
                    with self.assertRaises(urllib.error.HTTPError) as caught:
                        scanner.download_release_asset(url)
                self.assertEqual(caught.exception.code, status)
                self.assertEqual(requests, [url])
                sleep.assert_not_called()

    def test_retry_deadline_is_shared_not_reset_per_attempt(self):
        url = "https://github.com/777genius/lintai/releases/download/v0.1.3/scanner.tar.gz"
        requests = []
        now = [0.0]

        def clock():
            return now[0]

        def sleep(delay):
            now[0] += delay

        def open_url(request, timeout):
            requests.append((request.full_url, timeout))
            raise expired(request.full_url)

        with patch.object(scanner.urllib.request, "urlopen", side_effect=open_url), \
             patch.object(scanner.time, "sleep", side_effect=sleep), \
             patch.object(scanner.time, "monotonic", side_effect=clock):
            with self.assertRaises(TimeoutError):
                scanner.download_release_asset(url, timeout=0.3)

        self.assertEqual(len(requests), 2)
        self.assertAlmostEqual(requests[0][1], 0.3)
        self.assertAlmostEqual(requests[1][1], 0.1)
        self.assertLessEqual(now[0], 0.3)


if __name__ == '__main__':
    unittest.main()
