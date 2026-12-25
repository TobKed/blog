#!/usr/bin/env bash
set -euo pipefail

echo "==> Provisioning root Python virtualenv (/workspaces/blog/.venv)..."
uv venv /workspaces/blog/.venv --allow-existing
uv pip install --python /workspaces/blog/.venv/bin/python -r /workspaces/blog/requirements.txt

echo "==> Pre-warming Go modules for scripts/ssh_blog..."
(cd /workspaces/blog/scripts/ssh_blog && go mod download)

echo "==> Pre-warming pre-commit hook environments..."
/workspaces/blog/.venv/bin/pre-commit install-hooks

echo "==> Configuring the Claude Code status line..."
settings="$CLAUDE_CONFIG_DIR/settings.json"
[ -s "$settings" ] || echo '{}' >"$settings"
jq --arg cmd "bash '/workspaces/blog/.devcontainer/claude/statusline.sh'" '.statusLine = {type: "command", command: $cmd}' "$settings" >"$settings.tmp"
mv "$settings.tmp" "$settings"

echo "==> Dev Container setup complete."
