#!/usr/bin/env python3
"""Speak text sent from the dev container. Run this on the Mac, not in the container.

  python3 .claude/hooks/voice-server.py

voice.py (the Claude Code hook) posts replies here when `say` isn't available
locally. Listens on 127.0.0.1 only; the container reaches it via
host.docker.internal. Port: CLAUDE_VOICE_PORT (default 47110).
"""

import json
import os
import subprocess
import tempfile
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PORT = int(os.environ.get("CLAUDE_VOICE_PORT", "47110"))
current = None


def stop():
    global current
    if current and current.poll() is None:
        current.terminate()
    current = None


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        global current
        try:
            body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
        except ValueError:
            body = {}
        stop()
        if self.path == "/speak" and body.get("text"):
            with tempfile.NamedTemporaryFile("w", suffix=".txt", delete=False) as f:
                f.write(body["text"])
            voice = body.get("voice") or ""
            current = subprocess.Popen(
                ["say", *(["-v", voice] if voice else []), "-r", str(body.get("rate") or 185), "-f", f.name]
            )
        self.send_response(204)
        self.end_headers()

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    print(f"Voice server listening on 127.0.0.1:{PORT}")
    ThreadingHTTPServer(("127.0.0.1", PORT), Handler).serve_forever()
