package linter

import "time"

type GhostScore struct {
	Score     int    `json:"score"`
	Reasoning string `json:"reasoning"`
}

type HeuristicSignal struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Penalty     int    `json:"penalty"`
}

type Evidence struct {
	URL              string            `json:"url"`
	Wayback          WaybackResult     `json:"wayback"`
	WaybackSummary   string            `json:"wayback_summary"`
	PageExcerpt      string            `json:"page_excerpt"`
	PageFetchError   string            `json:"page_fetch_error,omitempty"`
	HeuristicSignals []HeuristicSignal `json:"heuristic_signals"`
	HeuristicPenalty int               `json:"heuristic_penalty"`
	ScoreRubric      string            `json:"score_rubric"`
}

const ScoreRubric = `Score 0-39: high ghost job risk (stale, reposted, or vague listing).
Score 40-79: suspicious — needs manual verification.
Score 80-100: verified/fresh posting with low ghost job risk.
Apply heuristic penalties to your base assessment when signals are present.`

type WaybackSnapshot struct {
	Timestamp time.Time `json:"timestamp"`
	URL       string    `json:"url"`
}

type WaybackResult struct {
	FirstSeen   time.Time         `json:"first_seen,omitempty"`
	Snapshots   []WaybackSnapshot `json:"snapshots"`
	RepostCount int               `json:"repost_count"`
}
