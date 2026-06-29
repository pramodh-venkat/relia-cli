package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAI Chat Completion payload structures
type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRequest struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
}

type openAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type openAIChoice struct {
	Message openAIMessage `json:"message"`
}

type openAIResponse struct {
	Choices []openAIChoice `json:"choices"`
	Usage   openAIUsage    `json:"usage"`
}

// OpenAI Embeddings payload structures
type embeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embeddingData struct {
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type embeddingResponse struct {
	Data []embeddingData `json:"data"`
}

// OpenAIProvider implements the Provider interface for OpenAI models.
type OpenAIProvider struct {
	Model  string
	APIKey string
	Client *http.Client
}

// NewOpenAIProvider instantiates a configured OpenAI driver.
func NewOpenAIProvider(model string, apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		Model:  model,
		APIKey: apiKey,
		Client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *OpenAIProvider) GetModelName() string {
	return p.Model
}

func (p *OpenAIProvider) GetCompletion(ctx context.Context, prompt string, temperature float64) (string, CompletionUsage, error) {
	reqPayload := openAIRequest{
		Model:       p.Model,
		Temperature: temperature,
		Messages: []openAIMessage{
			{Role: "user", Content: prompt},
		},
	}

	jsonData, err := json.Marshal(reqPayload)
	if err != nil {
		return "", CompletionUsage{}, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", CompletionUsage{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.Client.Do(req)
	if err != nil {
		return "", CompletionUsage{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", CompletionUsage{}, fmt.Errorf("OpenAI returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var respPayload openAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&respPayload); err != nil {
		return "", CompletionUsage{}, err
	}

	if len(respPayload.Choices) == 0 {
		return "", CompletionUsage{}, fmt.Errorf("empty chat completions choices returned")
	}

	return respPayload.Choices[0].Message.Content, CompletionUsage{
		PromptTokens:     respPayload.Usage.PromptTokens,
		CompletionTokens: respPayload.Usage.CompletionTokens,
	}, nil
}

func (p *OpenAIProvider) GetEmbeddings(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	reqPayload := embeddingRequest{
		Model: "text-embedding-3-small",
		Input: texts,
	}

	jsonData, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/embeddings", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embeddings returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var respPayload embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&respPayload); err != nil {
		return nil, err
	}

	vectors := make([][]float64, len(texts))
	for _, item := range respPayload.Data {
		if item.Index < len(vectors) {
			vectors[item.Index] = item.Embedding
		}
	}

	return vectors, nil
}

func (p *OpenAIProvider) CalculateCost(promptTokens, completionTokens int) float64 {
	var inputRate, outputRate float64

	switch strings.ToLower(p.Model) {
	case "gpt-4o-mini", "gpt-4o-mini-2024-07-18":
		inputRate = 0.150 / 1000000.0
		outputRate = 0.600 / 1000000.0
	case "gpt-4o", "gpt-4o-2024-05-13", "gpt-4o-2024-08-06":
		inputRate = 5.00 / 1000000.0
		outputRate = 15.00 / 1000000.0
	default:
		inputRate = 0.150 / 1000000.0
		outputRate = 0.600 / 1000000.0
	}

	return (float64(promptTokens) * inputRate) + (float64(completionTokens) * outputRate)
}
