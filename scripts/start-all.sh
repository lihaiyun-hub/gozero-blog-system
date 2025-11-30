#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")"/.. && pwd)"

BLOG_RPC_DIR="$ROOT_DIR/rpc/blog"
BLOG_RPC_BIN="$BLOG_RPC_DIR/bin/blog-rpc"
BLOG_RPC_CFG="$BLOG_RPC_DIR/etc/blog.yaml"

USER_RPC_DIR="$ROOT_DIR/rpc/user"
USER_RPC_BIN="$USER_RPC_DIR/bin/user-rpc"
USER_RPC_CFG="$USER_RPC_DIR/etc/user.yaml"

API_DIR="$ROOT_DIR/api/blog"
API_BIN="$API_DIR/bin/blog-api"
API_CFG="$API_DIR/etc/blog-api.yaml"

for f in "$BLOG_RPC_CFG" "$USER_RPC_CFG" "$API_CFG"; do
  if [[ ! -f "$f" ]]; then
    echo "Config not found: $f" >&2
    exit 1
  fi
done

echo "Building services..."
cd "$ROOT_DIR"
go build -o "$BLOG_RPC_BIN" ./rpc/blog
go build -o "$USER_RPC_BIN" ./rpc/user
go build -o "$API_BIN" ./api/blog

LOG_DIR="$ROOT_DIR/logs"
mkdir -p "$LOG_DIR"
DATE_TAG="$(date +%F)"

echo "Starting all services..."
nohup "$BLOG_RPC_BIN" -f "$BLOG_RPC_CFG" >>"$LOG_DIR/blog-rpc-$DATE_TAG.log" 2>&1 &
nohup "$USER_RPC_BIN" -f "$USER_RPC_CFG" >>"$LOG_DIR/user-rpc-$DATE_TAG.log" 2>&1 &
nohup "$API_BIN" -f "$API_CFG" >>"$LOG_DIR/blog-api-$DATE_TAG.log" 2>&1 &

echo "Services started:"
echo "- blog-rpc -> $(grep -E '^ListenOn' "$BLOG_RPC_CFG" | awk '{print $2}')"
echo "- user-rpc -> $(grep -E '^ListenOn' "$USER_RPC_CFG" | awk '{print $2}')"
echo "- blog-api  -> $(grep -E '^(Host|Port)' "$API_CFG" | awk '{print $2}' | paste -sd ':' -)"
echo "Logs: $LOG_DIR/{blog-rpc-$DATE_TAG.log,user-rpc-$DATE_TAG.log,blog-api-$DATE_TAG.log}"
