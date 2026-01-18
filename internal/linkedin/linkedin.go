package linkedin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type RapidLinkedinConfig struct {
	ApiBaseURL   string `mapstructure:"api_base_url"`
	ApiHost      string `mapstructure:"api_host"`
	ApiKey       string `mapstructure:"api_key"`
	MockFilePath string `mapstructure:"mock_file_path"`
}

type SearchOptions struct {
	AdvancedTitleFilter     string
	LocationFilter          string
	DescriptionFilter       string
	TypeFilter              string
	AIExperienceLevelFilter string
	AIWorkArrangementFilter string
	DescriptionType         string
	Limit                   int
	Offset                  int
}

type APIErrorResponse struct {
	Message string `json:"message"`
}

type Client struct {
	config     RapidLinkedinConfig
	httpClient *http.Client
}

func NewClient(config RapidLinkedinConfig, timeout time.Duration) *Client {
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) FindJobs(opts SearchOptions) ([]JobPosting, error) {
	if c.config.MockFilePath != "" {
		return c.mockFindJobs(opts)
	}

	url, err := c.buildURL(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build url: %w", err)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("x-rapidapi-host", c.config.ApiHost)
	req.Header.Add("x-rapidapi-key", c.config.ApiKey)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return nil, fmt.Errorf("api request failed (status %d): failed to read error body: %w", res.StatusCode, err)
		}

		var apiErr APIErrorResponse
		if jsonErr := json.Unmarshal(bodyBytes, &apiErr); jsonErr == nil && apiErr.Message != "" {
			return nil, fmt.Errorf("api request failed (status %d): %s", res.StatusCode, apiErr.Message)
		}

		return nil, fmt.Errorf("api request failed (status %d): %s", res.StatusCode, string(bodyBytes))
	}

	var jobs []JobPosting
	if err := json.NewDecoder(res.Body).Decode(&jobs); err != nil {
		return nil, fmt.Errorf("failed to decode json: %w", err)
	}

	return jobs, nil
}

func (c *Client) mockFindJobs(opts SearchOptions) ([]JobPosting, error) {
	fmt.Printf("MOCK MODE: Loading jobs from %s with %v options\n", c.config.MockFilePath, opts)

	file, err := os.Open(c.config.MockFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open mock file: %w", err)
	}
	defer file.Close()

	var jobs []JobPosting
	if err := json.NewDecoder(file).Decode(&jobs); err != nil {
		return nil, fmt.Errorf("failed to decode mock json: %w", err)
	}

	time.Sleep(500 * time.Millisecond)

	return jobs, nil
}

func (c *Client) buildURL(opts SearchOptions) (string, error) {
	u := url.URL{
		Scheme: "https",
		Host:   c.config.ApiHost,
		Path:   "/active-jb-24h",
	}

	q := u.Query()

	q.Set("limit", strconv.Itoa(opts.Limit))
	q.Set("offset", strconv.Itoa(opts.Offset))
	q.Set("description_type", opts.DescriptionType)

	if opts.AdvancedTitleFilter != "" {
		q.Set("advanced_title_filter", opts.AdvancedTitleFilter)
	}
	if opts.LocationFilter != "" {
		q.Set("location_filter", opts.LocationFilter)
	}
	if opts.DescriptionFilter != "" {
		q.Set("description_filter", opts.DescriptionFilter)
	}
	if opts.TypeFilter != "" {
		q.Set("type_filter", opts.TypeFilter)
	}
	if opts.AIExperienceLevelFilter != "" {
		q.Set("ai_experience_level_filter", opts.AIExperienceLevelFilter)
	}
	if opts.AIWorkArrangementFilter != "" {
		q.Set("ai_work_arrangement_filter", opts.AIWorkArrangementFilter)
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}
