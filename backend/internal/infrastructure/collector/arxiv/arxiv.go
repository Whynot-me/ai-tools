package arxiv

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

type collector struct {
	timeout time.Duration
	client  *http.Client
}

func New(cfg *shared.Config) domainCollection.ArticleCollector {
	return &collector{
		timeout: cfg.ArXivTimeout,
		client:  &http.Client{Timeout: cfg.ArXivTimeout},
	}
}

func (c *collector) Name() string { return "arxiv" }

func (c *collector) FetchArticles(ctx context.Context) ([]domainCollection.CollectedArticle, error) {
	query := "search_query=(cat:cs.AI+OR+cat:cs.LG+OR+cat:cs.CL)&sortBy=submittedDate&sortOrder=descending&max_results=50"
	u := fmt.Sprintf("http://export.arxiv.org/api/query?%s", query)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/atom+xml")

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
		return nil, fmt.Errorf("API 返回错误状态 %d", resp.StatusCode)
	}

	var feed arxivFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("解析 XML 失败: %w", err)
	}

	articles := make([]domainCollection.CollectedArticle, 0, len(feed.Entries))
	for _, entry := range feed.Entries {
		publishedAt, err := time.Parse(time.RFC3339, entry.Published)
		if err != nil {
			publishedAt = time.Now()
		}

		summary := strings.TrimSpace(entry.Summary)
		if len(summary) > 500 {
			summary = summary[:500] + "..."
		}

		// Extract arxiv ID from URL
		arxivID := entry.ID
		if idx := strings.LastIndex(arxivID, "/"); idx >= 0 {
			arxivID = arxivID[idx+1:]
		}
		arxivID = strings.TrimSuffix(arxivID, ".xml")

		// Build abs page URL as canonical
		absURL := fmt.Sprintf("https://arxiv.org/abs/%s", arxivID)

		articles = append(articles, domainCollection.CollectedArticle{
			Title:       strings.TrimSpace(entry.Title),
			Summary:     summary,
			Source:      "arxiv",
			SourceName:  "arXiv",
			SourceID:    arxivID,
			URL:         absURL,
			ExternalID:  fmt.Sprintf("arxiv_%s", arxivID),
			PublishedAt: publishedAt,
		})
	}

	log.Printf("[arxiv] 采集到 %d 篇论文", len(articles))
	return articles, nil
}

type arxivFeed struct {
	XMLName xml.Name     `xml:"feed"`
	Entries []arxivEntry `xml:"entry"`
}

type arxivEntry struct {
	ID        string      `xml:"id"`
	Title     string      `xml:"title"`
	Summary   string      `xml:"summary"`
	Published string      `xml:"published"`
	Updated   string      `xml:"updated"`
	Links     []arxivLink `xml:"link"`
}

type arxivLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}
