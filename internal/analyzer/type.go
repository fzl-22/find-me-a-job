package analyzer

import "find-me-a-job/pkg/job"

type JobMatchAnalysis struct {
	MatchScore     int      `json:"match_score"`
	MatchReason    string   `json:"match_reason"`
	MatchingSkills []string `json:"matching_skills"`
	MissingSkills  []string `json:"missing_skills"`
}

type AnalyzedJob struct {
	job.JobPosting
	Analysis JobMatchAnalysis
}
