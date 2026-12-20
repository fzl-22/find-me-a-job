package application

import (
	"context"
	"errors"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"strings"
	"testing"
)

// mockJobSearcher implements ports.JobSearcher.
type mockJobSearcher struct {
	jobs    []domain.Job
	err     error
	gotOpts domain.SearchOptions
}

func (m *mockJobSearcher) FindJobs(opts domain.SearchOptions) ([]domain.Job, error) {
	m.gotOpts = opts
	if m.err != nil {
		return nil, m.err
	}
	return m.jobs, nil
}

// mockNotifier implements ports.Notifier.
type mockNotifier struct {
	err       error
	messages  []ports.Message
	callCount int
}

func (m *mockNotifier) Send(_ context.Context, msg ports.Message) error {
	m.callCount++
	m.messages = append(m.messages, msg)
	return m.err
}

func TestMapAnalyzedJobToRow(t *testing.T) {
	job := domain.AnalyzedJob{
		Job: domain.Job{
			ID:                  "123",
			DatePosted:          "2026-01-01",
			Title:               "Backend Engineer",
			Organization:        "Acme",
			LinkedinOrgIndustry: "Software",
			RemoteDerived:       true,
			LocationsDerived:    []string{"Jakarta"},
			Seniority:           "Mid",
			EmploymentType:      []string{"FULL_TIME"},
			DescriptionText:     "Go role",
			URL:                 "https://example.com/job",
			ExternalApplyURL:    "https://example.com/apply",
		},
		Analysis: domain.JobMatchAnalysis{
			MatchScore:     88,
			MatchReason:    "great fit",
			MatchingSkills: []string{"Go", "AWS"},
			MissingSkills:  []string{"Kafka"},
		},
	}

	row := mapJobToRow(job, true)

	want := []string{
		"123",
		"88",
		"great fit",
		"Go; AWS",
		"Kafka",
		"Backend Engineer",
		"Acme",
		"Software",
		"N/A", // no SalaryRaw set
		"TRUE",
		"Jakarta",
		"Mid",
		"FULL_TIME",
		"Go role",
		"https://example.com/job",
		"https://example.com/apply",
		"2026-01-01",
	}

	if len(row) != len(want) {
		t.Fatalf("row length = %d, want %d", len(row), len(want))
	}
	for i := range want {
		if row[i] != want[i] {
			t.Errorf("row[%d] = %q, want %q", i, row[i], want[i])
		}
	}

	rowNoAI := mapJobToRow(job, false)
	wantNoAI := []string{
		"123",
		"Backend Engineer",
		"Acme",
		"Software",
		"N/A",
		"TRUE",
		"Jakarta",
		"Mid",
		"FULL_TIME",
		"Go role",
		"https://example.com/job",
		"https://example.com/apply",
		"2026-01-01",
	}
	if len(rowNoAI) != len(wantNoAI) {
		t.Fatalf("rowNoAI length = %d, want %d", len(rowNoAI), len(wantNoAI))
	}
	for i := range wantNoAI {
		if rowNoAI[i] != wantNoAI[i] {
			t.Errorf("rowNoAI[%d] = %q, want %q", i, rowNoAI[i], wantNoAI[i])
		}
	}
}

func TestMapAnalyzedJobToRowDefaults(t *testing.T) {
	row := mapJobToRow(domain.AnalyzedJob{}, true)
	if row[10] != "Unknown" {
		t.Errorf("empty location should default to Unknown, got %q", row[10])
	}
	if row[12] != "Unknown" {
		t.Errorf("empty employment type should default to Unknown, got %q", row[12])
	}
	if row[9] != "FALSE" {
		t.Errorf("non-remote should be FALSE, got %q", row[9])
	}
}

func newTestSearchJobs(searcher ports.JobSearcher, aiClient ports.AIClient, notifier ports.Notifier) *SearchJobs {
	var analyzer *JobAnalyzer
	if aiClient != nil {
		analyzer = NewJobAnalyzer(aiClient)
	}
	return NewSearchJobs(searcher, analyzer, notifier, "test-app", []string{"a@b.com"})
}

