# MCP Tools

RoleCheck exposes three tools via the MCP stdio server. Your agent calls them; the server returns structured JSON — no LLM calls inside the server.

## check_job_posting

Primary tool for ghost job analysis. Collects all evidence in one call.

### Input

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `url` | string | yes | Full URL of the job posting |

### Output

| Field | Description |
|-------|-------------|
| `url` | The analyzed job URL |
| `wayback_summary` | Human-readable Wayback history summary |
| `first_seen` | RFC3339 timestamp of earliest archive (if any) |
| `repost_count` | Number of historical Wayback snapshots |
| `page_excerpt` | Truncated text from the job page |
| `page_fetch_error` | Present if the page could not be fetched |
| `heuristic_signals` | List of deterministic signals with penalties |
| `heuristic_penalty` | Total penalty points from heuristics |
| `score_rubric` | Scoring guide for the agent |
| `instructions` | How the agent should interpret the evidence |

### Scoring rubric

- **0–39:** High ghost job risk
- **40–79:** Suspicious — verify manually
- **80–100:** Verified / fresh posting

The agent should apply `heuristic_penalty` to its base assessment.

### Example agent prompt

> Call `check_job_posting` for https://boards.greenhouse.io/stripe/jobs/123 and tell me if this looks like a ghost job.

---

## get_wayback_history

Returns raw Wayback Machine snapshot data for deeper investigation.

### Input

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `url` | string | yes | URL to look up |

### Output

| Field | Description |
|-------|-------------|
| `url` | Requested URL |
| `first_seen` | Earliest snapshot timestamp |
| `repost_count` | Total snapshot count |
| `snapshots` | Array of `{ timestamp, url }` entries |
| `summary` | Short text summary |

Use this when you need the full timeline rather than the condensed evidence from `check_job_posting`.

---

## list_company_jobs

Fetches open jobs from a company's public ATS feed.

### Input

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `source` | string | yes | `greenhouse`, `lever`, or `workable` |
| `company` | string | yes | Board token / company slug / account slug |
| `name` | string | no | Display name (defaults to `company`) |

### Source-specific `company` values

| Source | `company` value | Example |
|--------|-----------------|---------|
| Greenhouse | Board token | `stripe` |
| Lever | Company slug | `netflix` |
| Workable | Account slug | `company-name` |

### Output

| Field | Description |
|-------|-------------|
| `source` | ATS platform used |
| `count` | Number of jobs returned |
| `jobs` | Array of unified job objects |

Each job includes: `title`, `company`, `location`, `remote`, `tags`, `url`, `posted_at`.

### Example agent prompt

> List all open Greenhouse jobs for stripe, then check the first three for ghost job risk.
