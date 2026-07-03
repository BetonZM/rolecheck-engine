---
layout: home

hero:
  name: RoleCheck Engine
  text: Detect ghost jobs locally
  tagline: A stdio MCP server that gathers Wayback history, page evidence, and heuristics — your AI agent does the scoring. No API keys. No hosting.
  actions:
    - theme: brand
      text: Install in 30 seconds
      link: /installation
    - theme: alt
      text: View on GitHub
      link: https://github.com/rolecheck/rolecheck-engine

features:
  - title: Local-first
    details: Runs as a subprocess on your machine via MCP stdio transport. Zero infrastructure cost for maintainers or users.
  - title: No API key required
    details: The MCP server collects evidence only. Cursor, Claude Code, Claude Desktop, and other agents use their own LLM to produce the verdict.
  - title: Wayback + heuristics
    details: Checks Internet Archive history for repost patterns, fetches page content, and applies deterministic ghost-job signals.
  - title: ATS feed support
    details: List open roles from Greenhouse, Lever, and Workable public APIs with a unified job schema.
  - title: Go library
    details: Embed the same engine in your Go apps — evidence collection or full OpenAI-powered scoring.
  - title: Cross-platform binaries
    details: Install with go install or download prebuilt binaries for Linux, macOS, and Windows from GitHub Releases.
---

## Quick example

Ask your agent:

> Use rolecheck to check if this job looks like a ghost posting: `https://boards.greenhouse.io/example/jobs/123`

The agent calls `check_job_posting`, receives structured evidence, and explains the ghost job risk in plain language.

## How it works

1. Your AI client launches `rolecheck-mcp` as a local subprocess.
2. The server queries the Wayback Machine, fetches the job page, and computes heuristic signals.
3. Structured JSON evidence is returned to your agent.
4. Your agent's LLM applies the scoring rubric and gives you a verdict.

No web server. No cloud account. No API keys in the MCP config.
