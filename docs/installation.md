# Installation

RoleCheck Engine ships as a single Go binary (`rolecheck-mcp`) that speaks MCP over **stdio**. Your AI client launches it locally — you never host anything.

## Requirements

- An MCP-compatible client: Cursor, Claude Code, Claude Desktop, VS Code (Copilot MCP), or Windsurf
- Either Go 1.25+ or a prebuilt binary

## Install the binary

### Go install

```bash
go install github.com/rolecheck/rolecheck-engine/cmd/rolecheck-mcp@latest
```

Ensure `$GOPATH/bin` or `$GOBIN` is on your `PATH` so clients can find `rolecheck-mcp`.

### Prebuilt binaries

1. Open [GitHub Releases](https://github.com/rolecheck/rolecheck-engine/releases).
2. Download the archive for your OS and architecture.
3. Extract `rolecheck-mcp` and place it somewhere on your `PATH`, or note the full path for your MCP config.

Verify:

```bash
rolecheck-mcp --version
```

## Configure your client

All configs use the same pattern: point `command` at the `rolecheck-mcp` binary. **No environment variables or API keys are required.**

### Cursor

Project config: `.cursor/mcp.json`

Global config: `~/.cursor/mcp.json`

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

Use a full path if needed:

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "/home/you/.local/bin/rolecheck-mcp"
    }
  }
}
```

Restart Cursor or reload MCP servers after saving.

### Claude Code

```bash
claude mcp add rolecheck -- rolecheck-mcp
```

List configured servers:

```bash
claude mcp list
```

### Claude Desktop

Edit the Claude Desktop config file:

- **macOS:** `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows:** `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

Restart Claude Desktop.

### VS Code (GitHub Copilot MCP)

Add to your MCP server configuration (User or Workspace settings):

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

Edit `~/.codeium/windsurf/mcp_config.json`:

```json
{
  "mcpServers": {
    "rolecheck": {
      "command": "rolecheck-mcp"
    }
  }
}
```

## Troubleshooting

| Problem | Fix |
|---------|-----|
| Client cannot find binary | Use the full path to `rolecheck-mcp` in `command` |
| Tool calls time out | Some job pages or Wayback lookups are slow; retry or use `get_wayback_history` alone |
| Empty Wayback history | Not all URLs are archived; the agent can still use page content |

## Next steps

- [MCP Tools reference](/tools)
- [Go library API](/library)
