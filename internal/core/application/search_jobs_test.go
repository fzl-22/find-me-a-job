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

// mockExporter implements ports.Exporter.
type mockExporter struct {
	err       error
	filename  string
	headers   []string
	rows      [][]string
	callCount int
}

func (m *mockExporter) ExportCSV(filename string, headers []string, rows [][]string) error {
	m.callCount++
	m.filename = filename
	m.headers = headers
	m.rows = rows
	return m.err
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

	row := mapAnalyzedJobToRow(job)

	want := []string{
		"123",
		"88",
		"great fit",
		"Go; AWS",
		"Kafka",
		"2026-01-01",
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
	}

	if len(row) != len(want) {
		t.Fatalf("row length = %d, want %d", len(row), len(want))
	}
	for i := range want {
		if row[i] != want[i] {
			t.Errorf("row[%d] = %q, want %q", i, row[i], want[i])
		}
	}
}

func TestMapAnalyzedJobToRowDefaults(t *testing.T) {
	row := mapAnalyzedJobToRow(domain.AnalyzedJob{})
	if row[11] != "Unknown" {
		t.Errorf("empty location should default to Unknown, got %q", row[11])
	}
	if row[13] != "Unknown" {
		t.Errorf("empty employment type should default to Unknown, got %q", row[13])
	}
	if row[10] != "FALSE" {
		t.Errorf("non-remote should be FALSE, got %q", row[10])
	}
}

func newTestSearchJobs(searcher ports.JobSearcher, exporter ports.Exporter, notifier ports.Notifier) *SearchJobs {
	analyzer := NewJobAnalyzer(&mockAIClient{response: `{"match_score": 80, "match_reason": "ok", "matching_skills": [], "missing_skills": []}`})
	return NewSearchJobs(searcher, analyzer, exporter, notifier, "test-app", []string{"a@b.com"})
}

func TestSearchJobsExecuteSuccess(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{jobs: []domain.Job{{ID: "1", Title: "Job 1"}}}
	exporter := &mockExporter{}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, exporter, notifier)
	err := app.Execute(ctx, SearchJobsInput{
		SearchOptions: domain.SearchOptions{Limit: 10},
		ResumeContent: "resume",
		Concurrency:   2,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if searcher.gotOpts.Limit != 10 {
		t.Errorf("searcher got limit %d, want 10", searcher.gotOpts.Limit)
	}
	if exporter.callCount != 1 {
		t.Errorf("exporter called %d times, want 1", exporter.callCount)
	}
	if len(exporter.rows) != 1 {
		t.Errorf("exporter rows = %d, want 1", len(exporter.rows))
	}
	// success email should be sent (1 message)
	if notifier.callCount != 1 {
		t.Errorf("notifier called %d times, want 1", notifier.callCount)
	}
	if len(notifier.messages) != 1 || notifier.messages[0].IsHTML {
		t.Errorf("expected a plain-text success message, got %+v", notifier.messages)
	}
}

func TestSearchJobsExecuteFetchError(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{err: errors.New("network down")}
	exporter := &mockExporter{}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, exporter, notifier)
	err := app.Execute(ctx, SearchJobsInput{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "fetch jobs failed") {
		t.Errorf("error = %q, want fetch jobs failed", err.Error())
	}
	// error email sent, no export
	if exporter.callCount != 0 {
		t.Errorf("exporter called %d times, want 0", exporter.callCount)
	}
	if notifier.callCount != 1 || !notifier.messages[0].IsHTML {
		t.Errorf("expected an HTML error message, got %+v", notifier.messages)
	}
}

func TestSearchJobsExecuteExportError(t *testing.T) {
	ctx := context.Background()

	searcher := &mockJobSearcher{jobs: []domain.Job{{ID: "1"}}}
	exporter := &mockExporter{err: errors.New("disk full")}
	notifier := &mockNotifier{}

	app := newTestSearchJobs(searcher, exporter, notifier)
	err := app.Execute(ctx, SearchJobsInput{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "csv export failed") {
		t.Errorf("error = %q, want csv export failed", err.Error())
	}
	if notifier.callCount != 1 || !notifier.messages[0].IsHTML {
		t.Errorf("expected an HTML error message, got %+v", notifier.messages)
	}
}
