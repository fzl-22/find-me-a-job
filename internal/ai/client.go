package ai

import "context"

type Config struct {
	Provider string `mapstructure:"provider"`
	Model    string `mapstructure:"model"`
}

type Client interface {
	Generate(ctx context.Context, prompt string) (string, error)
}
