package main

import (
	"find-me-a-job/internal/config"
	"find-me-a-job/internal/linkedin"
	"flag"
	"fmt"
	"log"
)

func main() {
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

	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Error loading environment variables: %v", err)
	}

	linkedinClient := linkedin.New(cfg.RapidLinkedin)
	fmt.Println("Linkedin client initialized. Fetching jobs...")

	jobs, err := linkedinClient.FindJobs(opts)
	if err != nil {
		log.Fatalf("Failed to fetch jobsL %v", err)
	}

	fmt.Printf("Successfully fetched %d jobs:\n", len(jobs))
	fmt.Println("---------------------------------------------------")

	for _, job := range jobs {
		fmt.Printf(
			"Title: %s\nCompany: %s\nSalary: %s\n\n",
			job.Title,
			job.Organization,
			job.GetSalaryRange(),
		)
	}
}
