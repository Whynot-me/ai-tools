package llm

import (
	"context"
	"errors"
	"testing"
)

// TestMessageRole_Constants verifies the three documented message roles match
// the wire format expected by upstream LLM providers.
func TestMessageRole_Constants(t *testing.T) {
	cases := []struct {
		got  MessageRole
		want string
	}{
		{RoleUser, "user"},
		{RoleAssistant, "assistant"},
		{RoleSystem, "system"},
	}
	for _, c := range cases {
		if string(c.got) != c.want {
			t.Errorf("MessageRole = %q, want %q", string(c.got), c.want)
		}
	}
}

// TestValueObjects_Constructible verifies the structs compile and hold fields
// as documented. Application/infra code marshals LLMRequest to JSON; the tags
// are part of the contract.
func TestValueObjects_Constructible(t *testing.T) {
	msg := Message{Role: RoleUser, Content: "hi"}
	if msg.Role != RoleUser || msg.Content != "hi" {
		t.Errorf("Message round-trip failed: %+v", msg)
	}

	req := LLMRequest{
		Model:       "gpt-test",
		Messages:    []Message{msg},
		Temperature: 0.7,
		MaxTokens:   256,
	}
	if req.Model != "gpt-test" || len(req.Messages) != 1 || req.Temperature != 0.7 || req.MaxTokens != 256 {
		t.Errorf("LLMRequest round-trip failed: %+v", req)
	}

	resp := LLMResponse{Content: "ok", Provider: "mock", TotalTokens: 99}
	if resp.Content != "ok" || resp.Provider != "mock" || resp.TotalTokens != 99 {
		t.Errorf("LLMResponse round-trip failed: %+v", resp)
	}
}

// stubLLMPort satisfies LLMPort. Compile-time assertion below guarantees the
// interface signature does not drift.
type stubLLMPort struct {
	chatFn func(ctx context.Context, req *LLMRequest) (*LLMResponse, error)
}

func (s *stubLLMPort) Chat(ctx context.Context, req *LLMRequest) (*LLMResponse, error) {
	return s.chatFn(ctx, req)
}

var _ LLMPort = (*stubLLMPort)(nil)

// TestLLMPort_ChatPropagates verifies the port round-trips request -> response
// and surfaces errors.
func TestLLMPort_ChatPropagates(t *testing.T) {
	wantErr := errors.New("provider timeout")
	port := &stubLLMPort{
		chatFn: func(ctx context.Context, req *LLMRequest) (*LLMResponse, error) {
			if req == nil {
				t.Errorf("LLMRequest must not be nil")
			}
			return nil, wantErr
		},
	}
	_, err := port.Chat(context.Background(), &LLMRequest{Model: "x"})
	if !errors.Is(err, wantErr) {
		t.Errorf("got err %v, want %v", err, wantErr)
	}
}
