#!/bin/bash
# Runs once when the dev container is created (see .devcontainer/devcontainer.json).
# Modelled on Soteria's scripts/postCreate.sh.

# Directory ownership: the Go module cache volume and the build cache start
# owned by root, so go commands fail as the vscode user until we fix them.
sudo chown -R vscode /go/pkg
sudo mkdir -p /home/vscode/.cache
sudo chown -R vscode:vscode /home/vscode/.cache

# Go toolchain setup
# The shared devcontainer image exports GOROOT=/usr/local/go in /etc/environment.
# Do not force GOROOT here: Go should resolve the correct toolchain from go.mod.
sudo sed -i '/^GOROOT=/d' /etc/environment
unset GOROOT
export GOTOOLCHAIN=auto

# git-crypt, to unlock a task's answers once you've been given its key.
if ! command -v git-crypt >/dev/null; then
  if ! (sudo apt-get update -qq && sudo apt-get install -y -qq git-crypt); then
    echo "Failed to install git-crypt. Run: sudo apt-get install -y git-crypt" >&2
  fi
fi

# Go dependencies for every task and session, so tests run straight away.
./scripts/go-all.sh tidy || echo "go mod tidy failed in some folders (see above)." >&2

echo
echo "Ready. Got a key for a task's answers? Put it in keys/ and run: git-crypt unlock keys/<task>.key"
