package ports

import "context"

// GenerateContentConfig holds optional AI generation settings.
type GenerateContentConfig struct {
	Temperature        *float32 `json:"temperature,omitempty"`
	ResponseMIMEType   string   `json:"responseMimeType,omitempty"`
	ResponseJsonSchema any      `json:"responseJsonSchema,omitempty"`
}

// AIClient is the contract for any AI provider used for job analysis.
type AIClient interface {
	GenerateContent(ctx context.Context, prompt string, config *GenerateContentConfig) (string, error)
}
