package linter

import (
	"fmt"
	"time"
)

func HeuristicSignals(wayback WaybackResult) []HeuristicSignal {
	signals := make([]HeuristicSignal, 0, 2)

	if wayback.RepostCount >= 10 {
		signals = append(signals, HeuristicSignal{
			Name:        "high_repost_count",
			Description: fmt.Sprintf("Listing has %d historical Wayback snapshots, suggesting repeated reposts.", wayback.RepostCount),
			Penalty:     15,
		})
	} else if wayback.RepostCount >= 5 {
		signals = append(signals, HeuristicSignal{
			Name:        "elevated_repost_count",
			Description: fmt.Sprintf("Listing has %d historical Wayback snapshots, which may indicate reposting.", wayback.RepostCount),
			Penalty:     8,
		})
	}

	if !wayback.FirstSeen.IsZero() && time.Since(wayback.FirstSeen) > 365*24*time.Hour {
		signals = append(signals, HeuristicSignal{
			Name:        "stale_listing",
			Description: fmt.Sprintf("First archived %s ago — listing may be stale.", formatDuration(time.Since(wayback.FirstSeen))),
			Penalty:     10,
		})
	}

	return signals
}

func TotalHeuristicPenalty(signals []HeuristicSignal) int {
	total := 0
	for _, signal := range signals {
		total += signal.Penalty
	}
	return total
}

func adjustScore(base int, wayback WaybackResult) int {
	score := base
	for _, signal := range HeuristicSignals(wayback) {
		score -= signal.Penalty
	}

	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
