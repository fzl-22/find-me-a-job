package ports

import "find-me-a-job/internal/core/domain"

// JobSearcher is the contract for any job source (LinkedIn, Jobstreet, etc.).
type JobSearcher interface {
	FindJobs(opts domain.SearchOptions) ([]domain.Job, error)
}
