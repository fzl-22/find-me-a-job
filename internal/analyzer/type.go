package analyzer

import (
	"find-me-a-job/internal/linkedin"
)

type JobMatchAnalysis struct {
	MatchScore  int    `json:"match_score"`
	MatchReason string `json:"match_reason"`
}

type AnalyzedJob struct {
	linkedin.JobPosting
	Analysis JobMatchAnalysis
}
