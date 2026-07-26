package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

		// Decode and verify request body shape: model, messages, temperature, max_tokens.
		var got struct {
			Model       string    `json:"model"`
			Messages    []message `json:"messages"`
			Temperature float64   `json:"temperature"`
			MaxTokens   int       `json:"max_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if got.Model != "gpt-4o-mini" {
			t.Errorf("expected model 'gpt-4o-mini', got %q", got.Model)
		}
		if len(got.Messages) == 0 {
			t.Fatal("expected at least one message, got none")
		}
		if got.Messages[0].Role != "user" {
			t.Errorf("expected first message role 'user', got %q", got.Messages[0].Role)
		}
		if got.Messages[0].Content != "Hi" {
			t.Errorf("expected first message content 'Hi', got %q", got.Messages[0].Content)
		}
		if got.Temperature != 0.7 {
			t.Errorf("expected temperature 0.7, got %v", got.Temperature)
		}
		if got.MaxTokens != 256 {
			t.Errorf("expected max_tokens 256, got %d", got.MaxTokens)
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
		Model:       "gpt-4o-mini",
		Temperature: 0.7,
		MaxTokens:   256,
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
	if resp.TotalTokens != 42 {
		t.Errorf("expected total_tokens 42, got %d", resp.TotalTokens)
	}
}

// message mirrors the on-the-wire shape for request-body assertions.
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func TestOpenAIClient_Chat_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// 30ms client timeout vs 200ms server sleep — comfortable margin to
	// avoid CI flakiness on loaded runners while still exercising the
	// http.Client.Timeout path.
	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", "openai", 30*time.Millisecond)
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
	if !strings.Contains(err.Error(), "rate limited") {
		t.Errorf("expected error to contain 'rate limited', got: %v", err)
	}
}

// TestOpenAIClient_Chat_NoChoices covers the 200-OK-but-empty-choices path,
// which previously returned a generic "parse response failed" error.
func TestOpenAIClient_Chat_NoChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices": [], "usage": {"total_tokens": 0}}`))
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
		t.Fatal("expected error for empty choices, got nil")
	}
	if !strings.Contains(err.Error(), "no choices") {
		t.Errorf("expected error to mention 'no choices', got: %v", err)
	}
}

// TestOpenAIClient_Chat_NonOK_ExemptFallback exercises the body-excerpt
// fallback path: server returns 500 with a non-JSON body that contains a
// credential. The error must (a) surface the body for diagnosis and
// (b) redact the secret so it never reaches operator logs.
func TestOpenAIClient_Chat_NonOK_ExemptFallback(t *testing.T) {
	secret := "sk-abcdefghijklmnopqrstuvwxyz1234567890"
	body := "internal error while proxying; saw token " + secret + " in upstream"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(body))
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
		t.Fatal("expected error for 500 status, got nil")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("error leaked raw secret: %v", err)
	}
	if !strings.Contains(err.Error(), "sk-***") {
		t.Errorf("expected redacted placeholder 'sk-***' in error, got: %v", err)
	}
}

// TestOpenAIClient_Chat_NonOK_JSONErrorRedacted verifies the JSON error path
// (structured {"error":{"message":...}}) also scrubs credentials. A provider
// that echoes the offending api_key back inside error.message must not leak it
// into the returned error / operator logs.
func TestOpenAIClient_Chat_NonOK_JSONErrorRedacted(t *testing.T) {
	secret := "sk-abcdefghijklmnopqrstuvwxyz1234567890"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": {"message": "invalid api key ` + secret + ` supplied"}}`))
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
		t.Fatal("expected error for 401 status, got nil")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("JSON error path leaked raw secret: %v", err)
	}
	if !strings.Contains(err.Error(), "sk-***") {
		t.Errorf("expected redacted placeholder 'sk-***' in error, got: %v", err)
	}
}

// TestRedactSecrets locks down the credential redaction patterns.
func TestRedactSecrets(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "authorization header lower",
			input: "Authorization: Bearer sk-abcdefghijklmnopqrstuv",
			want:  "Authorization: Bearer ***",
		},
		{
			name:  "authorization header case-insensitive",
			input: "AUTHORIZATION: bearer my-token-value",
			want:  "Authorization: Bearer ***",
		},
		{
			name:  "openai sk- key",
			input: "key was sk-abcdefghijklmnopqrstuvwxyz0123 trailing",
			want:  "key was sk-*** trailing",
		},
		{
			name:  "groq gsk_ key",
			input: "leaked gsk_abcdefghijklmnopqrstuvwxyz0123 here",
			want:  "leaked gsk_*** here",
		},
		{
			name:  "json api_key field",
			input: `{"api_key":"super-secret-value","other":"keep"}`,
			want:  `{"api_key":"***","other":"keep"}`,
		},
		{
			name:  "no secrets left untouched",
			input: "plain error message with no credentials",
			want:  "plain error message with no credentials",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := redactSecrets(tc.input)
			if got != tc.want {
				t.Errorf("redactSecrets(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
