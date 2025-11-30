#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")"/.. && pwd)"

check() {
  local name=$1
  local bin=$2
  if pgrep -f "$bin" >/dev/null; then
    echo "$name: running"
  else
    echo "$name: stopped"
  fi
}

check "blog-rpc" "$ROOT_DIR/rpc/blog/bin/blog-rpc"
check "user-rpc" "$ROOT_DIR/rpc/user/bin/user-rpc"
check "blog-api" "$ROOT_DIR/api/blog/bin/blog-api"

