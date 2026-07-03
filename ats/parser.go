package ats

import (
	"context"
	"time"
)

type Job struct {
	Title       string    `json:"title"`
	Company     string    `json:"company"`
	Location    string    `json:"location"`
	Remote      bool      `json:"remote"`
	Tags        []string  `json:"tags"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Source      string    `json:"source"`
	PostedAt    time.Time `json:"posted_at"`
}

type Parser interface {
	Parse(ctx context.Context) ([]Job, error)
}
