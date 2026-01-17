package analyzer

import (
	"context"
	"encoding/json"
	"find-me-a-job/internal/ai"
	"fmt"
	"log/slog"
)

type Client struct {
	aiClient ai.Client
}

type JobMatchResult struct {
	MatchScore  int
	MatchReason string
}

func NewClient(aiClient *ai.Client) *Client {
	return &Client{
		aiClient: *aiClient,
	}
}

func (c *Client) AnalyzeJobMatch(ctx context.Context, resume string, jobDescription string) (*JobMatchResult, error) {
	prompt := c.BuildJobMatchPrompt(resume, jobDescription)

	temp := float32(0.2)
	config := ai.GenerateContentConfig{
		Temperature:      &temp,
		ResponseMIMEType: "application/json",
		ResponseJsonSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"match_score": map[string]any{
					"type":        "number",
					"description": "Match score between 0 and 100",
				},
				"match_reason": map[string]any{
					"type":        "string",
					"description": "Reason for the match score",
				},
			},
			"required": []string{"match_score", "match_reason"},
		},
	}

	jsonString, err := c.aiClient.GenerateContent(ctx, prompt, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	slog.Info("GenerateContent", "jsonString", jsonString)

	var matchResult JobMatchResult
	if err := json.Unmarshal([]byte(jsonString), &matchResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON response: %w", err)
	}

	return &matchResult, nil
}