func TestSearchJobsExecuteSuccessWithAIDisabled(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{jobs: []domain.Job{{ID: "1", Title: "Backend <Engineer>", URL: "https://example.com/1"}}}
	aiClient := &mockAIClient{response: `{"match_score": 80, "match_reason": "ok", "matching_skills": [], "missing_skills": []}`}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, aiClient, notifier)
	err := app.Execute(ctx, SearchJobsInput{
		SearchOptions: domain.SearchOptions{Limit: 10},
		ResumeContent: "resume",
		Concurrency:   2,
		AIEnabled:     false,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if searcher.gotOpts.Limit != 10 {
		t.Errorf("searcher got limit %d, want 10", searcher.gotOpts.Limit)
	}
	if aiClient.callCount != 0 {
		t.Errorf("aiClient called %d times, want 0 when AIEnabled is false", aiClient.callCount)
	}
	if notifier.callCount != 1 {
		t.Fatalf("notifier called %d times, want 1", notifier.callCount)
	}
	msg := notifier.messages[0]
	if !msg.IsHTML {
		t.Errorf("expected HTML success message, got IsHTML=false")
	}
	if len(msg.Attachments) != 0 {
		t.Errorf("expected no attachments, got %v", msg.Attachments)
	}
	if strings.Contains(msg.Body, "Match Score") || strings.Contains(msg.Body, "Match Reason") {
		t.Errorf("expected no AI analysis columns when AIEnabled=false, got body: %s", msg.Body)
	}
	if !strings.Contains(msg.Body, "Backend &lt;Engineer&gt;") {
		t.Errorf("expected escaped job title in email body, got: %s", msg.Body)
	}
	if !strings.Contains(msg.Body, `<a href="https://example.com/1">https://example.com/1</a>`) {
		t.Errorf("expected clickable URL link in email body, got: %s", msg.Body)
	}
}

func TestSearchJobsExecuteSuccessWithAIEnabled(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{jobs: []domain.Job{{ID: "1", Title: "Job 1"}}}
	aiClient := &mockAIClient{response: `{"match_score": 85, "match_reason": "strong match", "matching_skills": ["Go"], "missing_skills": ["Rust"]}`}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, aiClient, notifier)
	err := app.Execute(ctx, SearchJobsInput{
		SearchOptions: domain.SearchOptions{Limit: 10},
		ResumeContent: "resume",
		Concurrency:   2,
		AIEnabled:     true,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if aiClient.callCount != 1 {
		t.Errorf("aiClient called %d times, want 1 when AIEnabled is true", aiClient.callCount)
	}
	if notifier.callCount != 1 {
		t.Fatalf("notifier called %d times, want 1", notifier.callCount)
	}
	msg := notifier.messages[0]
	if !msg.IsHTML {
		t.Errorf("expected HTML success message, got IsHTML=false")
	}
	if len(msg.Attachments) != 0 {
		t.Errorf("expected no attachments, got %v", msg.Attachments)
	}
	for _, want := range []string{"Match Score", "Match Reason", "Matching Skills", "Missing Skills", "85", "strong match", "Go", "Rust"} {
		if !strings.Contains(msg.Body, want) {
			t.Errorf("expected %q in email body, got: %s", want, msg.Body)
		}
	}
}

func TestSearchJobsExecuteFetchError(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{err: errors.New("network down")}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, nil, notifier)
	err := app.Execute(ctx, SearchJobsInput{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "fetch jobs failed") {
		t.Errorf("error = %q, want fetch jobs failed", err.Error())
	}
	if notifier.callCount != 1 || !notifier.messages[0].IsHTML {
		t.Errorf("expected an HTML error message, got %+v", notifier.messages)
	}
}

func TestFormatTruncatedDescription(t *testing.T) {
	t.Run("short description is preserved", func(t *testing.T) {
		got := formatTruncatedDescription("Line 1\nLine 2", "https://example.com/job")
		if strings.Contains(got, "...") || strings.Contains(got, "See more") {
			t.Errorf("expected short description not to be truncated, got %s", got)
		}
		if !strings.Contains(got, "Line 1\nLine 2") {
			t.Errorf("expected content in output, got %s", got)
		}
	})

	t.Run("more than 4 lines is truncated with ellipsis and See more link", func(t *testing.T) {
		desc := "Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6"
		got := formatTruncatedDescription(desc, "https://example.com/job")
		if !strings.Contains(got, "Line 1\nLine 2\nLine 3\nLine 4...") {
			t.Errorf("expected first 4 lines with ellipsis, got %s", got)
		}
		if !strings.Contains(got, `<a href="https://example.com/job">See more</a>`) {
			t.Errorf("expected See more link, got %s", got)
		}
		if strings.Contains(got, "Line 6") {
			t.Errorf("expected lines after 4th to be omitted, got %s", got)
		}
	})

	t.Run("long single-line description is truncated and escaped", func(t *testing.T) {
		desc := strings.Repeat("Go & Cloud ", 40) + "<script>alert(1)</script>"
		got := formatTruncatedDescription(desc, "")
		if !strings.Contains(got, "...") {
			t.Errorf("expected ellipsis for long description, got %s", got)
		}
		if strings.Contains(got, "<script>") || strings.Contains(got, "alert(1)") {
			t.Errorf("expected truncated HTML to be escaped and capped, got %s", got)
		}
		if !strings.Contains(got, "Go &amp; Cloud") {
			t.Errorf("expected escaped ampersand in output, got %s", got)
		}
	})
}
