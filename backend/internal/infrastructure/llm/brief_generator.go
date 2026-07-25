package llm

import (
	"context"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

// briefGenerator adapts OpenAIClient to domainBrief.BriefGenerator.
type briefGenerator struct {
	client *OpenAIClient
}

// NewBriefGenerator creates a BriefGenerator backed by the given OpenAIClient.
func NewBriefGenerator(client *OpenAIClient) domainBrief.BriefGenerator {
	return &briefGenerator{client: client}
}

// Generate implements domainBrief.BriefGenerator.
func (g *briefGenerator) Generate(ctx context.Context, prompt string) (string, string, error) {
	resp, err := g.client.Chat(ctx, &domainLLM.LLMRequest{
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: prompt},
		},
	})
	if err != nil {
		return "", "", err
	}
	return resp.Content, resp.Provider, nil
}
