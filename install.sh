#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/JessVolet/V-MonitorGo.git"

if ! command -v git >/dev/null 2>&1; then
  echo "Error: git is required." >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go is required." >&2
  exit 1
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Cloning V-MonitorGo..."
git clone --depth 1 "$REPO_URL" "$TMP_DIR/V-MonitorGo"

cd "$TMP_DIR/V-MonitorGo"

echo "Building vmonitor-go..."
go build -o vmonitor-go ./cmd/server

echo "Installing vmonitor-go..."
if [ "$(id -u)" -eq 0 ]; then
  ./vmonitor-go install "$@"
else
  sudo ./vmonitor-go install "$@"
fi

echo "Done! V-MonitorGo is installed."
