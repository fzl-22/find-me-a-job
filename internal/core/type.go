package core

import (
	"find-me-a-job/internal/analyzer"
	"find-me-a-job/internal/linkedin"
)

type AnalyzedJob struct {
	linkedin.JobPosting
	Analysis analyzer.JobMatchResult
}
