package main

import (
	"context"
	"find-me-a-job/internal/adapters/config"
	"find-me-a-job/internal/adapters/gemini"
	"find-me-a-job/internal/adapters/linkedin"
	"find-me-a-job/internal/adapters/smtp"
	"find-me-a-job/internal/core/application"
	"find-me-a-job/internal/core/domain"
	"find-me-a-job/internal/core/ports"
	"flag"
	"fmt"
	"log/slog"
	"os"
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

	timeout := time.Duration(cfg.App.TimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	notifier, err := smtp.NewClient(cfg.Mailer)
	if err != nil {
		slog.Error("Mailer init failed", "error", err)
		os.Exit(1)
	}

	searcher := linkedin.NewClient(cfg.RapidLinkedin, timeout)

	var analyzer *application.JobAnalyzer
	if cfg.AI.Enabled {
		var aiClient ports.AIClient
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
		analyzer = application.NewJobAnalyzer(aiClient)
	}

	useCase := application.NewSearchJobs(searcher, analyzer, notifier, cfg.App.Name, cfg.App.RecipientEmails)

	if err := useCase.Execute(ctx, application.SearchJobsInput{
		SearchOptions: flags.searchOpts,
		ResumeContent: cfg.User.ResumeContent,
		Concurrency:   flags.concurrency,
		AIEnabled:     cfg.AI.Enabled,
	}); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

type Flags struct {
	searchOpts  domain.SearchOptions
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
