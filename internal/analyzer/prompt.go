package analyzer

import "strings"

func (c *Client) BuildJobMatchPrompt(resumeContent string, jobDescription string) string {
	template := `
	Role: You are an expert Technical Recruiter and Engineering Manager at a top-tier tech company. You are known for being strict but fair.

	Task: Evaluate the compatibility of a Candidate's Resume against a Job Description.

	Input Data:
	1. Candidate Resume:
	"""
	{{RESUME_CONTENT}}
	"""

	2. Job Description:
	"""
	{{JOB_DESCRIPTION}}
	"""

	Instructions:
	1. Analyze the Tech Stack match (Languages, Frameworks, Tools).
	2. Analyze the Experience Level match (Years of experience, Seniority).
	3. Analyze the Domain Knowledge match (Industry, specific problems solved).
	4. Ignore generic soft skills unless they are critical to the specific role (e.g., "Team Lead").
	5. Provide a Match Score from 0 to 100.
		- 0-50: Not a fit (Missing core skills or experience).
		- 51-75: Potential fit (Has most core skills, might lack specific domain exp).
		- 76-89: Strong fit (Matches almost all requirements).
		- 90-100: Perfect fit (Unicorn candidate).

	Output Format:
	You MUST output ONLY valid JSON with no additional text or markdown formatting. The JSON structure is:
	{
		"match_score": <number>,
		"match_reason": "<string: A concise 2-3 sentence explanation of the score>",
		"matching_skills": ["<string>", "<string>"],
		"missing_skills": ["<string>", "<string>"]
	}`

	p := strings.Replace(template, "{{RESUME_CONTENT}}", resumeContent, 1)
	p = strings.Replace(p, "{{JOB_DESCRIPTION}}", jobDescription, 1)

	return p
}
