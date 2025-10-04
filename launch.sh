#!/usr/bin/env bash
# Self-contained DotMan server launcher for Ubuntu/Linux.
# All configuration happens via environment variables below; adjust as needed.
# No external config files required. Run:  chmod +x launch.sh && ./launch.sh

set -euo pipefail

# ---------------- Configuration -----------------
export DOTMAN_PORT=${DOTMAN_PORT:-8787}
export DOTMAN_DATA_DIR=${DOTMAN_DATA_DIR:-./data}
export DOTMAN_USERS=${DOTMAN_USERS:-root,cjserver}
export DOTMAN_INCLUDE=${DOTMAN_INCLUDE:-bash_aliases,.bashrc,.dircolors,.gitconfig,.nano,.nanorc,.oh-my-zsh,.profile,.selected_editor,.zshrc,.zprofile,.zlogin,.zlogout}
# Provide a strong random token in production:
export DOTMAN_TOKEN=${DOTMAN_TOKEN:-CHANGE_ME_TOKEN}
export DOTMAN_BACKUP_INTERVAL=${DOTMAN_BACKUP_INTERVAL:-6h}
export DOTMAN_MAX_BACKUPS=${DOTMAN_MAX_BACKUPS:-5}
export DOTMAN_MAX_FILE_MB=${DOTMAN_MAX_FILE_MB:-2}
export DOTMAN_MAX_REQUEST_MB=${DOTMAN_MAX_REQUEST_MB:-10}
# Set true to TURN OFF normalization (default keeps LF endings)
export DOTMAN_DISABLE_NEWLINE_NORMALIZE=${DOTMAN_DISABLE_NEWLINE_NORMALIZE:-false}

BIN="./dotman"

if [[ ! -x "$BIN" ]]; then
  echo "[build] compiling dotman..." >&2
  go build ./cmd/dotman || { echo "build failed" >&2; exit 1; }
fi

echo "Launching DotMan on port $DOTMAN_PORT (data dir: $DOTMAN_DATA_DIR)"
exec "$BIN" serve -data "$DOTMAN_DATA_DIR"
