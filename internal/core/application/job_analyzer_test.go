package application

import (
	"context"
	"errors"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"strings"
	"testing"
)

// mockAIClient is a configurable stub implementing ports.AIClient.
type mockAIClient struct {
	response  string
	err       error
	callCount int
}

func (m *mockAIClient) GenerateContent(_ context.Context, _ string, _ *ports.GenerateContentConfig) (string, error) {
	m.callCount++
	if m.err != nil {
		return "", m.err
	}
	return m.response, nil
}

func TestBuildJobMatchPrompt(t *testing.T) {
	c := &JobAnalyzer{}

	resume := "Experienced Go developer"
	desc := "Backend engineer using Go"
	prompt := c.BuildJobMatchPrompt(resume, desc)

	if !strings.Contains(prompt, resume) {
		t.Errorf("prompt should contain the resume content")
	}
	if !strings.Contains(prompt, desc) {
		t.Errorf("prompt should contain the job description")
	}
}

func TestAnalyze(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mock := &mockAIClient{response: `{"match_score": 85, "match_reason": "great fit", "matching_skills": ["Go"], "missing_skills": ["Kafka"]}`}
		c := NewJobAnalyzer(mock)

		analysis, err := c.Analyze(ctx, "resume", "desc")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if analysis.MatchScore != 85 {
			t.Errorf("MatchScore = %d, want 85", analysis.MatchScore)
		}
		if analysis.MatchReason != "great fit" {
			t.Errorf("MatchReason = %q, want %q", analysis.MatchReason, "great fit")
		}
		if len(analysis.MatchingSkills) != 1 || analysis.MatchingSkills[0] != "Go" {
			t.Errorf("MatchingSkills = %v, want [Go]", analysis.MatchingSkills)
		}
		if len(analysis.MissingSkills) != 1 || analysis.MissingSkills[0] != "Kafka" {
			t.Errorf("MissingSkills = %v, want [Kafka]", analysis.MissingSkills)
		}
	})

	t.Run("provider error retries and fails", func(t *testing.T) {
		mock := &mockAIClient{err: errors.New("boom")}
		c := NewJobAnalyzer(mock)

		_, err := c.Analyze(ctx, "resume", "desc")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if mock.callCount != 3 {
			t.Errorf("callCount = %d, want 3 retries", mock.callCount)
		}
	})

	t.Run("malformed json retries and fails", func(t *testing.T) {
		mock := &mockAIClient{response: "not-json"}
		c := NewJobAnalyzer(mock)

		_, err := c.Analyze(ctx, "resume", "desc")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if mock.callCount != 3 {
			t.Errorf("callCount = %d, want 3 retries", mock.callCount)
		}
	})
}

func TestBatchAnalyze(t *testing.T) {
	ctx := context.Background()

	t.Run("analyzes all jobs", func(t *testing.T) {
		mock := &mockAIClient{response: `{"match_score": 70, "match_reason": "ok", "matching_skills": [], "missing_skills": []}`}
		c := NewJobAnalyzer(mock)

		jobs := []domain.Job{
			{ID: "1", DescriptionText: "desc1"},
			{ID: "2", DescriptionText: "desc2"},
			{ID: "3", DescriptionText: "desc3"},
		}

		results := c.BatchAnalyze(ctx, "resume", jobs, 2)
		if len(results) != 3 {
			t.Fatalf("got %d results, want 3", len(results))
		}

		seen := map[string]bool{}
		for _, r := range results {
			if r.Analysis.MatchScore != 70 {
				t.Errorf("job %s MatchScore = %d, want 70", r.ID, r.Analysis.MatchScore)
			}
			seen[r.ID] = true
		}
		for _, j := range jobs {
			if !seen[j.ID] {
				t.Errorf("job %s not present in results", j.ID)
			}
		}
	})

	t.Run("failed analysis records error analysis", func(t *testing.T) {
		mock := &mockAIClient{err: errors.New("boom")}
		c := NewJobAnalyzer(mock)

		jobs := []domain.Job{{ID: "1", DescriptionText: "desc"}}
		results := c.BatchAnalyze(ctx, "resume", jobs, 1)

		if len(results) != 1 {
			t.Fatalf("got %d results, want 1", len(results))
		}
		if results[0].Analysis.MatchScore != 0 {
			t.Errorf("MatchScore = %d, want 0", results[0].Analysis.MatchScore)
		}
		if !strings.Contains(results[0].Analysis.MatchReason, "Failed to analyze job match") {
			t.Errorf("MatchReason = %q, want failure message", results[0].Analysis.MatchReason)
		}
	})
}

func TestSanitizeJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain json",
			input: `{"a":1}`,
			want:  `{"a":1}`,
		},
		{
			name:  "json wrapped in markdown",
			input: "```json\n{\"a\":1}\n```",
			want:  `{"a":1}`,
		},
		{
			name:  "json surrounded by text",
			input: "Here is the result: {\"a\":1} thanks",
			want:  `{"a":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizeJSON(tt.input); got != tt.want {
				t.Errorf("sanitizeJSON(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
