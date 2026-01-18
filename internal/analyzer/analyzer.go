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

type BatchAnalysisResult struct {
	sync.Mutex
	Results []AnalyzedJob
}

type SafeCollector[T any] struct {
	sync.Mutex
	collected []T
}

func (c *SafeCollector[T]) Append(data T) {
	c.Lock()
	defer c.Unlock()
	c.collected = append(c.collected, data)
}

func (c *Client) BatchAnalyze(ctx context.Context, resume string, jobs []linkedin.JobPosting) []AnalyzedJob {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)

	batchAnalysisResult := SafeCollector[AnalyzedJob]{
		collected: make([]AnalyzedJob, 0, len(jobs)),
	}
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
					MatchReason: "Failed to analyze",
				}
			}

			slog.Info("Job analysis completed", "job_id", job.ID, "match_score", analysis.MatchScore, "match_reason", analysis.MatchReason)

			analyzedJob := AnalyzedJob{
				JobPosting: job,
				Analysis:   *analysis,
			}

			batchAnalysisResult.Append(analyzedJob)
		}(job)
	}

	wg.Wait()

	return batchAnalysisResult.collected
}
