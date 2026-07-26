# Sci-Bot MCP Server (Go)

`sci-bot-mcp` is a Go MCP server that logs into [sci-bot.ru](https://sci-bot.ru), maintains cookie-authenticated sessions, and forwards conversation turns over the site's WebSocket protocol.

It supports:

- MCP over `stdio` (Cursor, Claude Desktop, VS Code MCP clients)
- MCP over streamable HTTP transport
- Custom gRPC transport compatible with the gRPC-MCP protocol shape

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

## Build

```bash
go build ./cmd/sci-bot-mcp
```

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

## Security Notes

- Do not commit real credentials in `.env`, shell history, or payload captures.
- `payloads/` and `*.har` are ignored by git in this repo.
- Use throwaway/test accounts when validating automation behavior.

## Development

```bash
go fmt ./...
go vet ./...
go build ./...

# unit tests
go test ./...

# live API validation (read-only)
SCIBOT_USERNAME=... SCIBOT_PASSWORD=... go test ./internal/mcptools -run TestIntegrationReadOnlyAPIs -count=1 -v

# live ask/websocket validation (uses tokens)
SCIBOT_USERNAME=... SCIBOT_PASSWORD=... SCIBOT_LIVE_ASK=1 go test ./internal/mcptools -run 'TestIntegration(AskAsync|SyncAsk)' -count=1 -v -timeout 10m
```

