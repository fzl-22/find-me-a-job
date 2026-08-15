package application

import (
	"context"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// SearchJobs orchestrates the end-to-end job search pipeline:
// fetch -> analyze -> export -> notify.
type SearchJobs struct {
	searcher        ports.JobSearcher
	analyzer        *JobAnalyzer
	exporter        ports.Exporter
	notifier        ports.Notifier
	appName         string
	recipientEmails []string
}

// SearchJobsInput carries the runtime parameters for a single run.
type SearchJobsInput struct {
	SearchOptions domain.SearchOptions
	ResumeContent string
	Concurrency   int
}

func NewSearchJobs(
	searcher ports.JobSearcher,
	analyzer *JobAnalyzer,
	exporter ports.Exporter,
	notifier ports.Notifier,
	appName string,
	recipientEmails []string,
) *SearchJobs {
	return &SearchJobs{
		searcher:        searcher,
		analyzer:        analyzer,
		exporter:        exporter,
		notifier:        notifier,
		appName:         appName,
		recipientEmails: recipientEmails,
	}
}

func (s *SearchJobs) Execute(ctx context.Context, input SearchJobsInput) error {
	slog.Info("Starting job search", "limit", input.SearchOptions.Limit)

	jobs, err := s.searcher.FindJobs(input.SearchOptions)
	if err != nil {
		s.sendErrorEmail(ctx, err)
		return fmt.Errorf("fetch jobs failed: %w", err)
	}

	slog.Info("Jobs fetched successfully", "count", len(jobs))

	batchAnalysisResult := s.analyzer.BatchAnalyze(ctx, input.ResumeContent, jobs, input.Concurrency)

	slog.Info("Jobs analyzed successfully", "count", len(batchAnalysisResult))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	filename := fmt.Sprintf("jobs_%s.csv", timestamp)
	headers := []string{"ID", "Match Score", "Match Reason", "Matching Skills", "Missing Skills", "Date Posted", "Title", "Company", "Industry", "Salary", "Remote", "Location", "Seniority", "Employment Type", "Description", "URL", "External Apply URL"}

	rows := make([][]string, 0, len(batchAnalysisResult))
	for _, job := range batchAnalysisResult {
		rows = append(rows, mapAnalyzedJobToRow(job))
	}

	if err := s.exporter.ExportCSV(filename, headers, rows); err != nil {
		s.sendErrorEmail(ctx, err)
		return fmt.Errorf("csv export failed: %w", err)
	}

	slog.Info("CSV saved", "filename", filename)

	if err := s.sendSuccessEmail(ctx, filename, timestamp, len(jobs)); err != nil {
		slog.Warn("Failed to send success email", "error", err)
	}

	return nil
}

func (s *SearchJobs) sendSuccessEmail(ctx context.Context, filename string, timestamp string, totalJobs int) error {
	subject := fmt.Sprintf("Job Search Results - %s", timestamp)
	body := fmt.Sprintf("Hello,\n\nPlease find attached the job search results for %s.\n\nTotal Jobs Found: %d", timestamp, totalJobs)
	attachments := []string{filename}

	msg := ports.Message{
		To:          s.recipientEmails,
		Subject:     subject,
		Body:        body,
		Attachments: attachments,
		IsHTML:      false,
	}
	return s.notifier.Send(ctx, msg)
}

func (s *SearchJobs) sendErrorEmail(ctx context.Context, err error) {
	slog.Info("Attempting to send error alert...")

	timestamp := time.Now().Format(time.RFC1123)
	subject := fmt.Sprintf("Job Search Failed - %s", s.appName)
	body := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<body>
		<h2>Application Failure Report</h2>
		<p>The <b>%s</b> scheduled task encountered a critical error and could not complete.</p>

		<ul>
			<li><b>Timestamp:</b> %s</li>
			<li><b>Status:</b> <span style="color: red;">Failed ❌</span></li>
		</ul>

		<h3>Error Details:</h3>
		<pre style="background-color: #f4f4f4; padding: 15px; border-radius: 5px; border: 1px solid #ddd; font-family: monospace;">%v</pre>

		<p><i>Please check the container logs in GitHub Actions for the full stack trace.</i></p>
	</body>
	</html>
	`, s.appName, timestamp, err)

	msg := ports.Message{
		To:          s.recipientEmails,
		Subject:     subject,
		Body:        body,
		Attachments: nil,
		IsHTML:      true,
	}
	if err := s.notifier.Send(ctx, msg); err != nil {
		slog.Error("Failed to send error email", "error", err)
	}
}

func mapAnalyzedJobToRow(job domain.AnalyzedJob) []string {
	matchScore := fmt.Sprintf("%d", job.Analysis.MatchScore)
	matchReason := job.Analysis.MatchReason
	matchingSkills := strings.Join(job.Analysis.MatchingSkills, "; ")
	missingSkills := strings.Join(job.Analysis.MissingSkills, "; ")

	location := strings.Join(job.LocationsDerived, "; ")
	if location == "" {
		location = "Unknown"
	}

	employmentType := strings.Join(job.EmploymentType, "; ")
	if employmentType == "" {
		employmentType = "Unknown"
	}

	remoteDerived := "FALSE"
	if job.RemoteDerived {
		remoteDerived = "TRUE"
	}

	return []string{
		job.ID,
		matchScore,
		matchReason,
		matchingSkills,
		missingSkills,
		job.DatePosted,
		job.Title,
		job.Organization,
		job.LinkedinOrgIndustry,
		job.GetSalaryRange(),
		remoteDerived,
		location,
		job.Seniority,
		employmentType,
		job.DescriptionText,
		job.URL,
		job.ExternalApplyURL,
	}
}
