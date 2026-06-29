package provider

import "context"

// CompletionUsage records the prompt/completion token count of an LLM query.
type CompletionUsage struct {
	PromptTokens     int
	CompletionTokens int
}

// Provider defines the architectural interface for all supported LLM vendors.
type Provider interface {
	GetCompletion(ctx context.Context, prompt string, temperature float64) (string, CompletionUsage, error)
	GetEmbeddings(ctx context.Context, texts []string) ([][]float64, error)
	CalculateCost(promptTokens, completionTokens int) float64
	GetModelName() string
}
