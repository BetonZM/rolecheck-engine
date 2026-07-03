# Contributing to rolecheck-engine

Thanks for helping improve RoleCheck. This project ships a local-first MCP server and a Go library — no hosted backend required.

## Development setup

1. Install Go 1.25 or later.
2. Clone the repository.
3. Run tests:

```bash
go test ./...
```

4. Build the MCP server:

```bash
go build -o rolecheck-mcp ./cmd/rolecheck-mcp
```

## Pull requests

- Keep changes focused and include tests when behavior changes.
- Run `go vet ./...` and `go test ./...` before opening a PR.
- Update docs in `docs/` when adding or changing MCP tools.

## Docs site

The VitePress site lives in `docs/`:

```bash
cd docs
npm install
npm run dev
```

## Releases

Maintainers cut releases by pushing a semver tag (for example `v0.1.0`). GoReleaser builds cross-platform binaries and attaches them to the GitHub Release.

## Code of conduct

Be respectful and constructive. We are building a tool that helps developers avoid ghost jobs — let's keep the community welcoming.
