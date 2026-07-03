package linter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func FetchWaybackHistory(ctx context.Context, targetURL string, client *http.Client) (WaybackResult, error) {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return WaybackResult{}, err
	}

	cdxURL := fmt.Sprintf(
		"https://web.archive.org/cdx/search/cdx?url=%s&output=json&fl=timestamp,original&collapse=timestamp:8",
		url.QueryEscape(parsed.Host+parsed.Path),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cdxURL, nil)
	if err != nil {
		return WaybackResult{}, err
	}

	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return WaybackResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return WaybackResult{}, fmt.Errorf("wayback: unexpected status %d", resp.StatusCode)
	}

	var rows [][]string
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return WaybackResult{}, err
	}

	return parseWaybackCDXRows(rows), nil
}

func parseWaybackCDXRows(rows [][]string) WaybackResult {
	result := WaybackResult{}
	if len(rows) <= 1 {
		return result
	}

	snapshots := make([]WaybackSnapshot, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		ts, parseErr := time.Parse("20060102150405", row[0])
		if parseErr != nil {
			continue
		}
		snapshots = append(snapshots, WaybackSnapshot{
			Timestamp: ts,
			URL:       row[1],
		})
	}

	result.Snapshots = snapshots
	result.RepostCount = len(snapshots)
	if len(snapshots) > 0 {
		result.FirstSeen = snapshots[0].Timestamp
	}

	return result
}

func waybackSummary(result WaybackResult) string {
	if len(result.Snapshots) == 0 {
		return "No Wayback Machine history found for this URL."
	}

	age := time.Since(result.FirstSeen)
	return fmt.Sprintf(
		"First archived %s ago with %d historical snapshots.",
		formatDuration(age),
		result.RepostCount,
	)
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	if days >= 365 {
		years := days / 365
		if years == 1 {
			return "1 year"
		}
		return fmt.Sprintf("%d years", years)
	}
	if days >= 30 {
		months := days / 30
		if months == 1 {
			return "1 month"
		}
		return fmt.Sprintf("%d months", months)
	}
	if days >= 1 {
		if days == 1 {
			return "1 day"
		}
		return fmt.Sprintf("%d days", days)
	}
	return "less than a day"
}

func fetchPageText(ctx context.Context, targetURL string, client *http.Client) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RoleCheck-Engine/1.0")

	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch page: unexpected status %d", resp.StatusCode)
	}

	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			b.Write(buf[:n])
			if b.Len() > 12000 {
				break
			}
		}
		if readErr != nil {
			break
		}
	}

	return b.String(), nil
}
