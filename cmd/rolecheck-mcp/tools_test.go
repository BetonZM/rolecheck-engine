package main

import (
	"context"
	"testing"
)

func TestParseCompanyJobsUnsupportedSource(t *testing.T) {
	_, err := parseCompanyJobs(context.Background(), "invalid", "acme", "Acme")
	if err == nil {
		t.Fatal("expected error for unsupported source")
	}
}
