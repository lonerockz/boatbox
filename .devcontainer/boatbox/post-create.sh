#!/usr/bin/env bash
# Boatbox devcontainer provisioning. Idempotent — safe to re-run.
set -euo pipefail

echo "==> Installing go-task"
sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b "$HOME/.local/bin"

echo "==> Installing pnpm 10 (matches the version pinned in the Dockerfile)"
npm install -g pnpm@10

export PATH="$PATH:$HOME/go/bin:$HOME/.local/bin"

echo "==> Running task setup"
task setup

echo
echo "Boatbox dev container ready."
echo "  task go:run    # API on :7745"
echo "  task ui:dev    # UI on :3000, proxies /api to :7745"
