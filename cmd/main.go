package main

import (
	"context"
	"find-me-a-job/internal/analyzer"
	"find-me-a-job/internal/config"
	"find-me-a-job/internal/gemini"
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/pkg/ai"
	"find-me-a-job/pkg/exporter"
	"find-me-a-job/pkg/job"
	"find-me-a-job/pkg/mailer"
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

	flags := parseFlags()

	cfg, err := config.New()
	if err != nil {
		slog.Error("Config load failed", "error", err)
		os.Exit(1)
	}

	fmt.Println("config: ", cfg)

	timeout := time.Duration(cfg.App.TimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	mailerClient, err := mailer.NewClient(cfg.Mailer)
	if err != nil {
		slog.Error("Mailer init failed", "error", err)
		os.Exit(1)
	}

	linkedinClient := linkedin.NewClient(cfg.RapidLinkedin, timeout)

	var aiClient ai.Client

	if cfg.AI.Provider == "gemini" {
		aiClient, err = gemini.NewClient(ctx, cfg.AI.Model)
	} else {
		slog.Error("AI init failed", "error", fmt.Errorf("ai provider is not supported: %s", cfg.AI.Provider))
		os.Exit(1)
	}
	if err != nil {
		slog.Error("AI init failed", "error", err)
		os.Exit(1)
	}

	// AI orchestrator
	analyzerClient := analyzer.NewClient(&aiClient)

	app := &Application{
		JobSearcher: linkedinClient,
		Analyzer:    analyzerClient,
		Mailer:      mailerClient,
		Config:      cfg,
	}

	if err := app.Run(ctx, flags); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

type Application struct {
	JobSearcher job.Searcher
	Analyzer    *analyzer.Client
	Mailer      *mailer.Client
	Config      *config.Config
}

func (app *Application) Run(ctx context.Context, flags Flags) error {
	timeout := time.Duration(app.Config.App.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	slog.Info("Starting job search", "limit", flags.searchOpts.Limit)

	jobs, err := app.JobSearcher.FindJobs(flags.searchOpts)
	if err != nil {
		sendErrorEmail(ctx, *app.Mailer, app.Config, err)
		return fmt.Errorf("fetch jobs failed: %w", err)
	}

	slog.Info("Jobs fetched successfully", "count", len(jobs))

	batchAnalysisResult := app.Analyzer.BatchAnalyze(ctx, app.Config.User.ResumeContent, jobs, flags.concurrency)

	slog.Info("Jobs analyzed successfully", "count", len(batchAnalysisResult))

	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("jobs_%s.csv", timestamp)
	headers := []string{"ID", "Match Score", "Match Reason", "Matching Skills", "Missing Skills", "Date Posted", "Title", "Company", "Industry", "Salary", "Remote", "Location", "Seniority", "Employment Type", "Description", "URL", "External Apply URL"}

	if err := exporter.ToCSV(filename, headers, batchAnalysisResult, mapAnalyzedJobToRow); err != nil {
		sendErrorEmail(ctx, *app.Mailer, app.Config, err)
		return fmt.Errorf("csv export failed: %w", err)
	}

	slog.Info("CSV saved", "filename", filename)

	if err := sendSuccessEmail(ctx, *app.Mailer, app.Config.App.RecipientEmails, filename, timestamp, len(jobs)); err != nil {
		slog.Warn("Failed to send success email", "error", err)
	}

	return nil
}

type Flags struct {
	searchOpts  job.SearchOptions
	concurrency int
}

func parseFlags() Flags {
	var flags Flags

	flag.StringVar(&flags.searchOpts.AdvancedTitleFilter, "advanced-title-filter", "", "Advanced Title filter which enables more features like parenthesis, 'AND', and prefix searching.")
	flag.StringVar(&flags.searchOpts.LocationFilter, "location-filter", "", "Filter on location.")
	flag.StringVar(&flags.searchOpts.DescriptionFilter, "description-filter", "", "Filter on the job description.")
	flag.StringVar(&flags.searchOpts.TypeFilter, "type-filter", "CONTRACTOR,FULL_TIME", "Filter on a specific job type. The options are: CONTRACTOR, FULL_TIME, INTERN, OTHER, PART_TIME, TEMPORARY, VOLUNTEER")
	flag.StringVar(&flags.searchOpts.AIExperienceLevelFilter, "ai-experience-level-filter", "0-2,2-5", "AI-based experience level (years).")
	flag.StringVar(&flags.searchOpts.AIWorkArrangementFilter, "ai-work-arrangement-filter", "On-site, Hybrid,Remote OK,Remote Solely", "Filter for work arrangement: On-site, Hybrid, Remote OK, Remote Solely")
	flag.StringVar(&flags.searchOpts.DescriptionType, "description-type", "text", "Return the job's full description.")
	flag.IntVar(&flags.searchOpts.Limit, "limit", 100, "Limit results (10-100).")
	flag.IntVar(&flags.searchOpts.Offset, "offset", 0, "Pagination offset.")

	flag.IntVar(&flags.concurrency, "concurrency", 10, "Max concurrency for AI analysis.")

	flag.Parse()

	fmt.Printf("--- Search Configuration ---\n%+v\n\n", flags.searchOpts)
	fmt.Printf("--- Concurrency: %d\n\n", flags.concurrency)

	return flags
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

func mapAnalyzedJobToRow(job analyzer.AnalyzedJob) []string {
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

	var remoteDerived = "FALSE"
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
