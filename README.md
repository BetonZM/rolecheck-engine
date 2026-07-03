# rolecheck-engine

[![CI](https://github.com/rolecheck/rolecheck-engine/actions/workflows/ci.yml/badge.svg)](https://github.com/rolecheck/rolecheck-engine/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/rolecheck/rolecheck-engine.svg)](https://pkg.go.dev/github.com/rolecheck/rolecheck-engine)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/MCP-stdio-purple.svg)](https://modelcontextprotocol.io)

**Detect ghost jobs before you apply.** A local-first [Model Context Protocol](https://modelcontextprotocol.io) server that gathers Wayback Machine history, page evidence, and deterministic heuristics — then lets your AI agent (Cursor, Claude Code, Claude Desktop, VS Code, Windsurf) reason about the risk.

No API keys. No cloud hosting. No database. Your machine runs the binary; your agent does the analysis.

## Why this exists

Ghost jobs — listings that stay open with no real intent to hire — waste time and erode trust. RoleCheck collects hard signals (repost history, listing age, page content) and returns structured evidence your agent can score and explain.

## Install in 30 seconds

### Option A: Go install (recommended for developers)

```bash
go install github.com/rolecheck/rolecheck-engine/cmd/rolecheck-mcp@latest
```

### Option B: Prebuilt binary

Download `rolecheck-mcp` for your OS from [GitHub Releases](https://github.com/rolecheck/rolecheck-engine/releases), make it executable, and put it on your `PATH`.

## Connect your AI client

The server uses **stdio transport** — your client launches the binary locally. No server to host.

### Cursor

Add to `.cursor/mcp.json` (project) or `~/.cursor/mcp.json` (global):

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

Or use a full path if the binary is not on `PATH`:

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "/usr/local/bin/rolecheck-mcp"
    }
  }
}
```

### Claude Code

```bash
claude mcp add rolecheck -- rolecheck-mcp
```

### Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) or `%APPDATA%\Claude\claude_desktop_config.json` (Windows):

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

### VS Code (GitHub Copilot)

Add to your VS Code MCP settings:

```json
{
  "servers": {
    "rolecheck": {
      "type": "stdio",
      "command": "rolecheck-mcp"
    }
  }
}
```

### Windsurf

Add to `~/.codeium/windsurf/mcp_config.json`:

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

## MCP tools

| Tool | Description |
|------|-------------|
| `check_job_posting` | Collect ghost-job evidence for a job URL (Wayback history, page excerpt, heuristic signals, scoring rubric) |
| `get_wayback_history` | Raw Wayback Machine snapshot list for deeper repost analysis |
| `list_company_jobs` | List open jobs from Greenhouse, Lever, or Workable public feeds |

### Example prompt

> Use the rolecheck MCP server to check whether this job looks like a ghost posting: https://boards.greenhouse.io/example/jobs/123

Your agent calls `check_job_posting`, receives structured evidence, and produces a scored verdict using its own LLM — no OpenAI key required in the MCP server.

## Architecture

```text
Your AI client (Cursor / Claude / VS Code)
        │ stdio JSON-RPC
        ▼
   rolecheck-mcp binary (local)
        ├── Wayback Machine CDX API
        ├── Job posting page fetch
        └── Greenhouse / Lever / Workable APIs
        │
        ▼
Structured evidence → your agent's LLM → ghost job verdict
```

## Go library

You can also embed the analysis engine directly in Go applications.

```bash
go get github.com/rolecheck/rolecheck-engine
```

### Collect evidence (no LLM)

```go
evidence, err := linter.CollectEvidence(ctx, jobURL)
```

### Full LLM scoring (OpenAI)

```go
score, err := linter.AnalyzeJob(ctx, jobURL, os.Getenv("OPENAI_API_KEY"))
```

### Parse ATS feeds

```go
jobs, err := (&ats.GreenhouseParser{
    BoardToken: "stripe",
    Company:    "Stripe",
}).Parse(ctx)
```

Supported ATS sources: **Greenhouse**, **Lever**, **Workable**.

## Documentation

Full install guides and tool reference: **[rolecheck-engine docs](https://rolecheck.github.io/rolecheck-engine/)**

## Development

```bash
git clone https://github.com/rolecheck/rolecheck-engine.git
cd rolecheck-engine
go test ./...
go build -o rolecheck-mcp ./cmd/rolecheck-mcp
./rolecheck-mcp --version
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

MIT — see [LICENSE](LICENSE).
