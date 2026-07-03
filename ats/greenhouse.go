package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type GreenhouseParser struct {
	BoardToken string
	Company    string
	Client     *http.Client
}

type greenhouseJob struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
	UpdatedAt   string `json:"updated_at"`
	AbsoluteURL string `json:"absolute_url"`
	Metadata    []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"metadata"`
}

func (p *GreenhouseParser) Parse(ctx context.Context) ([]Job, error) {
	url := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs", p.BoardToken)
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
		return nil, fmt.Errorf("greenhouse: unexpected status %d", resp.StatusCode)
	}

	var payload struct {
		Jobs []greenhouseJob `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	jobs := make([]Job, 0, len(payload.Jobs))
	for _, item := range payload.Jobs {
		postedAt, _ := time.Parse(time.RFC3339, item.UpdatedAt)
		location := item.Location.Name
		remote := strings.Contains(strings.ToLower(location), "remote")

		jobs = append(jobs, Job{
			Title:       item.Title,
			Company:     p.Company,
			Location:    location,
			Remote:      remote,
			Tags:        []string{"greenhouse"},
			Description: "",
			URL:         item.AbsoluteURL,
			Source:      "ats",
			PostedAt:    postedAt,
		})
	}

	return jobs, nil
}
