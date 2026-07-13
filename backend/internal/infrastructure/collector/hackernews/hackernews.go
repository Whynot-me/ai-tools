package hackernews

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

var aiKeywords = []string{
	"ai", "artificial intelligence", "machine learning", "deep learning",
	"llm", "gpt", "chatgpt", "openai", "anthropic", "claude",
	"large language model", "neural network", "transformer", "rag",
	"diffusion", "generative", "copilot", "bert", "nlp",
	"computer vision", "reinforcement learning",
}

type collector struct {
	timeout time.Duration
	client  *http.Client
}

func New(cfg *shared.Config) domainCollection.ArticleCollector {
	return &collector{
		timeout: cfg.HNTimeout,
		client:  &http.Client{Timeout: cfg.HNTimeout},
	}
}

func (c *collector) Name() string { return "hackernews" }

func (c *collector) FetchArticles(ctx context.Context) ([]domainCollection.CollectedArticle, error) {
	topIDs, err := c.fetchTopStoryIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取 Top Stories 失败: %w", err)
	}

	if len(topIDs) > 50 {
		topIDs = topIDs[:50]
	}

	type storyResult struct {
		id    int
		story *hnStory
		err   error
	}
	ch := make(chan storyResult, len(topIDs))

	for _, id := range topIDs {
		id := id
		go func() {
			story, err := c.fetchStory(ctx, id)
			ch <- storyResult{id: id, story: story, err: err}
		}()
	}

	var articles []domainCollection.CollectedArticle
	for i := 0; i < len(topIDs); i++ {
		result := <-ch
		if result.err != nil {
			log.Printf("[hackernews] 获取故事 %d 失败: %v", result.id, result.err)
			continue
		}
		if result.story == nil || result.story.Title == "" {
			continue
		}
		if !isAIRelevant(result.story.Title, result.story.URL) {
			continue
		}
		publishedAt := time.Unix(int64(result.story.Time), 0)
		articles = append(articles, domainCollection.CollectedArticle{
			Title:       result.story.Title,
			Summary:     result.story.Title,
			Source:      "hackernews",
			SourceName:  "Hacker News",
			SourceID:    fmt.Sprintf("%d", result.story.ID),
			URL:         result.story.URL,
			ExternalID:  fmt.Sprintf("hn_%d", result.story.ID),
			PublishedAt: publishedAt,
		})
		if len(articles) >= 20 {
			break
		}
	}

	return articles, nil
}

func (c *collector) fetchTopStoryIDs(ctx context.Context) ([]int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://hacker-news.firebaseio.com/v0/topstories.json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var ids []int
	if err := json.Unmarshal(body, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

type hnStory struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Time  int    `json:"time"`
	Score int    `json:"score"`
}

func (c *collector) fetchStory(ctx context.Context, id int) (*hnStory, error) {
	u := fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var story hnStory
	if err := json.Unmarshal(body, &story); err != nil {
		return nil, err
	}
	return &story, nil
}

func isAIRelevant(title, url string) bool {
	lower := strings.ToLower(title + " " + url)
	for _, kw := range aiKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
