package chat

import "context"

// Conversation 会话实体
type Conversation struct {
	ID        int64
	Title     string
	CreatedAt string
}

// Message 消息实体
type Message struct {
	ID             int64
	ConversationID int64
	Role           string // user / assistant
	Content        string
	Citations      []Citation
}

// Citation 引用来源
type Citation struct {
	SourceType string // article / project
	SourceID   int64
	Snippet    string
}

// LLMChatRequest LLM 调用请求
type LLMChatRequest struct {
	Model       string
	Messages    []Message
	Stream      bool
}

// LLMChatResponse LLM 调用响应
type LLMChatResponse struct {
	Content string
	Citations []Citation
}

// ConversationRepository 会话仓储接口
type ConversationRepository interface {
	Create(ctx context.Context, conv *Conversation) error
	FindByID(ctx context.Context, id int64) (*Conversation, error)
	List(ctx context.Context, page, pageSize int) ([]*Conversation, int64, error)
}

// MessageRepository 消息仓储接口
type MessageRepository interface {
	Create(ctx context.Context, msg *Message) error
	ListByConversation(ctx context.Context, convID int64) ([]*Message, error)
}

// LLMPort LLM 调用端口（由 infrastructure/llm 实现）
type LLMPort interface {
	Chat(ctx context.Context, req LLMChatRequest) (*LLMChatResponse, error)
	ChatStream(ctx context.Context, req LLMChatRequest) (<-chan string, error)
}
