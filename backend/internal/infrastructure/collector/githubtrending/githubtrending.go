package githubtrending

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"golang.org/x/net/html"
)

type collector struct {
	timeout   time.Duration
	userAgent string
	client    *http.Client
}

func New(cfg *shared.Config) domainCollection.ProjectCollector {
	return &collector{
		timeout:   cfg.GitHubTimeout,
		userAgent: cfg.GitHubUserAgent,
		client:    &http.Client{Timeout: cfg.GitHubTimeout},
	}
}

func (c *collector) Name() string { return "github" }

func (c *collector) FetchProjects(ctx context.Context) ([]domainCollection.CollectedProject, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://github.com/trending?since=daily", nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	rawBytes := len(body)
	projects := c.parseHTML(string(body))

	log.Printf("[githubtrending] 原始响应 %d 字节，解析到 %d 个项目", rawBytes, len(projects))

	if len(projects) == 0 {
		log.Printf("[githubtrending] WARNING: 解析结果为 0 条，可能 HTML 结构已变更")
	}

	return projects, nil
}

func (c *collector) parseHTML(content string) []domainCollection.CollectedProject {
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		log.Printf("[githubtrending] HTML 解析失败: %v", err)
		return nil
	}

	var projects []domainCollection.CollectedProject
	var parseNode func(*html.Node)
	parseNode = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "article" {
			if p := c.parseArticleNode(n); p != nil {
				projects = append(projects, *p)
			}
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			parseNode(child)
		}
	}
	parseNode(doc)

	return projects
}

func (c *collector) parseArticleNode(article *html.Node) *domainCollection.CollectedProject {
	p := &domainCollection.CollectedProject{}

	// Walk children of article to find h2 (name), p (description), div.f6 (meta)
	for child := article.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode {
			continue
		}
		switch child.Data {
		case "h2":
			// <h2><a href="/owner/repo">text</a></h2>
			if link := findChild(child, "a"); link != nil {
				href := getAttr(link, "href")
				p.Name = strings.Trim(href, "/")
				p.URL = fmt.Sprintf("https://github.com/%s", p.Name)
			}
		case "p":
			if p.Description == "" {
				p.Description = extractText(child)
			}
		case "div":
			class := getAttr(child, "class")
			if strings.Contains(class, "f6") {
				parseMetaDiv(child, p)
			}
		}
	}

	if p.Name == "" {
		return nil
	}
	return p
}

func parseMetaDiv(div *html.Node, p *domainCollection.CollectedProject) {
	for child := div.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode {
			continue
		}

		// Language: <span><span class="repo-language-color">...</span> LanguageName</span>
		if child.Data == "span" && p.Language == "" {
			if langColor := findChildByClass(child, "span", "repo-language-color"); langColor != nil {
				p.Language = extractTextAfter(child)
			}
		}
			// Stars / forks: <a href="/owner/repo/stargazers">N</a>
			if child.Data == "a" {
				href := getAttr(child, "href")
				text := extractText(child)
				text = strings.TrimSpace(text)
				if strings.Contains(href, "/stargazers") {
					p.Stars = parseNumber(text)
				}
				if strings.Contains(href, "/forks") {
					p.Forks = parseNumber(text)
				}
			}

		// Stars today: <span>N stars today</span>
		if child.Data == "span" {
			text := extractText(child)
			text = strings.TrimSpace(text)
			if strings.Contains(text, "today") {
				p.StarsToday = parseNumber(text)
			}
		}
	}
}

func findChild(n *html.Node, tag string) *html.Node {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == tag {
			return child
		}
	}
	return nil
}

func findChildByClass(n *html.Node, tag, class string) *html.Node {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == tag {
			if attr := getAttr(child, "class"); strings.Contains(attr, class) {
				return child
			}
		}
	}
	return nil
}

func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data)
	}
	var parts []string
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if t := extractText(child); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func extractTextAfter(n *html.Node) string {
	for s := n.NextSibling; s != nil; s = s.NextSibling {
		if s.Type == html.TextNode {
			return strings.TrimSpace(s.Data)
		}
	}
	return ""
}

func parseNumber(s string) int {
	cleaned := strings.TrimSpace(s)
	// Remove suffixes like "stars", "forks", "today", ",", "+"
	fields := strings.Fields(cleaned)
	if len(fields) == 0 {
		return 0
	}
	cleaned = fields[0]
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, "+", "")

	multiplier := 1.0
	if strings.HasSuffix(cleaned, "k") || strings.HasSuffix(cleaned, "K") {
		multiplier = 1000
		cleaned = strings.TrimSuffix(strings.TrimSuffix(cleaned, "k"), "K")
	} else if strings.HasSuffix(cleaned, "m") || strings.HasSuffix(cleaned, "M") {
		multiplier = 1000000
		cleaned = strings.TrimSuffix(strings.TrimSuffix(cleaned, "m"), "M")
	}

	f, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return int(f * multiplier)
}
