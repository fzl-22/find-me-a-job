package linkedin

import (
	"find-me-a-job/internal/core/domain"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBuildURL(t *testing.T) {
	c := NewClient(RapidLinkedinConfig{
		ApiHost: "linkedin-jobs-api.p.rapidapi.com",
		ApiKey:  "secret",
	}, 5*time.Second)

	url, err := c.buildURL(domain.SearchOptions{
		AdvancedTitleFilter:     "'Software' | 'Backend'",
		LocationFilter:          "Indonesia",
		DescriptionFilter:       "Golang",
		TypeFilter:              "FULL_TIME",
		AIExperienceLevelFilter: "0-2",
		AIWorkArrangementFilter: "Remote",
		DescriptionType:         "text",
		Limit:                   50,
		Offset:                  10,
	})
	if err != nil {
		t.Fatalf("buildURL returned error: %v", err)
	}

	if !strings.HasPrefix(url, "https://linkedin-jobs-api.p.rapidapi.com/active-jb-24h?") {
		t.Errorf("unexpected url: %s", url)
	}

	for _, want := range []string{
		"limit=50",
		"offset=10",
		"description_type=text",
		"advanced_title_filter=",
		"location_filter=Indonesia",
		"description_filter=Golang",
		"type_filter=FULL_TIME",
		"ai_experience_level_filter=0-2",
		"ai_work_arrangement_filter=Remote",
	} {
		if !strings.Contains(url, want) {
			t.Errorf("url %q does not contain %q", url, want)
		}
	}
}

func TestBuildURLEmptyOptionals(t *testing.T) {
	c := NewClient(RapidLinkedinConfig{ApiHost: "host.example.com", ApiKey: "k"}, 5*time.Second)
	url, err := c.buildURL(domain.SearchOptions{Limit: 100, Offset: 0, DescriptionType: "text"})
	if err != nil {
		t.Fatalf("buildURL returned error: %v", err)
	}
	if strings.Contains(url, "location_filter=") {
		t.Errorf("empty optional filter should be omitted, got %s", url)
	}
}

func TestFindJobsMock(t *testing.T) {
	// write a tiny mock file and load it
	mockContent := `[{"id":"1","title":"Mock Job","date_posted":"2026-01-01"}]`
	tmp := t.TempDir() + "/mock.json"
	if err := os.WriteFile(tmp, []byte(mockContent), 0o600); err != nil {
		t.Fatalf("failed to write mock file: %v", err)
	}

	c := NewClient(RapidLinkedinConfig{MockFilePath: tmp}, 5*time.Second)
	jobs, err := c.FindJobs(domain.SearchOptions{})
	if err != nil {
		t.Fatalf("FindJobs returned error: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(jobs))
	}
	if jobs[0].ID != "1" || jobs[0].Title != "Mock Job" {
		t.Errorf("unexpected job: %+v", jobs[0])
	}
}
