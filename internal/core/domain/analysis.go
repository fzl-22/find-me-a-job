package domain

// JobMatchAnalysis is the AI-produced assessment of a job against a resume.
type JobMatchAnalysis struct {
	MatchScore     int      `json:"match_score"`
	MatchReason    string   `json:"match_reason"`
	MatchingSkills []string `json:"matching_skills"`
	MissingSkills  []string `json:"missing_skills"`
}

// AnalyzedJob pairs a job with its match analysis.
type AnalyzedJob struct {
	Job
	Analysis JobMatchAnalysis
}
