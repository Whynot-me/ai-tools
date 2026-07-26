package llm

import "context"

// MessageRole 消息角色
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
)

// Message 对话消息
type Message struct {
	Role    MessageRole `json:"role"`
	Content string      `json:"content"`
}

// LLMRequest LLM 请求
type LLMRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// LLMResponse LLM 响应
type LLMResponse struct {
	Content     string
	Provider    string
	TotalTokens int
}

// LLMPort LLM 调用端口
type LLMPort interface {
	Chat(ctx context.Context, req *LLMRequest) (*LLMResponse, error)
}
