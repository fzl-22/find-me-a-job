package gemini

import (
	"context"
	"find-me-a-job/internal/core/ports"
	"fmt"

	"google.golang.org/genai"
)

// Client implements ports.AIClient using Google Gemini.
type Client struct {
	client *genai.Client
	model  string
}

func NewClient(ctx context.Context, model string) (*Client, error) {
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	return &Client{
		client: client,
		model:  model,
	}, nil
}

func (c *Client) GenerateContent(ctx context.Context, prompt string, config *ports.GenerateContentConfig) (string, error) {
	var genaiConfig *genai.GenerateContentConfig
	if config != nil {
		genaiConfig = &genai.GenerateContentConfig{
			Temperature:        config.Temperature,
			ResponseMIMEType:   config.ResponseMIMEType,
			ResponseJsonSchema: config.ResponseJsonSchema,
		}
	}

	result, err := c.client.Models.GenerateContent(
		ctx,
		c.model,
		genai.Text(prompt),
		genaiConfig,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	return result.Text(), nil
}
