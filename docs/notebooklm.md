# Sci-Bot MCP — NotebookLM source

Upload this file (or paste its GitHub raw URL) into a Google NotebookLM notebook to ask questions about the Sci-Bot MCP server.

## What this project is

`sci-bot-mcp` is a Go Model Context Protocol (MCP) server that authenticates to sci-bot.ru, keeps a cookie jar, and runs research Q&A turns over the site WebSocket protocol. It exposes sci-bot capabilities as MCP tools for clients such as Claude Code, Claude Desktop, Cursor, and any MCP-compatible agent.

Repository: https://github.com/0xArchiviste/Sci-Bot-MCP  
Site: https://sci-bot.ru

## Transports

- stdio: local MCP clients (Claude Code, Claude Desktop, Cursor)
- streamable HTTP: daemon mode on `SCIBOT_HTTP_ADDR` (default `127.0.0.1:8765`)
- optional custom gRPC transport on `SCIBOT_GRPC_ADDR` (default `127.0.0.1:50051`)

## Required configuration

Environment variables:

- `SCIBOT_USERNAME` (required)
- `SCIBOT_PASSWORD` (required)
- `SCIBOT_BASE_URL` (default `https://sci-bot.ru`)
- `SCIBOT_ASK_TIMEOUT` seconds (default `300`)
- `SCIBOT_HTTP_ADDR` (default `127.0.0.1:8765`)
- `SCIBOT_GRPC_ADDR` (default `127.0.0.1:50051`)
- `SCIBOT_GRPC_DISABLE` (default `false`)

## Install and run

```bash
git clone https://github.com/0xArchiviste/Sci-Bot-MCP.git
cd Sci-Bot-MCP
go install ./cmd/sci-bot-mcp

export SCIBOT_USERNAME=...
export SCIBOT_PASSWORD=...

sci-bot-mcp login
sci-bot-mcp doctor
sci-bot-mcp serve --stdio
```

HTTP daemon example:

```bash
sci-bot-mcp serve --stdio=false --http 127.0.0.1:8765 --no-grpc
```

## Claude Code

Project file `.mcp.json` is committed. Claude Code discovers it at session start and prompts for approval. Credentials come from shell env vars (`${SCIBOT_USERNAME}`, `${SCIBOT_PASSWORD}`). Tool timeout is 900000 ms (15 minutes) because sci-bot queue waits can be long.

Register manually if needed:

```bash
claude mcp add --scope project --transport stdio sci-bot -- go run ./cmd/sci-bot-mcp serve --stdio
```

## Claude Desktop

Add to `claude_desktop_config.json`:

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

Restart Claude Desktop after editing.

## NotebookLM note

NotebookLM does not speak MCP. Use this document (and the README) as notebook sources so NotebookLM can explain setup, tools, and protocol behavior. Live sci-bot queries still require an MCP client such as Claude Code or Cursor.

## MCP tool catalog

### Core research

- `scibot_ask`: start a new turn and wait for the final answer. Inputs: `message`, optional `lang`, `popularScience`, `timeoutSeconds`.
- `scibot_reply`: follow-up in an existing local `conversationId`.
- `scibot_ask_async`: start a turn and return immediately with `conversationId`.
- `scibot_get_answer`: read async state by `conversationId`, or look up active answers by `handle` / `sessionId`.

### Lists and status

- `scibot_list_active`: generating + answered items from `/api/my-active`
- `scibot_list_recent`: recent answers (`lang`, `offset`, `limit`)
- `scibot_queue_count`: `{queue, busy, slots}` from `/api/queue/count`
- `scibot_balance`: token balance from `/api/balance`
- `scibot_question_status`: status for a handle
- `scibot_public_questions`: public answering board
- `scibot_token_history`: deduction / top-up history

### Settings and conversations

- `scibot_get_settings` / `scibot_update_settings`: minReferences, citeFormat, answerLanguage, maxSpeed, showReasoning, autoScroll, publicByDefault, etc.
- `scibot_list_conversations` / `scibot_get_conversation`: saved multi-turn conversations and message history

### Sharing and cleanup

- `scibot_cancel_question`, `scibot_make_public`, `scibot_make_private`
- `scibot_share_conversation`, `scibot_finalize_share`
- `scibot_delete_question`, `scibot_delete_conversation`

## Protocol summary

Auth uses `POST /api/login` and cookie jar state (`scibot_auth` plus DDoS-Guard cookies). Turns run on `wss://sci-bot.ru/`.

When the question worker is busy, the server sends `queue_redirect`. The client then:

1. connects to `wss://sci-bot.ru/?queue=1`
2. sends `queue_join`
3. waits for `queue_ready` with `queueToken`
4. reconnects to `wss://sci-bot.ru/?qt=<queueToken>`
5. resends `type=chat` including `queueToken`

Important frames: `session`, `question_handle`, `conversation_started`, `thinking_*`, `tool_start`, `tool_end`, `content`, `content_hold`, `error`, `done`.

## Security

Never commit real credentials. `.env` is gitignored. Prefer throwaway accounts for automation experiments.
