# Sci-Bot MCP — Claude Code notes

This repo is an MCP server for [sci-bot.ru](https://sci-bot.ru).

## Setup

1. Export credentials in your shell (or a local untracked dotenv loader):
   - `SCIBOT_USERNAME`
   - `SCIBOT_PASSWORD`
2. Open this repo in Claude Code. Approve the project MCP server from `.mcp.json` when prompted.
3. Confirm with `/mcp` that `sci-bot` is connected.

Optional install (faster startup than `go run`):

```bash
go install ./cmd/sci-bot-mcp
```

Then point Claude Code / Claude Desktop at the installed binary (`$GOBIN` or `$HOME/go/bin/sci-bot-mcp`).

## Preferred tools

- Research Q&A: `scibot_ask` (sync) or `scibot_ask_async` + `scibot_get_answer`
- Follow-ups: `scibot_reply` with the returned `conversationId`
- Account/status: `scibot_balance`, `scibot_queue_count`, `scibot_list_active`, `scibot_get_settings`
- History: `scibot_list_conversations`, `scibot_get_conversation`, `scibot_list_recent`

Asks can take minutes when the site queue is busy. The project MCP timeout is set to 15 minutes.

## Sanity check

```bash
go run ./cmd/sci-bot-mcp doctor
```
