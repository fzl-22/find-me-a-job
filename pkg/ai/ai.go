package ai

import "context"

type Config struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
}

type GenerateContentConfig struct {
	Temperature        *float32 `json:"temperature,omitempty"`
	ResponseMIMEType   string   `json:"responseMimeType,omitempty"`
	ResponseJsonSchema any      `json:"responseJsonSchema,omitempty"`
}

type Client interface {
	GenerateContent(ctx context.Context, prompt string, config *GenerateContentConfig) (string, error)
}
