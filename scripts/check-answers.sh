#!/usr/bin/env bash
# Fails if any file in answers/ would be committed unencrypted.
# Run it before you push.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

[ -d answers ] || { echo "No answers/ folder yet."; exit 0; }
command -v git-crypt >/dev/null || { echo "git-crypt is not installed. In the dev container: sudo apt-get install -y git-crypt   On a Mac: brew install git-crypt" >&2; exit 1; }

plain=$(git-crypt status answers | grep 'not encrypted' || true)
if [ -n "$plain" ]; then
  echo "These answers are NOT encrypted. Run scripts/new-task-key.sh for their task:" >&2
  echo "$plain" >&2
  exit 1
fi
echo "All answers are encrypted."
