#!/usr/bin/env python3
"""Voice mode: read Claude's replies aloud on macOS.

Runs as a Claude Code hook (see .claude/settings.json). Does nothing unless
.claude/voice-mode contains "on" (the /voice skill switches it).

On a Mac it runs `say` directly. Where `say` isn't available (e.g. inside the
dev container) it sends the text to voice-server.py running on the Mac, at
CLAUDE_VOICE_SERVER (default http://host.docker.internal:47110).

  voice.py prompt  UserPromptSubmit: stop any speech, remind Claude to reply in a spoken style
  voice.py stop    Stop: read the final reply aloud
"""

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

PROJECT_DIR = os.environ.get("CLAUDE_PROJECT_DIR") or os.getcwd()
FLAG_FILE = os.path.join(PROJECT_DIR, ".claude", "voice-mode")
VOICE = os.environ.get("CLAUDE_VOICE", "")  # empty = the Mac's system voice
RATE = os.environ.get("CLAUDE_VOICE_RATE", "185")
SERVER = os.environ.get("CLAUDE_VOICE_SERVER", "http://host.docker.internal:47110")
LOCAL = bool(shutil.which("say"))

SPOKEN_STYLE = (
    "Voice mode is on: the user will hear your reply read aloud instead of reading it. "
    "Reply in short, natural spoken sentences, like talking to a colleague. "
    "No tables, headings, bullet lists, code blocks, file paths or links unless the user asks; "
    "if something needs to be on screen, say briefly that you've put it there. "
    "Keep it to a few sentences and ask at most one question at a time."
)


def voice_on():
    try:
        with open(FLAG_FILE) as f:
            return f.read().strip().lower() == "on"
    except OSError:
        return False


def post(path, payload):
    req = urllib.request.Request(
        SERVER.rstrip("/") + path,
        data=json.dumps(payload).encode(),
        headers={"Content-Type": "application/json"},
    )
    try:
        urllib.request.urlopen(req, timeout=1).close()
    except OSError:
        pass  # voice server not running: stay silent rather than block Claude


def stop_speaking():
    if not LOCAL:
        post("/stop", {})
        return
    subprocess.run(["pkill", "-x", "say"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def last_reply(hook_input):
    text = hook_input.get("last_assistant_message")
    if isinstance(text, str) and text.strip():
        return text

    path = hook_input.get("transcript_path")
    if not path:
        return ""
    # The final message can land in the transcript a moment after the hook fires.
    for _ in range(5):
        try:
            with open(path) as f:
                lines = f.readlines()
        except OSError:
            return ""
        for line in reversed(lines):
            try:
                entry = json.loads(line)
            except ValueError:
                continue
            if entry.get("type") != "assistant":
                continue
            content = entry.get("message", {}).get("content", [])
            if isinstance(content, str):
                return content
            texts = [c.get("text", "") for c in content if c.get("type") == "text"]
            if any(t.strip() for t in texts):
                return "\n".join(texts)
        time.sleep(0.2)
    return ""


def to_speech(markdown):
    text = re.sub(r"```.*?```", " I've put some code on screen. ", markdown, flags=re.S)
    text = "\n".join(line for line in text.splitlines() if not line.lstrip().startswith("|"))
    text = re.sub(r"!?\[([^\]]*)\]\([^)]*\)", r"\1", text)  # links -> their text
    text = re.sub(r"https?://\S+", "", text)
    text = re.sub(r"<[^>]+>", "", text)
    text = re.sub(r"^\s*(#+|>|[-*+]|\d+\.)\s+", "", text, flags=re.M)
    text = re.sub(r"[*_`~]", "", text)
    text = re.sub(r"([^.!?:,;\s])[ \t]*\n", r"\1.\n", text)  # pause at line ends
    return re.sub(r"\s+", " ", text).strip()


def speak(text):
    if not LOCAL:
        post("/speak", {"text": text, "voice": VOICE, "rate": RATE})
        return
    with tempfile.NamedTemporaryFile("w", suffix=".txt", delete=False) as f:
        f.write(text)
    subprocess.Popen(
        ["say", *(["-v", VOICE] if VOICE else []), "-r", RATE, "-f", f.name],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        start_new_session=True,
    )


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else ""
    if not voice_on():
        return
    try:
        hook_input = json.load(sys.stdin)
    except ValueError:
        hook_input = {}

    stop_speaking()
    if mode == "prompt":
        print(SPOKEN_STYLE)
    elif mode == "stop":
        text = to_speech(last_reply(hook_input))
        if text:
            speak(text)


if __name__ == "__main__":
    main()
