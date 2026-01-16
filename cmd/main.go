package main

import (
	"find-me-a-job/internal/config"
	"flag"
	"fmt"
	"log"
)

type SearchOptions struct {
	AdvancedTitleFilter     string
	LocationFilter          string
	DescriptionFilter       string
	TypeFilter              string
	AIExperienceLevelFilter string
	AIWorkArrangementFilter string
	DescriptionType         string
	Limit                   int
	Offset                  int
}

func main() {
	var opts SearchOptions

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

	fmt.Printf("--- Config ---\n%v\n", cfg)
}
