#!/usr/bin/env bash
# Build (if needed) and run sci-bot-mcp for MCP clients.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${SCIBOT_MCP_BIN:-$ROOT/bin/sci-bot-mcp}"

mkdir -p "$(dirname "$BIN")"
if [[ ! -x "$BIN" ]] || [[ "$ROOT/cmd/sci-bot-mcp/main.go" -nt "$BIN" ]]; then
  echo "building sci-bot-mcp -> $BIN" >&2
  (cd "$ROOT" && go build -o "$BIN" ./cmd/sci-bot-mcp)
fi

exec "$BIN" "$@"
