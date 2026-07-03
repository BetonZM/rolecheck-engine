package linter

import (
	"testing"
	"time"
)

func TestHeuristicSignalsHighRepost(t *testing.T) {
	signals := HeuristicSignals(WaybackResult{RepostCount: 12})
	if len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(signals))
	}
	if signals[0].Name != "high_repost_count" || signals[0].Penalty != 15 {
		t.Fatalf("unexpected signal: %+v", signals[0])
	}
}

func TestHeuristicSignalsElevatedRepost(t *testing.T) {
	signals := HeuristicSignals(WaybackResult{RepostCount: 7})
	if len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(signals))
	}
	if signals[0].Name != "elevated_repost_count" || signals[0].Penalty != 8 {
		t.Fatalf("unexpected signal: %+v", signals[0])
	}
}

func TestHeuristicSignalsStaleListing(t *testing.T) {
	signals := HeuristicSignals(WaybackResult{
		FirstSeen: time.Now().Add(-400 * 24 * time.Hour),
	})
	if len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(signals))
	}
	if signals[0].Name != "stale_listing" || signals[0].Penalty != 10 {
		t.Fatalf("unexpected signal: %+v", signals[0])
	}
}

func TestTotalHeuristicPenalty(t *testing.T) {
	signals := []HeuristicSignal{
		{Penalty: 8},
		{Penalty: 10},
	}
	if got := TotalHeuristicPenalty(signals); got != 18 {
		t.Fatalf("expected 18, got %d", got)
	}
}

func TestAdjustScoreClamps(t *testing.T) {
	wayback := WaybackResult{
		RepostCount: 12,
		FirstSeen:   time.Now().Add(-500 * 24 * time.Hour),
	}
	if got := adjustScore(20, wayback); got != 0 {
		t.Fatalf("expected clamped score 0, got %d", got)
	}
	if got := adjustScore(100, WaybackResult{}); got != 100 {
		t.Fatalf("expected unchanged score 100, got %d", got)
	}
}

func TestWaybackSummaryEmpty(t *testing.T) {
	got := waybackSummary(WaybackResult{})
	if got != "No Wayback Machine history found for this URL." {
		t.Fatalf("unexpected summary: %q", got)
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		10 * time.Hour:       "less than a day",
		48 * time.Hour:       "2 days",
		45 * 24 * time.Hour:  "1 month",
		400 * 24 * time.Hour: "1 year",
		800 * 24 * time.Hour: "2 years",
	}
	for duration, want := range cases {
		if got := formatDuration(duration); got != want {
			t.Fatalf("formatDuration(%v) = %q, want %q", duration, got, want)
		}
	}
}
