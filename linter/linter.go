package linter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func AnalyzeJob(ctx context.Context, jobURL, apiKey string) (GhostScore, error) {
	evidence, err := CollectEvidence(ctx, jobURL)
	if err != nil {
		return GhostScore{}, err
	}

	client := &http.Client{}
	llmScore, err := scoreWithLLM(
		ctx,
		jobURL,
		evidence.PageExcerpt,
		evidence.WaybackSummary,
		apiKey,
		client,
	)
	if err != nil {
		return GhostScore{}, err
	}

	llmScore.Score = adjustScore(llmScore.Score, evidence.Wayback)
	if llmScore.Reasoning == "" {
		llmScore.Reasoning = evidence.WaybackSummary
	} else {
		llmScore.Reasoning = strings.TrimSpace(llmScore.Reasoning + " " + evidence.WaybackSummary)
	}

	return llmScore, nil
}

func scoreWithLLM(ctx context.Context, jobURL, pageText, waybackSummary, apiKey string, client *http.Client) (GhostScore, error) {
	if apiKey == "" {
		return GhostScore{}, fmt.Errorf("openai api key is required")
	}

	systemPrompt := `You analyze IT job postings for ghost job risk.
Always respond in this exact JSON format: {"score": 45, "reasoning": "string"}
Score 0-39 means high ghost job risk, 40-79 suspicious, 80-100 verified/fresh.
Use posting freshness, repost history, and vague language as signals.`

	userPrompt := fmt.Sprintf(`Analyze this job posting URL: %s

Wayback signals:
%s

Page excerpt:
%s`, jobURL, waybackSummary, truncate(pageText, 6000))

	payload := map[string]any{
		"model": "gpt-4o-mini",
		"response_format": map[string]string{
			"type": "json_object",
		},
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return GhostScore{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return GhostScore{}, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return GhostScore{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return GhostScore{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return GhostScore{}, fmt.Errorf("openai: %s", string(respBody))
	}

	var openAIResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &openAIResp); err != nil {
		return GhostScore{}, err
	}

	if len(openAIResp.Choices) == 0 {
		return GhostScore{}, fmt.Errorf("openai: empty response")
	}

	var score GhostScore
	if err := json.Unmarshal([]byte(openAIResp.Choices[0].Message.Content), &score); err != nil {
		return GhostScore{}, fmt.Errorf("parse llm json: %w", err)
	}

	return score, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
