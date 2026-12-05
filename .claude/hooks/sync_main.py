#!/usr/bin/env python3
"""SessionStart hook: fetch origin and fast-forward a clean local main, so a session never works from a stale one."""
# Sessions here run one after another, each merging to main on GitHub, so the next one used to start
# from a main several commits behind: an inbox item already settled upstream got triaged again, and a
# branch cut from it hit conflicts on rebase. Only a clean main is moved, and only by --ff-only;
# anything else is reported, never changed. Stdout goes into the session's context.
from __future__ import annotations

import os
import subprocess  # nosec B404 - fixed argv below, never shell=True
import sys


def _git(repo: str, *argv: str) -> subprocess.CompletedProcess:
    return subprocess.run(  # nosec B603 B607 - fixed argv, no shell, no external input
        ["git", "-C", repo, *argv], capture_output=True, text=True, encoding="utf-8", check=False, timeout=20
    )


def sync_main(repo: str) -> str | None:
    """Fetch origin; fast-forward main if it is checked out and clean; say what happened, or None."""
    try:
        if _git(repo, "fetch", "-q", "origin").returncode != 0:
            return None
        behind = _git(repo, "rev-list", "--count", "main..origin/main").stdout.strip()
        if not behind.isdigit() or behind == "0":
            return None
        on_main = _git(repo, "rev-parse", "--abbrev-ref", "HEAD").stdout.strip() == "main"
        clean = _git(repo, "status", "--porcelain").stdout.strip() == ""
        if on_main and clean and _git(repo, "merge", "-q", "--ff-only", "origin/main").returncode == 0:
            return f"Fast-forwarded local main to origin/main ({behind} commits)."
        return f"Local main is {behind} commits behind origin/main; it was left as is."
    except (OSError, subprocess.TimeoutExpired):
        return None


def main() -> int:
    msg = sync_main(os.environ.get("CLAUDE_PROJECT_DIR") or os.getcwd())
    if msg:
        print(msg)
    return 0


if __name__ == "__main__":
    sys.exit(main())
