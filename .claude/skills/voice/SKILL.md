---
name: voice
description: Turn voice mode on or off, so Claude's replies are read aloud (Mac only). Use when the user says "voice on", "voice off", "read your replies out loud", "stop talking" or similar.
---

Voice mode is controlled by the file `.claude/voice-mode`, which contains `on` or `off`.

1. Work out whether the user wants voice mode on or off. If they didn't say, switch it to the opposite of its current state (a missing file means off).
2. Write just the word `on` or `off` to `.claude/voice-mode`, using the file-writing tool.
3. If turning **off**, confirm in one short sentence ("Voice mode is off."), adding that they can stop the listener with Ctrl+C in its Mac terminal if it's running. Stop here.
4. If turning **on**, check whether speech will actually work:
   - If `command -v say` succeeds, we're on the Mac itself: confirm "Voice mode is on. I'll read my replies out loud." and stop.
   - Otherwise we're in the dev container and need the listener on the Mac. Check it with
     `curl -s -m 2 -o /dev/null -w '%{http_code}' -X POST http://host.docker.internal:47110/stop`.
     A `204` means it's running: confirm voice mode is on and stop.
5. If the listener isn't running, read the Mac path of the project from `.claude/voice-host-dir` (gitignored, one line). If that file is missing, ask the user for the full path of the project folder on their Mac (they can run `pwd` in a Mac terminal inside the folder), write it to `.claude/voice-host-dir`, then continue.
6. Reply clearly that voice mode is on but waiting for the listener, and ask them to paste this into a new Mac terminal (it works from the home folder), with the saved path filled in:

   ```
   cd "<mac path>" && python3 .claude/hooks/voice-server.py
   ```

   Say they should leave that terminal open, and that the next reply after it says "listening" will be read aloud.

While voice mode is on, a hook reads each reply aloud with the Mac's built-in voice (directly, or via the listener from the container) and reminds you to reply in a spoken style. Replies take effect from the next message.
