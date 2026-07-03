package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rolecheck/rolecheck-engine/ats"
	"github.com/rolecheck/rolecheck-engine/linter"
)

type CheckJobPostingInput struct {
	URL string `json:"url" jsonschema:"required,description=Full URL of the job posting to analyze"`
}

type CheckJobPostingOutput struct {
	URL              string                   `json:"url"`
	WaybackSummary   string                   `json:"wayback_summary"`
	FirstSeen        string                   `json:"first_seen,omitempty"`
	RepostCount      int                      `json:"repost_count"`
	PageExcerpt      string                   `json:"page_excerpt"`
	PageFetchError   string                   `json:"page_fetch_error,omitempty"`
	HeuristicSignals []linter.HeuristicSignal `json:"heuristic_signals"`
	HeuristicPenalty int                      `json:"heuristic_penalty"`
	ScoreRubric      string                   `json:"score_rubric"`
	Instructions     string                   `json:"instructions"`
}

type GetWaybackHistoryInput struct {
	URL string `json:"url" jsonschema:"required,description=Full URL to look up in the Wayback Machine"`
}

type GetWaybackHistoryOutput struct {
	URL         string                  `json:"url"`
	FirstSeen   string                  `json:"first_seen,omitempty"`
	RepostCount int                     `json:"repost_count"`
	Snapshots   []linter.WaybackSnapshot `json:"snapshots"`
	Summary     string                  `json:"summary"`
}

type ListCompanyJobsInput struct {
	Source  string `json:"source" jsonschema:"required,enum=greenhouse,enum=lever,enum=workable,description=ATS platform: greenhouse, lever, or workable"`
	Company string `json:"company" jsonschema:"required,description=Company slug or board token (Greenhouse board token, Lever company slug, or Workable account slug)"`
	Name    string `json:"name,omitempty" jsonschema:"description=Human-readable company name shown in results (defaults to company slug)"`
}

type ListCompanyJobsOutput struct {
	Source string    `json:"source"`
	Count  int       `json:"count"`
	Jobs   []ats.Job `json:"jobs"`
}

func checkJobPosting(ctx context.Context, _ *mcp.CallToolRequest, input CheckJobPostingInput) (*mcp.CallToolResult, CheckJobPostingOutput, error) {
	input.URL = strings.TrimSpace(input.URL)
	if input.URL == "" {
		return nil, CheckJobPostingOutput{}, fmt.Errorf("url is required")
	}

	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	evidence, err := linter.CollectEvidence(ctx, input.URL)
	if err != nil {
		return nil, CheckJobPostingOutput{}, err
	}

	output := CheckJobPostingOutput{
		URL:              evidence.URL,
		WaybackSummary:   evidence.WaybackSummary,
		RepostCount:      evidence.Wayback.RepostCount,
		PageExcerpt:      evidence.PageExcerpt,
		PageFetchError:   evidence.PageFetchError,
		HeuristicSignals: evidence.HeuristicSignals,
		HeuristicPenalty: evidence.HeuristicPenalty,
		ScoreRubric:      evidence.ScoreRubric,
		Instructions:     "Use the evidence above to assess ghost job risk. Apply the score rubric and subtract heuristic penalties from your base score. Explain your reasoning clearly.",
	}

	if !evidence.Wayback.FirstSeen.IsZero() {
		output.FirstSeen = evidence.Wayback.FirstSeen.Format(time.RFC3339)
	}

	return nil, output, nil
}

func getWaybackHistory(ctx context.Context, _ *mcp.CallToolRequest, input GetWaybackHistoryInput) (*mcp.CallToolResult, GetWaybackHistoryOutput, error) {
	input.URL = strings.TrimSpace(input.URL)
	if input.URL == "" {
		return nil, GetWaybackHistoryOutput{}, fmt.Errorf("url is required")
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	wayback, err := linter.FetchWaybackHistory(ctx, input.URL, nil)
	if err != nil {
		return nil, GetWaybackHistoryOutput{}, err
	}

	output := GetWaybackHistoryOutput{
		URL:         input.URL,
		RepostCount: wayback.RepostCount,
		Snapshots:   wayback.Snapshots,
		Summary:     waybackSummaryText(wayback),
	}

	if !wayback.FirstSeen.IsZero() {
		output.FirstSeen = wayback.FirstSeen.Format(time.RFC3339)
	}

	return nil, output, nil
}

func listCompanyJobs(ctx context.Context, _ *mcp.CallToolRequest, input ListCompanyJobsInput) (*mcp.CallToolResult, ListCompanyJobsOutput, error) {
	input.Source = strings.ToLower(strings.TrimSpace(input.Source))
	input.Company = strings.TrimSpace(input.Company)
	if input.Source == "" {
		return nil, ListCompanyJobsOutput{}, fmt.Errorf("source is required")
	}
	if input.Company == "" {
		return nil, ListCompanyJobsOutput{}, fmt.Errorf("company is required")
	}

	companyName := strings.TrimSpace(input.Name)
	if companyName == "" {
		companyName = input.Company
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	jobs, err := parseCompanyJobs(ctx, input.Source, input.Company, companyName)
	if err != nil {
		return nil, ListCompanyJobsOutput{}, err
	}

	return nil, ListCompanyJobsOutput{
		Source: input.Source,
		Count:  len(jobs),
		Jobs:   jobs,
	}, nil
}

func parseCompanyJobs(ctx context.Context, source, company, companyName string) ([]ats.Job, error) {
	switch source {
	case "greenhouse":
		return (&ats.GreenhouseParser{
			BoardToken: company,
			Company:    companyName,
		}).Parse(ctx)
	case "lever":
		return (&ats.LeverParser{
			Company: company,
		}).Parse(ctx)
	case "workable":
		return (&ats.WorkableParser{
			AccountSlug: company,
			Company:     companyName,
		}).Parse(ctx)
	default:
		return nil, fmt.Errorf("unsupported source %q: use greenhouse, lever, or workable", source)
	}
}

func waybackSummaryText(result linter.WaybackResult) string {
	if len(result.Snapshots) == 0 {
		return "No Wayback Machine history found for this URL."
	}

	return fmt.Sprintf(
		"First archived on %s with %d historical snapshots.",
		result.FirstSeen.Format(time.RFC3339),
		result.RepostCount,
	)
}
