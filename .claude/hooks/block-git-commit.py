#!/usr/bin/env python3
"""PreToolUse hook: Claude must never stage, commit, push or open PRs when running locally.

This is a hard rule for every local session. The user stages, commits and pushes their own changes.
Staging is left to the user so they can stage the changes they're happy with,
file by file, and then see only Claude's newer changes in the unstaged diff.

Claude Code on the web (cloud sessions) sets CLAUDE_CODE_REMOTE=true, and there
committing and raising a PR is the only way to hand work back - so it's allowed.
"""

import json
import os
import re
import sys

# git subcommands that stage, commit, push, or create commits/history on the user's behalf. The
# subcommand must directly follow `git` (and any global options such as -C <path>), so read-only
# commands that only mention one of these words - `git log -- .claude/hooks/block-git-commit.py`,
# `git log --grep revert` - aren't blocked.
BLOCKED = re.compile(
    r"\bgit(?:\s+(?:-[Cc]\s+\S+|--?[\w-]+(?:=\S+)?))*\s+"
    r"(add|stage|rm|mv|commit|push|stash|merge|rebase|cherry-pick|revert|am|tag)\b"
    r"|\bgh\s+pr\s+(create|merge)\b"
    r"|\bgh\s+repo\s+sync\b"
)

if os.environ.get("CLAUDE_CODE_REMOTE") == "true":
    sys.exit(0)

command = json.load(sys.stdin).get("tool_input", {}).get("command", "")

if BLOCKED.search(command):
    print(json.dumps({
        "hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "permissionDecision": "deny",
            "permissionDecisionReason": (
                "HARD RULE: Claude never stages, commits, pushes or opens PRs locally in this repo - "
                "leave the changes unstaged and uncommitted for the user."
            ),
        }
    }))
