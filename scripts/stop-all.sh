#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")"/.. && pwd)"

kill_by_bin() {
  local bin=$1
  pids=$(pgrep -f "$bin" || true)
  if [[ -n "$pids" ]]; then
    echo "Stopping $bin (pids: $pids)"
    kill $pids || true
  else
    echo "No process found for $bin"
  fi
}

kill_by_bin "$ROOT_DIR/rpc/blog/bin/blog-rpc"
kill_by_bin "$ROOT_DIR/rpc/user/bin/user-rpc"
kill_by_bin "$ROOT_DIR/api/blog/bin/blog-api"

echo "All stop signals sent."

