package main

import (
	"context"
	"find-me-a-job/internal/ai"
	"find-me-a-job/internal/ai/gemini"
	"find-me-a-job/internal/analyzer"
	"find-me-a-job/internal/config"
	"find-me-a-job/internal/core"
	"find-me-a-job/internal/exporter"
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/internal/mailer"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	opts := parseSearchFlags()

	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config load failed: %w", err)
	}

	timeout := time.Duration(cfg.App.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	mailerClient, err := mailer.New(cfg.Mailer)
	if err != nil {
		return fmt.Errorf("mailer init failed: %w", err)
	}

	var aiClient ai.Client

	if cfg.AI.Provider == "gemini" {
		aiClient, err = gemini.NewGemini(ctx, cfg.AI.Model)
	} else {
		return fmt.Errorf("ai provider is not supported: %s", cfg.AI.Provider)
	}
	if err != nil {
		return fmt.Errorf("ai init failed: %w", err)
	}

	analyzerClient := analyzer.NewClient(&aiClient)

	// test ai functionality
	// prompt := fmt.Sprintf("What do you think about this resume? %s", cfg.User.ResumeContent)
	// content, err := aiClient.GenerateContent(ctx, prompt, nil)
	// if err != nil {
	// 	return fmt.Errorf("ai test failed: %w", err)
	// }
	// slog.Info("AI Test Response", "content", content)

	linkedinClient := linkedin.New(cfg.RapidLinkedin, timeout)

	slog.Info("Starting job search", "limit", opts.Limit)

	jobs, err := linkedinClient.FindJobs(opts)
	if err != nil {
		sendErrorEmail(ctx, *mailerClient, cfg, err)
		return fmt.Errorf("fetch jobs failed: %w", err)
	}

	slog.Info("Jobs fetched successfully", "count", len(jobs))

	var analyzedJobs []core.AnalyzedJob
	for _, job := range jobs {
		result, err := analyzerClient.AnalyzeJobMatch(ctx, cfg.User.ResumeContent, job.DescriptionText)
		if err != nil {
			slog.Warn("Failed to analyze job match", "job_id", job.ID, "error", err)
			continue
		}
		analyzedJobs = append(analyzedJobs, core.AnalyzedJob{
			JobPosting: job,
			Analysis:   *result,
		})
		slog.Info("Job analysis completed", "job_id", job.ID, "match_score", result.MatchScore, "match_reason", result.MatchReason)
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("jobs_%s.csv", timestamp)
	headers := []string{"Match Score", "Match Reason", "ID", "Date Posted", "Title", "Company", "Industry", "Salary", "Remote", "Location", "Seniority", "Employment Type", "Description", "URL", "External Apply URL"}

	if err := exporter.ToCSV(filename, headers, analyzedJobs, mapAnalyzedJobToRow); err != nil {
		sendErrorEmail(ctx, *mailerClient, cfg, err)
		return fmt.Errorf("csv export failed: %w", err)
	}

	slog.Info("CSV saved", "filename", filename)

	if err := sendSuccessEmail(ctx, *mailerClient, cfg.App.RecipientEmails, filename, timestamp, len(jobs)); err != nil {
		slog.Warn("Failed to send success email", "error", err)
	}

	return nil
}

func parseSearchFlags() linkedin.SearchOptions {
	var opts linkedin.SearchOptions

	flag.StringVar(&opts.AdvancedTitleFilter, "advanced-title-filter", "", "Advanced Title filter which enables more features like parenthesis, 'AND', and prefix searching.")
	flag.StringVar(&opts.LocationFilter, "location-filter", "", "Filter on location.")
	flag.StringVar(&opts.DescriptionFilter, "description-filter", "", "Filter on the job description.")
	flag.StringVar(&opts.TypeFilter, "type-filter", "CONTRACTOR,FULL_TIME", "Filter on a specific job type. The options are: CONTRACTOR, FULL_TIME, INTERN, OTHER, PART_TIME, TEMPORARY, VOLUNTEER")
	flag.StringVar(&opts.AIExperienceLevelFilter, "ai-experience-level-filter", "0-2,2-5", "AI-based experience level (years).")
	flag.StringVar(&opts.AIWorkArrangementFilter, "ai-work-arrangement-filter", "On-site, Hybrid,Remote OK,Remote Solely", "Filter for work arrangement: On-site, Hybrid, Remote OK, Remote Solely")
	flag.StringVar(&opts.DescriptionType, "description-type", "text", "Return the job's full description.")
	flag.IntVar(&opts.Limit, "limit", 100, "Limit results (10-100).")
	flag.IntVar(&opts.Offset, "offset", 0, "Pagination offset.")

	flag.Parse()

	fmt.Printf("--- Search Configuration ---\n%+v\n\n", opts)

	return opts
}

func sendSuccessEmail(ctx context.Context, client mailer.Client, recipients []string, filename string, timestamp string, totalJobs int) error {
	subject := fmt.Sprintf("Job Search Results - %s", timestamp)
	body := fmt.Sprintf("Hello,\n\nPlease find attached the job search results for %s.\n\nTotal Jobs Found: %d", timestamp, totalJobs)
	attachments := []string{filename}

	msg := client.NewMessage(recipients, subject, body, attachments, false)
	return client.Send(ctx, msg)
}

func sendErrorEmail(ctx context.Context, client mailer.Client, cfg *config.Config, err error) {
	slog.Info("Attempting to send error alert...")

	timestamp := time.Now().Format(time.RFC1123)
	subject := fmt.Sprintf("Job Search Failed - %s", cfg.App.Name)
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
	`, cfg.App.Name, timestamp, err)

	msg := client.NewMessage(cfg.App.RecipientEmails, subject, body, nil, true)
	if err := client.Send(ctx, msg); err != nil {
		slog.Error("Failed to send error email", "error", err)
	}
}

func mapJobToRow(job linkedin.JobPosting) []string {
	sanitize := func(s string) string {
		if len(s) > 0 && (s[0] == '=' || s[0] == '+' || s[0] == '-' || s[0] == '@') {
			return "'" + s
		}
		return s
	}

	location := strings.Join(job.LocationsDerived, "; ")
	if location == "" {
		location = "Unknown"
	}

	employmentType := strings.Join(job.EmploymentType, "; ")
	if employmentType == "" {
		employmentType = "Unknown"
	}

	var remoteDerived = "FALSE"
	if job.RemoteDerived {
		remoteDerived = "TRUE"
	}

	return []string{
		sanitize(job.ID),
		sanitize(job.DatePosted),
		sanitize(job.Title),
		sanitize(job.Organization),
		sanitize(job.LinkedinOrgIndustry),
		sanitize(job.GetSalaryRange()),
		sanitize(remoteDerived),
		sanitize(location),
		sanitize(job.Seniority),
		sanitize(employmentType),
		sanitize(job.DescriptionText),
		sanitize(job.URL),
		sanitize(job.ExternalApplyURL),
	}
}

func mapAnalyzedJobToRow(job core.AnalyzedJob) []string {
	baseRow := mapJobToRow(job.JobPosting)

	matchScore := fmt.Sprintf("%d", job.Analysis.MatchScore)
	matchReason := job.Analysis.MatchReason

	return append([]string{matchScore, matchReason}, baseRow...)
}
