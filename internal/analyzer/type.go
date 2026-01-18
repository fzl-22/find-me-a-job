package analyzer

import (
	"find-me-a-job/internal/linkedin"
)

type JobMatchAnalysis struct {
	MatchScore     int      `json:"match_score"`
	MatchReason    string   `json:"match_reason"`
	MatchingSkills []string `json:"matching_skills"`
	MissingSkills  []string `json:"missing_skills"`
}

type AnalyzedJob struct {
	linkedin.JobPosting
	Analysis JobMatchAnalysis
}
