package application

import (
	"context"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"
)

// SearchJobs orchestrates the end-to-end job search pipeline:
// fetch -> optional AI analysis -> notify via email body.
type SearchJobs struct {
	searcher        ports.JobSearcher
	analyzer        *JobAnalyzer
	notifier        ports.Notifier
	appName         string
	recipientEmails []string
}

// SearchJobsInput carries the runtime parameters for a single run.
type SearchJobsInput struct {
	SearchOptions domain.SearchOptions
	ResumeContent string
	Concurrency   int
	AIEnabled     bool
}

func NewSearchJobs(
	searcher ports.JobSearcher,
	analyzer *JobAnalyzer,
	notifier ports.Notifier,
	appName string,
	recipientEmails []string,
) *SearchJobs {
	return &SearchJobs{
		searcher:        searcher,
		analyzer:        analyzer,
		notifier:        notifier,
		appName:         appName,
		recipientEmails: recipientEmails,
	}
}

func (s *SearchJobs) Execute(ctx context.Context, input SearchJobsInput) error {
	slog.Info("Starting job search", "limit", input.SearchOptions.Limit, "ai_enabled", input.AIEnabled)

	jobs, err := s.searcher.FindJobs(input.SearchOptions)
	if err != nil {
		s.sendErrorEmail(ctx, err)
		return fmt.Errorf("fetch jobs failed: %w", err)
	}

	slog.Info("Jobs fetched successfully", "count", len(jobs))

	var results []domain.AnalyzedJob
	if input.AIEnabled && s.analyzer != nil {
		results = s.analyzer.BatchAnalyze(ctx, input.ResumeContent, jobs, input.Concurrency)
		slog.Info("Jobs analyzed successfully", "count", len(results))
	} else {
		slog.Info("AI analysis disabled, skipping job analysis")
		results = make([]domain.AnalyzedJob, len(jobs))
		for i, job := range jobs {
			results[i] = domain.AnalyzedJob{Job: job}
		}
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	headers := buildResultHeaders(input.AIEnabled)

	rows := make([][]string, 0, len(results))
	for _, job := range results {
		rows = append(rows, mapJobToRow(job, input.AIEnabled))
	}

	if err := s.sendSuccessEmail(ctx, timestamp, len(jobs), headers, rows); err != nil {
		slog.Warn("Failed to send success email", "error", err)
	}

	return nil
}

func (s *SearchJobs) sendSuccessEmail(ctx context.Context, timestamp string, totalJobs int, headers []string, rows [][]string) error {
	subject := fmt.Sprintf("Job Search Results - %s", timestamp)
	body := buildResultsEmailBody(timestamp, totalJobs, headers, rows)

	msg := ports.Message{
		To:          s.recipientEmails,
		Subject:     subject,
		Body:        body,
		Attachments: nil,
		IsHTML:      true,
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

func buildResultHeaders(aiEnabled bool) []string {
	headers := []string{"ID"}
	if aiEnabled {
		headers = append(headers, "Match Score", "Match Reason", "Matching Skills", "Missing Skills")
	}
	return append(headers,
		"Date Posted",
		"Title",
		"Company",
		"Industry",
		"Salary",
		"Remote",
		"Location",
		"Seniority",
		"Employment Type",
		"Description",
		"URL",
		"External Apply URL",
	)
}

func mapJobToRow(job domain.AnalyzedJob, aiEnabled bool) []string {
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

	row := []string{job.ID}
	if aiEnabled {
		row = append(row,
			fmt.Sprintf("%d", job.Analysis.MatchScore),
			job.Analysis.MatchReason,
			strings.Join(job.Analysis.MatchingSkills, "; "),
			strings.Join(job.Analysis.MissingSkills, "; "),
		)
	}

	return append(row,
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
	)
}

func buildResultsEmailBody(timestamp string, totalJobs int, headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><body style=\"font-family: Arial, sans-serif; color: #222;\">")
	b.WriteString(fmt.Sprintf("<h2>Job Search Results - %s</h2>", html.EscapeString(timestamp)))
	b.WriteString(fmt.Sprintf("<p>Total Jobs Found: <b>%d</b></p>", totalJobs))

	if len(rows) == 0 {
		b.WriteString("<p>No jobs matched your search criteria.</p>")
		b.WriteString("</body></html>")
		return b.String()
	}

	b.WriteString("<table border=\"1\" cellpadding=\"6\" cellspacing=\"0\" style=\"border-collapse: collapse; font-size: 13px; width: 100%;\">")
	b.WriteString("<thead><tr style=\"background-color: #f4f4f4; text-align: left;\">")
	for _, h := range headers {
		b.WriteString(fmt.Sprintf("<th>%s</th>", html.EscapeString(h)))
	}
	b.WriteString("</tr></thead><tbody>")

	for _, row := range rows {
		b.WriteString("<tr>")
		for i, cell := range row {
			header := ""
			if i < len(headers) {
				header = headers[i]
			}
			b.WriteString(fmt.Sprintf("<td style=\"vertical-align: top;\">%s</td>", formatEmailCell(header, cell)))
		}
		b.WriteString("</tr>")
	}

	b.WriteString("</tbody></table></body></html>")
	return b.String()
}

func formatEmailCell(header string, value string) string {
	if (header == "URL" || header == "External Apply URL") && (strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://")) {
		escaped := html.EscapeString(value)
		return fmt.Sprintf("<a href=\"%s\">%s</a>", escaped, escaped)
	}
	if header == "Description" {
		return formatCollapsibleDescription(value)
	}
	return html.EscapeString(value)
}

func formatCollapsibleDescription(desc string) string {
	const (
		maxPreviewLines = 4
		maxPreviewRunes = 280
	)

	normalized := strings.TrimSpace(strings.ReplaceAll(desc, "\r\n", "\n"))
	if normalized == "" {
		return ""
	}

	lines := strings.Split(normalized, "\n")
	truncated := len(lines) > maxPreviewLines
	if truncated {
		lines = lines[:maxPreviewLines]
	}

	preview := strings.Join(lines, "\n")
	runes := []rune(preview)
	if len(runes) > maxPreviewRunes {
		truncated = true
		preview = strings.TrimSpace(string(runes[:maxPreviewRunes]))
	}

	if !truncated {
		return fmt.Sprintf("<div style=\"white-space: pre-wrap;\">%s</div>", html.EscapeString(normalized))
	}

	return fmt.Sprintf(
		"<details><summary style=\"cursor: pointer; list-style: none;\">"+
			"<div style=\"white-space: pre-wrap; line-height: 1.4em; max-height: 5.6em; overflow: hidden; display: -webkit-box; -webkit-line-clamp: 4; -webkit-box-orient: vertical;\">%s...</div>"+
			"<span style=\"color: #0366d6; font-size: 12px;\">Show full description</span>"+
			"</summary>"+
			"<div style=\"margin-top: 6px; padding-top: 6px; border-top: 1px solid #eee; white-space: pre-wrap;\">%s</div>"+
			"</details>",
		html.EscapeString(preview),
		html.EscapeString(normalized),
	)
}
