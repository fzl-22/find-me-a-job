package analyzer

import (
	"find-me-a-job/internal/linkedin"
)

type JobMatchResult struct {
	MatchScore  int    `json:"match_score"`
	MatchReason string `json:"match_reason"`
}

type AnalyzedJob struct {
	linkedin.JobPosting
	Analysis JobMatchResult
}
