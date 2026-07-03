package linter

import (
	"context"
	"fmt"
	"net/http"
)

func CollectEvidence(ctx context.Context, jobURL string) (Evidence, error) {
	client := &http.Client{}

	wayback, err := FetchWaybackHistory(ctx, jobURL, client)
	if err != nil {
		return Evidence{}, fmt.Errorf("wayback lookup: %w", err)
	}

	pageText, pageErr := fetchPageText(ctx, jobURL, client)
	signals := HeuristicSignals(wayback)

	evidence := Evidence{
		URL:              jobURL,
		Wayback:          wayback,
		WaybackSummary:   waybackSummary(wayback),
		PageExcerpt:      truncate(pageText, 6000),
		HeuristicSignals: signals,
		HeuristicPenalty: TotalHeuristicPenalty(signals),
		ScoreRubric:      ScoreRubric,
	}

	if pageErr != nil {
		evidence.PageFetchError = pageErr.Error()
		if evidence.PageExcerpt == "" {
			evidence.PageExcerpt = "Unable to fetch page content."
		}
	}

	return evidence, nil
}
