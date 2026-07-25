package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

func TestOpenAIClient_Chat_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"choices": [{"message": {"content": "Hello from LLM"}}],
			"usage": {"total_tokens": 42}
		}`))
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", "openai", 30*time.Second)
	resp, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Content != "Hello from LLM" {
		t.Errorf("expected 'Hello from LLM', got '%s'", resp.Content)
	}
	if resp.Provider != "openai" {
		t.Errorf("expected provider 'openai', got '%s'", resp.Provider)
	}
}

func TestOpenAIClient_Chat_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", "openai", 10*time.Millisecond)
	_, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestOpenAIClient_Chat_NonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error": {"message": "rate limited"}}`))
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", "openai", 30*time.Second)
	_, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err == nil {
		t.Fatal("expected error for non-200 status, got nil")
	}
}
