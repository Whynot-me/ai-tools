package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

// chatCompletionRequest OpenAI-compatible chat completion request body
type chatCompletionRequest struct {
	Model       string                  `json:"model"`
	Messages    []chatCompletionMessage `json:"messages"`
	Temperature float64                 `json:"temperature,omitempty"`
	MaxTokens   int                     `json:"max_tokens,omitempty"`
}

type chatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatCompletionResponse OpenAI-compatible chat completion response
type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

type errorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// OpenAIClient OpenAI-compatible HTTP client implementing LLMPort
type OpenAIClient struct {
	baseURL    string
	apiKey     string
	model      string
	provider   string
	httpClient *http.Client
}

// NewOpenAIClient builds a client. provider is the human-readable name used
// to fill LLMResponse.Provider (e.g. "openai", "deepseek", "zhipu").
func NewOpenAIClient(baseURL, apiKey, model, provider string, timeout time.Duration) *OpenAIClient {
	return &OpenAIClient{
		baseURL:  baseURL,
		apiKey:   apiKey,
		model:    model,
		provider: provider,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *OpenAIClient) Chat(ctx context.Context, req *domainLLM.LLMRequest) (*domainLLM.LLMResponse, error) {
	model := req.Model
	if model == "" {
		model = c.model
	}

	apiMessages := make([]chatCompletionMessage, len(req.Messages))
	for i, m := range req.Messages {
		apiMessages[i] = chatCompletionMessage{
			Role:    string(m.Role),
			Content: m.Content,
		}
	}

	apiReq := chatCompletionRequest{
		Model:       model,
		Messages:    apiMessages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp errorResponse
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("llm api error (status=%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		// Fall back to a body excerpt so the operator can diagnose without re-running.
		excerpt := string(respBody)
		if len(excerpt) > 256 {
			excerpt = excerpt[:256] + "..."
		}
		return nil, fmt.Errorf("llm api error (status=%d): %s", resp.StatusCode, excerpt)
	}

	var apiResp chatCompletionResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response failed: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("llm response has no choices")
	}

	return &domainLLM.LLMResponse{
		Content:     apiResp.Choices[0].Message.Content,
		Provider:    c.provider,
		TotalTokens: apiResp.Usage.TotalTokens,
	}, nil
}
