package ats

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type hostRewriteTransport struct {
	targetHost string
}

func (t *hostRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = t.targetHost
	return http.DefaultTransport.RoundTrip(req)
}

func testClient(server *httptest.Server) *http.Client {
	host := strings.TrimPrefix(server.URL, "http://")
	return &http.Client{
		Transport: &hostRewriteTransport{targetHost: host},
	}
}

func TestGreenhouseParserParse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"jobs": [{
				"id": 1,
				"title": "Backend Engineer",
				"location": {"name": "Remote"},
				"updated_at": "2024-01-15T10:00:00Z",
				"absolute_url": "https://boards.greenhouse.io/acme/jobs/1"
			}]
		}`))
	}))
	defer server.Close()

	parser := &GreenhouseParser{
		BoardToken: "acme",
		Company:    "Acme",
		Client:     testClient(server),
	}

	jobs, err := parser.Parse(t.Context())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0].Title != "Backend Engineer" || !jobs[0].Remote {
		t.Fatalf("unexpected job: %+v", jobs[0])
	}
}

func TestLeverParserParse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{
			"id": "abc",
			"text": "Platform Engineer",
			"categories": {"location": "Berlin", "team": "Infra"},
			"createdAt": 1700000000000,
			"hostedUrl": "https://jobs.lever.co/acme/abc",
			"workplaceType": "remote"
		}]`))
	}))
	defer server.Close()

	parser := &LeverParser{
		Company: "acme",
		Client:  testClient(server),
	}

	jobs, err := parser.Parse(t.Context())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0].Title != "Platform Engineer" || !jobs[0].Remote {
		t.Fatalf("unexpected job: %+v", jobs[0])
	}
}

func TestWorkableParserParse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"jobs": [{
				"title": "Data Engineer",
				"shortcode": "DE1",
				"url": "https://apply.workable.com/acme/j/DE1",
				"location": {"country": "US", "city": "Austin", "telecommuting": true},
				"published": "2024-02-01T08:00:00Z",
				"department": "Data"
			}]
		}`))
	}))
	defer server.Close()

	parser := &WorkableParser{
		AccountSlug: "acme",
		Company:     "Acme",
		Client:      testClient(server),
	}

	jobs, err := parser.Parse(t.Context())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0].Title != "Data Engineer" || !jobs[0].Remote {
		t.Fatalf("unexpected job: %+v", jobs[0])
	}
}
