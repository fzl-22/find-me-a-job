package analyzer

import (
	"context"
	"encoding/json"
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/pkg/ai"
	"fmt"
	"log/slog"
	"sync"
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
				"matching_skills": map[string]any{
					"type":        "array",
					"description": "List of skills that match between the resume and the job description",
					"items": map[string]any{
						"type": "string",
					},
				},
				"missing_skills": map[string]any{
					"type":        "array",
					"description": "List of skills from the job description that are missing from the resume",
					"items": map[string]any{
						"type": "string",
					},
				},
			},
			"required": []string{"match_score", "match_reason", "matching_skills", "missing_skills"},
		},
	}

	const maxRetries = 3
	var lastErr error

	for attempt := 1; attempt <= 3; attempt++ {
		jsonString, err := c.aiClient.GenerateContent(ctx, prompt, &config)
		if err != nil {
			return nil, fmt.Errorf("failed to generate content: %w", err)
		}

		var matchAnalysis JobMatchAnalysis
		if err := json.Unmarshal([]byte(jsonString), &matchAnalysis); err != nil {
			slog.Warn("Received malformed JSON from AI",
				"attempt", attempt,
				"max_retries", maxRetries,
				"error", err,
				"raw_response", jsonString,
			)
			lastErr = err
			continue
		}
		return &matchAnalysis, nil
	}
	return nil, fmt.Errorf("analysis failed after %d attempts: %w", maxRetries, lastErr)
}

func (c *Client) BatchAnalyze(ctx context.Context, resume string, jobs []linkedin.JobPosting, concurrency int) []AnalyzedJob {
	if concurrency <= 0 {
		concurrency = 10
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)

	results := make(chan AnalyzedJob, len(jobs))
	for _, job := range jobs {
		if ctx.Err() != nil {
			slog.Warn("Context cancelled, stopping batch analysis")
			break
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(job linkedin.JobPosting) {
			defer wg.Done()
			defer func() { <-sem }()

			analysis, err := c.Analyze(ctx, resume, job.DescriptionText)
			if err != nil {
				slog.Warn("Failed to analyze job match", "job_id", job.ID, "error", err)
				analysis = &JobMatchAnalysis{
					MatchScore:  0,
					MatchReason: fmt.Sprintf("Failed to analyze job match: %v", err),
				}
			}

			slog.Info("Job analysis completed", "job_id", job.ID, "match_score", analysis.MatchScore, "match_reason", analysis.MatchReason, "matching_skills", analysis.MatchingSkills, "missing_skills", analysis.MissingSkills)

			results <- AnalyzedJob{
				JobPosting: job,
				Analysis:   *analysis,
			}
		}(job)
	}

	wg.Wait()

	close(results)

	var collected []AnalyzedJob
	for result := range results {
		collected = append(collected, result)
	}

	return collected
}
