package main

import (
	"context"
	"find-me-a-job/internal/config"
	"find-me-a-job/internal/exporter"
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/internal/mailer"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	opts := parseSearchFlags()

	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Error loading environment variables: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mailerClient, err := mailer.New(cfg.Mailer)
	if err != nil {
		log.Fatalf("Error creating mailer client: %v", err)
	}

	// fetch jobs
	linkedinClient := linkedin.New(cfg.RapidLinkedin)
	fmt.Println("Fetching jobs...")
	jobs, err := linkedinClient.FindJobs(opts)
	if err != nil {
		handleErrorAndExit(ctx, *mailerClient, cfg, fmt.Errorf("failed to fetch jobs %w", err))
	}
	fmt.Printf("Successfully fetched %d jobs:\n", len(jobs))

	// export to csv
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("jobs_%s.csv", timestamp)
	headers := []string{"ID", "Date Posted", "Title", "Company", "Industry", "Salary", "Remote", "Location", "Seniority", "Employment Type", "Description", "URL", "External Apply URL"}

	err = exporter.ToCSV(filename, jobs, headers, mapJobToRow)
	if err != nil {
		handleErrorAndExit(ctx, *mailerClient, cfg, fmt.Errorf("failed saving CSV: %w", err))
	}
	fmt.Printf("Saved to %s\n", filename)

	// send success email
	sendSuccessEmail(ctx, *mailerClient, cfg.App.RecipientEmails, filename, timestamp, len(jobs))
}

func sendSuccessEmail(ctx context.Context, mailerClient mailer.Client, recipients []string, filename string, timestamp string, totalJobs int) {
	fmt.Println("Sending success email with attachment...")

	subject := fmt.Sprintf("Job Search Results - %s", timestamp)
	body := fmt.Sprintf("Hello,\n\nPlease find attached the job search results for %s.\n\nTotal Jobs Found: %d", timestamp, totalJobs)

	msg := mailerClient.NewMessage(
		recipients,
		subject,
		body,
		[]string{filename},
		false,
	)

	if err := mailerClient.Send(ctx, msg); err != nil {
		log.Printf("Failed to send success email: %v", err)
		return
	}
	fmt.Println("Email sent successfully!")

}

func handleErrorAndExit(ctx context.Context, mailerClient mailer.Client, cfg *config.Config, err error) {
	log.Printf("Critical Error: %v", err)

	fmt.Println("Attempting to send error email...")

	timestamp := time.Now().Format("2006-01-02 15:04:05 MST")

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

	msg := mailerClient.NewMessage(
		cfg.App.RecipientEmails,
		subject,
		body,
		nil,
		true,
	)

	if mailErr := mailerClient.Send(ctx, msg); mailErr != nil {
		log.Printf("Failed to send error email %v", mailErr)
	} else {
		fmt.Println("Error alert sent.")
	}

	os.Exit(1)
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

func mapJobToRow(job linkedin.JobPosting) []string {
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
