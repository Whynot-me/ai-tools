package newsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

type collector struct {
	apiKey  string
	timeout time.Duration
	client  *http.Client
}

func New(cfg *shared.Config) domainCollection.ArticleCollector {
	return &collector{
		apiKey:  cfg.NewsAPIKey,
		timeout: cfg.NewsAPITimeout,
		client: &http.Client{
			Timeout: cfg.NewsAPITimeout,
		},
	}
}

func (c *collector) Name() string { return "newsapi" }

func (c *collector) FetchArticles(ctx context.Context) ([]domainCollection.CollectedArticle, error) {
	if c.apiKey == "" {
		return nil, domainCollection.ErrCollectorKeyNotSet
	}

	params := url.Values{}
	params.Set("q", "AI")
	params.Set("language", "en")
	params.Set("sortBy", "publishedAt")
	params.Set("pageSize", "100")

	u := fmt.Sprintf("https://newsapi.org/v2/everything?%s", params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回错误状态 %d: %s", resp.StatusCode, string(body))
	}

	var apiResp newsAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Status == "error" {
		return nil, fmt.Errorf("API 返回错误: %s", apiResp.Message)
	}

	articles := make([]domainCollection.CollectedArticle, 0, len(apiResp.Articles))
	for _, a := range apiResp.Articles {
		publishedAt, _ := time.Parse(time.RFC3339, a.PublishedAt)
		articles = append(articles, domainCollection.CollectedArticle{
			Title:       a.Title,
			Summary:     a.Description,
			Source:      "newsapi",
			SourceName:  a.Source.Name,
			SourceID:    a.Source.ID,
			URL:         a.URL,
			ExternalID:  a.URL,
			PublishedAt: publishedAt,
		})
	}

	return articles, nil
}

type newsAPIResponse struct {
	Status       string        `json:"status"`
	TotalResults int           `json:"totalResults"`
	Articles     []newsArticle `json:"articles"`
	Message      string        `json:"message,omitempty"`
	Code         string        `json:"code,omitempty"`
}

type newsArticle struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	URL         string         `json:"url"`
	PublishedAt string         `json:"publishedAt"`
	Source      newsAPISource  `json:"source"`
}

type newsAPISource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
