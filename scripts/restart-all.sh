#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")"/.. && pwd)"

"$ROOT_DIR/scripts/stop-all.sh" || true
sleep 1
"$ROOT_DIR/scripts/start-all.sh"

echo "Restarted all services."

