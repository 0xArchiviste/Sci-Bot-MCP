# Sci-Bot MCP Server (Go)

`sci-bot-mcp` is a Go MCP server that logs into [sci-bot.ru](https://sci-bot.ru), maintains cookie-authenticated sessions, and forwards conversation turns over the site's WebSocket protocol.

It supports:

- MCP over `stdio` (Claude Code, Claude Desktop, Cursor, VS Code MCP clients)
- MCP over streamable HTTP transport
- Custom gRPC transport compatible with the gRPC-MCP protocol shape

Quick client setup:

| Client | How |
|---|---|
| Claude Code | Committed [`.mcp.json`](.mcp.json) — approve on first session |
| Claude Desktop | Add stdio server to `claude_desktop_config.json` (see below) |
| Cursor | `.cursor/mcp.json` stdio entry (see below) |
| NotebookLM | Import [`docs/notebooklm.md`](docs/notebooklm.md) as a source (NotebookLM has no MCP) |

## Features

- Stateful auth via `POST /api/login` (`scibot_auth` cookie + DDoS-Guard cookies in cookie jar)
- WebSocket turn execution:
  - first turn: `type=chat`
  - follow-up turn: `type=conversation`
  - streamed response assembly from `type=content` frames until `type=done`
- Conversation manager for multi-turn back-and-forth (keeps sockets open, idle cleanup)
- Sync and async tool flows
- Simple operational commands: `login`, `doctor`

## Protocol Notes

From captured traffic:

- WebSocket endpoint: `wss://sci-bot.ru/`
- When the question worker is busy, the server emits `queue_redirect`; clients must:
  1. connect to `wss://sci-bot.ru/?queue=1`
  2. send `queue_join`
  3. wait for `queue_ready` (`queueToken`)
  4. reconnect to `wss://sci-bot.ru/?qt=<queueToken>`
  5. resend `type=chat` including `queueToken`
- Auth: cookie-based (`scibot_auth`) + browser-like `Origin`/`User-Agent`
- Important server frames:
  - `session`, `question_handle`, `conversation_started`
  - `queue_redirect`, `queue_position`, `queue_ready`, `queue_expired`
  - `thinking_*`, `tool_start`, `tool_end`
  - `content`, `content_hold`
  - `error`, `done` (completion)

## Build / Install

```bash
# local binary
make build
# or: go build -o bin/sci-bot-mcp ./cmd/sci-bot-mcp

# install onto GOPATH/GOBIN (usually ~/go/bin)
make install
# or: go install ./cmd/sci-bot-mcp
```

Copy [`.env.example`](.env.example) to a local `.env` (gitignored) or export the vars in your shell.

## Configuration

Set credentials and runtime config using env vars:

- `SCIBOT_USERNAME` (required)
- `SCIBOT_PASSWORD` (required)
- `SCIBOT_BASE_URL` (default: `https://sci-bot.ru`)
- `SCIBOT_ASK_TIMEOUT` seconds (default: `300`)
- `SCIBOT_HTTP_ADDR` (default: `127.0.0.1:8765`)
- `SCIBOT_GRPC_ADDR` (default: `127.0.0.1:50051`)
- `SCIBOT_GRPC_DISABLE` (default: `false`)

## CLI Usage

```bash
# MCP over stdio (for local MCP clients)
./sci-bot-mcp serve --stdio

# Streamable HTTP + gRPC (daemon-style)
./sci-bot-mcp serve --stdio=false --http 127.0.0.1:8765 --grpc 127.0.0.1:50051

# Disable gRPC transport
./sci-bot-mcp serve --stdio=false --http 127.0.0.1:8765 --no-grpc

# Check login only
./sci-bot-mcp login

# Basic live diagnostics
./sci-bot-mcp doctor
```

## MCP Tool Catalog

- `scibot_ask`
  - Starts a new conversation turn and blocks until completion.
  - Inputs: `message`, optional `lang`, `popularScience`, `timeoutSeconds`.
  - Returns: `conversationId` + full turn payload (`answer`, `thinking`, `tools`, `done`, ids).

- `scibot_reply`
  - Sends follow-up turn into existing `conversationId` over the same socket.
  - Inputs: `conversationId`, `message`, optional `lang`, `popularScience`, `timeoutSeconds`.

- `scibot_ask_async`
  - Starts a turn and returns immediately with `conversationId`.
  - Check completion with `scibot_get_answer`.

- `scibot_get_answer`
  - Gets async state by `conversationId`, or checks active answers by `handle`/`sessionId`.

- `scibot_list_active`
  - Returns `/api/my-active` (generating + answered items).

- `scibot_list_recent`
  - Returns `/api/recent-answers` with paging args (`lang`, `offset`, `limit`).

- `scibot_queue_count`
  - Returns `/api/queue/count` (`queue`, `busy`, `slots`).

- `scibot_balance`
  - Returns `/api/balance` token balance.

- `scibot_get_settings` / `scibot_update_settings`
  - Read/update account prefs (`minReferences`, `citeFormat`, `answerLanguage`, `maxSpeed`, etc).

- `scibot_list_conversations` / `scibot_get_conversation`
  - List saved multi-turn conversations and fetch message history by `_id`.

- `scibot_question_status`
  - Poll `/api/question-status?handle=...`.

- `scibot_token_history`
  - Returns `/api/token-history`.

- `scibot_public_questions`
  - Returns the public answering board.

- `scibot_cancel_question` / `scibot_make_public` / `scibot_make_private`
  - Manage question visibility / cancel generating questions.

- `scibot_share_conversation` / `scibot_finalize_share`
  - Share a conversation or probe share finalization for a handle.

- `scibot_delete_question` / `scibot_delete_conversation`
  - Delete saved questions/conversations.

## Claude Code

This repo ships a project-scoped [`.mcp.json`](.mcp.json). Claude Code discovers it at session start and prompts for approval.

1. Export credentials in the environment Claude Code inherits:
   - `SCIBOT_USERNAME`
   - `SCIBOT_PASSWORD`
2. Open the repo in Claude Code and approve `sci-bot`.
3. Check `/mcp` for a healthy connection.

Manual register (equivalent):

```bash
claude mcp add --scope project --transport stdio sci-bot -- \
  go run ./cmd/sci-bot-mcp serve --stdio
```

Notes:

- `.mcp.json` expands `${SCIBOT_USERNAME}` / `${SCIBOT_PASSWORD}` — do not commit secrets.
- Ask tools can wait on the site queue; the project MCP `timeout` is **15 minutes**.
- See [`CLAUDE.md`](CLAUDE.md) for tool preferences inside Claude Code.

Faster startup after first build (optional Desktop / local scope):

```bash
./scripts/run-mcp.sh serve --stdio
```

## Claude Desktop

Edit the Desktop config and fully restart the app:

- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Linux: `~/.config/Claude/claude_desktop_config.json`
- Windows: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "sci-bot": {
      "command": "/absolute/path/to/sci-bot-mcp",
      "args": ["serve", "--stdio"],
      "env": {
        "SCIBOT_USERNAME": "your_user",
        "SCIBOT_PASSWORD": "your_password"
      }
    }
  }
}
```

Prefer an absolute path to the installed binary (`go install ./cmd/sci-bot-mcp`) because GUI apps often lack your shell `PATH`.

## NotebookLM

Google NotebookLM does **not** connect to MCP servers. To use this repo as a knowledge source:

1. Create a notebook in NotebookLM.
2. Add [`docs/notebooklm.md`](docs/notebooklm.md) (upload the file, or paste the GitHub raw URL).
3. Optionally also add this README.

That lets NotebookLM answer setup/tool/protocol questions. Live sci-bot research still needs Claude Code, Claude Desktop, Cursor, or another MCP client.

## Cursor MCP Config (stdio)

Use `.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "sci-bot": {
      "command": "/absolute/path/to/sci-bot-mcp",
      "args": ["serve", "--stdio"],
      "env": {
        "SCIBOT_USERNAME": "your_user",
        "SCIBOT_PASSWORD": "your_password"
      }
    }
  }
}
```

## HTTP MCP (optional)

Run a local streamable HTTP daemon, then point HTTP-capable MCP clients at it:

```bash
./bin/sci-bot-mcp serve --stdio=false --http 127.0.0.1:8765 --no-grpc
```

Claude Code example:

```json
{
  "mcpServers": {
    "sci-bot-http": {
      "type": "http",
      "url": "http://127.0.0.1:8765"
    }
  }
}
```

## Security Notes

- Do not commit real credentials in `.env`, shell history, or payload captures.
- `payloads/` and `*.har` are ignored by git in this repo.
- Use throwaway/test accounts when validating automation behavior.

## Development

```bash
go fmt ./...
go vet ./...
go build ./...

# unit tests (integration tests skip without credentials)
go test ./...

# live API validation (read-only)
SCIBOT_USERNAME=... SCIBOT_PASSWORD=... go test ./internal/mcptools -run TestIntegrationReadOnlyAPIs -count=1 -v

# live ask/websocket validation (uses tokens)
SCIBOT_USERNAME=... SCIBOT_PASSWORD=... SCIBOT_LIVE_ASK=1 go test ./internal/mcptools -run 'TestIntegration(AskAsync|SyncAsk)' -count=1 -v -timeout 10m
```

### CI

GitHub Actions runs on every push/PR:

- `gofmt`, `go vet`, `go test ./...`, and `go build`
- On pushes to `main`, live readonly integration tests also run **if** repository secrets `SCIBOT_USERNAME` and `SCIBOT_PASSWORD` are set
- Live ask/websocket tests are manual only: Actions → CI → Run workflow → enable `live_ask`

Optional repo variable: `SCIBOT_BASE_URL` (defaults to `https://sci-bot.ru`).

