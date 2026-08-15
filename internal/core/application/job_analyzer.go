package application

import (
	"context"
	"encoding/json"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"
)

var jsonExtractor = regexp.MustCompile(`(?s)\{.*\}`)

// JobAnalyzer uses an AI client to score jobs against a resume.
type JobAnalyzer struct {
	aiClient ports.AIClient
}

func NewJobAnalyzer(aiClient ports.AIClient) *JobAnalyzer {
	return &JobAnalyzer{aiClient: aiClient}
}

func (c *JobAnalyzer) Analyze(ctx context.Context, resume string, jobDescription string) (*domain.JobMatchAnalysis, error) {
	prompt := c.BuildJobMatchPrompt(resume, jobDescription)

	temp := float32(0.2)
	config := ports.GenerateContentConfig{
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

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if attempt > 1 {
			backoff := time.Duration(1<<attempt) * time.Second
			slog.Info("AI service busy, applying backoff", "attempt", attempt, "wait_duration", backoff)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
				// continue to next attempt
			}
		}

		jsonString, err := c.aiClient.GenerateContent(ctx, prompt, &config)
		if err != nil {
			slog.Warn("AI generation failed", "attempt", attempt, "error", err)
			lastErr = err
			continue
		}

		jsonString = sanitizeJSON(jsonString)

		var matchAnalysis domain.JobMatchAnalysis
		if err := json.Unmarshal([]byte(jsonString), &matchAnalysis); err != nil {
			slog.Warn("Received malformed JSON from AI", "attempt", attempt, "max_retries", maxRetries, "error", err, "raw_response", jsonString)
			lastErr = err
			continue
		}
		return &matchAnalysis, nil
	}
	return nil, fmt.Errorf("analysis failed after %d attempts: %w", maxRetries, lastErr)
}

func (c *JobAnalyzer) BatchAnalyze(ctx context.Context, resume string, jobs []domain.Job, concurrency int) []domain.AnalyzedJob {
	if concurrency <= 0 {
		concurrency = 10
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)

	results := make(chan domain.AnalyzedJob, len(jobs))
	for _, j := range jobs {
		if ctx.Err() != nil {
			slog.Warn("Context cancelled, stopping batch analysis")
			break
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(job domain.Job) {
			defer wg.Done()
			defer func() { <-sem }()

			analysis, err := c.Analyze(ctx, resume, job.DescriptionText)
			if err != nil {
				slog.Warn("Failed to analyze job match", "job_id", job.ID, "error", err)
				analysis = &domain.JobMatchAnalysis{
					MatchScore:  0,
					MatchReason: fmt.Sprintf("Failed to analyze job match: %v", err),
				}
			}

			slog.Info("Job analysis completed", "job_id", job.ID, "match_score", analysis.MatchScore, "match_reason", analysis.MatchReason, "matching_skills", analysis.MatchingSkills, "missing_skills", analysis.MissingSkills)

			results <- domain.AnalyzedJob{
				Job:      job,
				Analysis: *analysis,
			}
		}(j)
	}

	wg.Wait()

	close(results)

	collected := make([]domain.AnalyzedJob, 0, len(jobs))
	for result := range results {
		collected = append(collected, result)
	}

	return collected
}

func (c *JobAnalyzer) BuildJobMatchPrompt(resumeContent string, jobDescription string) string {
	template := `
	Role: You are an expert Technical Recruiter and Engineering Manager at a top-tier tech company. You are known for being strict but fair.

	Task: Evaluate the compatibility of a Candidate's Resume against a Job Description.

	Input Data:
	1. Candidate Resume:
	"""
	{{RESUME_CONTENT}}
	"""

	2. Job Description:
	"""
	{{JOB_DESCRIPTION}}
	"""

	Instructions:
	1. Analyze the Tech Stack match (Languages, Frameworks, Tools).
	2. Analyze the Experience Level match (Years of experience, Seniority).
	3. Analyze the Domain Knowledge match (Industry, specific problems solved).
	4. Ignore generic soft skills unless they are critical to the specific role (e.g., "Team Lead").
	5. Provide a Match Score from 0 to 100.
		- 0-50: Not a fit (Missing core skills or experience).
		- 51-75: Potential fit (Has most core skills, might lack specific domain exp).
		- 76-89: Strong fit (Matches almost all requirements).
		- 90-100: Perfect fit (Unicorn candidate).

	Output Format:
	You MUST output ONLY valid JSON with no additional text or markdown formatting. The JSON structure is:
	{
		"match_score": <number>,
		"match_reason": "<string: A concise 2-3 sentence explanation of the score>",
		"matching_skills": ["<string>", "<string>"],
		"missing_skills": ["<string>", "<string>"]
	}`

	p := strings.Replace(template, "{{RESUME_CONTENT}}", resumeContent, 1)
	p = strings.Replace(p, "{{JOB_DESCRIPTION}}", jobDescription, 1)

	return p
}

func sanitizeJSON(input string) string {
	if match := jsonExtractor.FindString(input); match != "" {
		return match
	}
	return strings.TrimSpace(input)
}
