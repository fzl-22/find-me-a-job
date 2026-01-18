package analyzer

import (
	"context"
	"encoding/json"
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/pkg/ai"
	"fmt"
	"log/slog"
)

type Client struct {
	aiClient ai.Client
}

func NewClient(aiClient *ai.Client) *Client {
	return &Client{
		aiClient: *aiClient,
	}
}

func (c *Client) Analyze(ctx context.Context, resume string, jobDescription string) (*JobMatchAnalysis, error) {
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

	var matchAnalysis JobMatchAnalysis
	if err := json.Unmarshal([]byte(jsonString), &matchAnalysis); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON response: %w", err)
	}

	return &matchAnalysis, nil
}

func (c *Client) BatchAnalyze(ctx context.Context, resume string, jobs []linkedin.JobPosting) []AnalyzedJob {
	var analyzedJobs []AnalyzedJob
	for _, job := range jobs {
		analysis, err := c.Analyze(ctx, resume, job.DescriptionText)
		if err != nil {
			slog.Warn("Failed to analyze job match", "job_id", job.ID, "error", err)
			analysis = &JobMatchAnalysis{
				MatchScore:  0,
				MatchReason: "Failed to analyze",
			}
		}
		analyzedJobs = append(analyzedJobs, AnalyzedJob{
			JobPosting: job,
			Analysis:   *analysis,
		})
		slog.Info("Job analysis completed", "job_id", job.ID, "match_score", analysis.MatchScore, "match_reason", analysis.MatchReason)
	}

	return analyzedJobs
}
