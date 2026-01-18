package job

type Searcher interface {
	FindJobs(opts SearchOptions) ([]JobPosting, error)
}
