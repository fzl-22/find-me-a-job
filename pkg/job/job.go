package job

type JobSearcher interface {
	FindJobs(opts SearchOptions) ([]JobPosting, error)
}
