"""Pinned bubblewrap acquisition keeps authority across expired redirects."""
import hashlib
from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import grok_bubblewrap_fetch as fetcher


class BubblewrapFetchTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.output = self.root / "bubblewrap.tar.xz"
        self.body = b"pinned upstream fixture"
        self.calls = []
        for name, value in (("ARCHIVE_BYTES", len(self.body)),
                            ("ARCHIVE_SHA256", hashlib.sha256(self.body).hexdigest())):
            mock = patch.object(fetcher, name, value)
            mock.start()
            self.addCleanup(mock.stop)

    def curl(self, statuses, body=None):
        statuses = iter(statuses)

        def run(command, **options):
            self.calls.append((command, options))
            status = next(statuses)
            if status == "200":
                Path(command[command.index("--output") + 1]).write_bytes(self.body if body is None else body)
            return SimpleNamespace(returncode=0 if status == "200" else 22, stdout=status)
        return patch.object(fetcher.subprocess, "run", side_effect=run)

    def test_expired_redirect_restarts_pinned_url_with_no_cache_then_verifies(self):
        with self.curl(["618", "200"]), patch.object(fetcher.time, "monotonic", side_effect=[0, 0, 50, 51]):
            fetcher.fetch_archive(self.output)
        self.assertEqual(self.output.read_bytes(), self.body)
        self.assertEqual(len(self.calls), 2)
        for command, options in self.calls:
            self.assertEqual(command[-1], fetcher.URL)
            self.assertEqual(command[command.index("--proto") + 1], "=https")
            self.assertEqual(command[command.index("--proto-redir") + 1], "=https")
            self.assertIn("--tlsv1.2", command)
            self.assertEqual(command[command.index("--max-filesize") + 1], str(len(self.body)))
            self.assertEqual(float(command[command.index("--max-time") + 1]), options["timeout"])
        self.assertNotIn("--header", self.calls[0][0])
        self.assertEqual(self.calls[1][0][self.calls[1][0].index("--header") + 1], "Cache-Control: no-cache")
        self.assertEqual([options["timeout"] for _, options in self.calls], [120, 70])
        self.assertEqual(list(self.root.iterdir()), [self.output])

    def test_repeated_expiry_stops_after_three_attempts_without_output(self):
        with self.curl(["618"] * 3), self.assertRaises(RuntimeError):
            fetcher.fetch_archive(self.output)
        self.assertEqual(len(self.calls), 3)
        self.assertTrue(all(command[-1] == fetcher.URL for command, _ in self.calls))
        self.assertFalse(self.output.exists())
        self.assertEqual(list(self.root.iterdir()), [])

    def test_other_http_failures_do_not_retry(self):
        for status in ("401", "403", "404", "429", "500"):
            with self.subTest(status=status):
                self.calls.clear()
                with self.curl([status]), self.assertRaises(RuntimeError):
                    fetcher.fetch_archive(self.output)
                self.assertEqual(len(self.calls), 1)
                self.assertFalse(self.output.exists())

    def test_deadline_is_not_reset_after_expiry(self):
        with self.curl(["618"]), patch.object(fetcher.time, "monotonic", side_effect=[0, 0, 121]):
            with self.assertRaises(TimeoutError):
                fetcher.fetch_archive(self.output)
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(list(self.root.iterdir()), [])

    def test_transport_timeout_is_not_retried(self):
        with patch.object(fetcher.subprocess, "run", side_effect=subprocess.TimeoutExpired("curl", 120)) as run:
            with self.assertRaises(subprocess.TimeoutExpired):
                fetcher.fetch_archive(self.output)
        run.assert_called_once()
        self.assertFalse(self.output.exists())

    def test_changed_digest_and_size_never_publish(self):
        for body in (b"x" * len(self.body), self.body + b"x", self.body[:-1]):
            with self.subTest(body=body):
                with self.curl(["200"], body), self.assertRaises(ValueError):
                    fetcher.fetch_archive(self.output)
                self.assertFalse(self.output.exists())
                self.assertEqual(list(self.root.iterdir()), [])

    def test_existing_file_and_symlink_are_never_replaced(self):
        victim = self.root / "retained"
        victim.write_bytes(b"retained")
        for symlink in (False, True):
            with self.subTest(symlink=symlink):
                if symlink:
                    self.output.symlink_to(victim)
                else:
                    self.output.write_bytes(b"existing")
                with self.curl(["200"]), self.assertRaises(FileExistsError):
                    fetcher.fetch_archive(self.output)
                self.assertEqual(victim.read_bytes(), b"retained")
                self.assertEqual(self.output.read_bytes(), b"retained" if symlink else b"existing")
                self.output.unlink()


if __name__ == "__main__":
    unittest.main()
