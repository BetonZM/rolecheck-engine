package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type WorkableParser struct {
	AccountSlug string
	Company     string
	Client      *http.Client
}

type workableJob struct {
	Title      string `json:"title"`
	Shortcode  string `json:"shortcode"`
	URL        string `json:"url"`
	Location   struct {
		Country string `json:"country"`
		City    string `json:"city"`
		Telecommuting bool `json:"telecommuting"`
	} `json:"location"`
	Published  string `json:"published"`
	Department string `json:"department"`
}

func (p *WorkableParser) Parse(ctx context.Context) ([]Job, error) {
	url := fmt.Sprintf("https://apply.workable.com/api/v1/widget/accounts/%s", p.AccountSlug)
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
		return nil, fmt.Errorf("workable: unexpected status %d", resp.StatusCode)
	}

	var payload struct {
		Jobs []workableJob `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	jobs := make([]Job, 0, len(payload.Jobs))
	for _, item := range payload.Jobs {
		location := strings.TrimSpace(strings.Join([]string{item.Location.City, item.Location.Country}, ", "))
		postedAt, _ := time.Parse(time.RFC3339, item.Published)

		tags := []string{"workable"}
		if item.Department != "" {
			tags = append(tags, item.Department)
		}

		jobs = append(jobs, Job{
			Title:       item.Title,
			Company:     p.Company,
			Location:    location,
			Remote:      item.Location.Telecommuting,
			Tags:        tags,
			Description: "",
			URL:         item.URL,
			Source:      "ats",
			PostedAt:    postedAt,
		})
	}

	return jobs, nil
}
