# Go Library API

In addition to the MCP server, `rolecheck-engine` is a Go module you can embed directly.

```bash
go get github.com/rolecheck/rolecheck-engine
```

## Packages

| Package | Purpose |
|---------|---------|
| `linter` | Ghost job evidence collection and optional OpenAI scoring |
| `ats` | Greenhouse, Lever, and Workable feed parsers |

## Collect evidence (no LLM)

Use this when you want the same data the MCP server returns, inside your Go app:

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rolecheck/rolecheck-engine/linter"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
    defer cancel()

    evidence, err := linter.CollectEvidence(ctx, "https://boards.greenhouse.io/example/jobs/123")
    if err != nil {
        panic(err)
    }

    out, _ := json.MarshalIndent(evidence, "", "  ")
    fmt.Println(string(out))
}
```

### Evidence fields

- `Wayback` — snapshot list, first seen, repost count
- `PageExcerpt` — truncated page text
- `HeuristicSignals` — deterministic penalties
- `ScoreRubric` — scoring guide text

## Full LLM scoring (OpenAI)

For automated scoring without an MCP client, provide an OpenAI API key:

```go
score, err := linter.AnalyzeJob(ctx, jobURL, os.Getenv("OPENAI_API_KEY"))
fmt.Printf("Score: %d\nReasoning: %s\n", score.Score, score.Reasoning)
```

This uses `gpt-4o-mini` and applies Wayback heuristics after the LLM response.

## Parse ATS feeds

All parsers implement `Parser` and return a unified `Job` struct.

### Greenhouse

```go
jobs, err := (&ats.GreenhouseParser{
    BoardToken: "stripe",
    Company:    "Stripe",
}).Parse(ctx)
```

### Lever

```go
jobs, err := (&ats.LeverParser{
    Company: "netflix",
}).Parse(ctx)
```

### Workable

```go
jobs, err := (&ats.WorkableParser{
    AccountSlug: "company-slug",
    Company:     "Company Name",
}).Parse(ctx)
```

### Job struct

```go
type Job struct {
    Title       string
    Company     string
    Location    string
    Remote      bool
    Tags        []string
    Description string
    URL         string
    Source      string
    PostedAt    time.Time
}
```

## Design principles

- **No database** — pure data-in, data-out
- **No billing** — open source, MIT licensed
- **Composable** — use evidence collection, LLM scoring, or ATS parsing independently
