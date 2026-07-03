package linter

import (
	"testing"
	"time"
)

func TestParseWaybackCDXRows(t *testing.T) {
	result := parseWaybackCDXRows([][]string{
		{"timestamp", "original"},
		{"20240101120000", "https://example.com/jobs/1"},
		{"20240201120000", "https://example.com/jobs/1"},
	})

	if result.RepostCount != 2 {
		t.Fatalf("expected 2 snapshots, got %d", result.RepostCount)
	}
	if result.FirstSeen.IsZero() {
		t.Fatal("expected first seen timestamp")
	}
	if result.FirstSeen != time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC) {
		t.Fatalf("unexpected first seen: %v", result.FirstSeen)
	}
}
