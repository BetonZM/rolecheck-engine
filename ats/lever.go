package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type LeverParser struct {
	Company string
	Client  *http.Client
}

type leverJob struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Categories  struct {
		Location string `json:"location"`
		Team     string `json:"team"`
	} `json:"categories"`
	CreatedAt   int64  `json:"createdAt"`
	HostedURL   string `json:"hostedUrl"`
	WorkplaceType string `json:"workplaceType"`
}

func (p *LeverParser) Parse(ctx context.Context) ([]Job, error) {
	url := fmt.Sprintf("https://api.lever.co/v0/postings/%s?mode=json", p.Company)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("lever: unexpected status %d", resp.StatusCode)
	}

	var items []leverJob
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}

	jobs := make([]Job, 0, len(items))
	for _, item := range items {
		location := item.Categories.Location
		remote := strings.EqualFold(item.WorkplaceType, "remote") ||
			strings.Contains(strings.ToLower(location), "remote")

		tags := []string{"lever"}
		if item.Categories.Team != "" {
			tags = append(tags, item.Categories.Team)
		}

		jobs = append(jobs, Job{
			Title:       item.Text,
			Company:     p.Company,
			Location:    location,
			Remote:      remote,
			Tags:        tags,
			Description: "",
			URL:         item.HostedURL,
			Source:      "ats",
			PostedAt:    time.UnixMilli(item.CreatedAt),
		})
	}

	return jobs, nil
}
