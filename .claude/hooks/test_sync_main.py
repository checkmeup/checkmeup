"""Tests for sync_main.py: run with `python3 -m unittest discover -s .claude/hooks`."""

import os
import subprocess  # nosec B404 - fixed argv below, never shell=True
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from sync_main import sync_main  # noqa: E402


def _git(*argv: str) -> str:
    out = subprocess.run(  # nosec B603 B607 - fixed argv, no shell
        ["git", "-c", "user.name=t", "-c", "user.email=t@t", *argv], check=True, capture_output=True, text=True
    )
    return out.stdout.strip()


class SyncMainTest(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        root = self._tmp.name
        self.origin = os.path.join(root, "origin.git")
        self.upstream = os.path.join(root, "upstream")
        self.clone = os.path.join(root, "clone")
        _git("init", "-q", "--bare", "-b", "main", self.origin)
        _git("clone", "-q", self.origin, self.upstream)
        _git("-C", self.upstream, "commit", "-q", "--allow-empty", "-m", "first")
        _git("-C", self.upstream, "push", "-q", "origin", "HEAD:main")
        _git("clone", "-q", self.origin, self.clone)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    def _push_upstream(self, n: int = 1) -> None:
        for i in range(n):
            _git("-C", self.upstream, "commit", "-q", "--allow-empty", "-m", f"next {i}")
        _git("-C", self.upstream, "push", "-q", "origin", "HEAD:main")

    def test_a_clean_main_behind_origin_is_fast_forwarded(self) -> None:
        self._push_upstream(2)
        msg = sync_main(self.clone)
        self.assertEqual(_git("-C", self.clone, "rev-parse", "main"), _git("-C", self.clone, "rev-parse", "origin/main"))
        self.assertIn("2 commits", msg or "")

    def test_an_up_to_date_main_says_nothing(self) -> None:
        self.assertIsNone(sync_main(self.clone))

    def test_main_with_local_changes_is_left_alone_and_reported(self) -> None:
        self._push_upstream()
        with open(os.path.join(self.clone, "f.txt"), "w", encoding="utf-8") as f:
            f.write("x")
        before = _git("-C", self.clone, "rev-parse", "main")
        msg = sync_main(self.clone)
        self.assertEqual(_git("-C", self.clone, "rev-parse", "main"), before)
        self.assertIn("behind origin/main", msg or "")

    def test_a_feature_branch_is_left_alone_and_main_reported(self) -> None:
        _git("-C", self.clone, "switch", "-q", "-c", "feature")
        self._push_upstream()
        before = _git("-C", self.clone, "rev-parse", "HEAD")
        msg = sync_main(self.clone)
        self.assertEqual(_git("-C", self.clone, "rev-parse", "HEAD"), before)
        self.assertIn("behind origin/main", msg or "")

    def test_a_failed_fetch_says_nothing(self) -> None:
        _git("-C", self.clone, "remote", "set-url", "origin", os.path.join(self._tmp.name, "missing.git"))
        self.assertIsNone(sync_main(self.clone))


if __name__ == "__main__":
    unittest.main()
