package brief

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

const (
	maxRetries  = 3
	orphanLimit = 10 * time.Minute
)

// defaultRetryDelays LLM 重试指数退避间隔（重试 3 次）
var defaultRetryDelays = []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}

// BriefService 简报应用服务
type BriefService struct {
	articleRepo domainContent.ArticleRepository
	projectRepo domainContent.ProjectRepository
	briefRepo   domainBrief.BriefRepository
	generator   domainBrief.BriefGenerator
	generating  int32
	retryDelays []time.Duration // 可注入以便测试；生产默认 5s/15s/45s
}

func NewBriefService(
	articleRepo domainContent.ArticleRepository,
	projectRepo domainContent.ProjectRepository,
	briefRepo domainBrief.BriefRepository,
	generator domainBrief.BriefGenerator,
) *BriefService {
	return &BriefService{
		articleRepo: articleRepo,
		projectRepo: projectRepo,
		briefRepo:   briefRepo,
		generator:   generator,
		retryDelays: defaultRetryDelays,
	}
}

// GenerateDaily 生成指定日期的简报
// isManual: true=手动重生成, false=定时任务
func (s *BriefService) GenerateDaily(ctx context.Context, date string, isManual bool) (*domainBrief.Brief, error) {
	if !atomic.CompareAndSwapInt32(&s.generating, 0, 1) {
		return nil, domainBrief.ErrBriefInProgress
	}
	defer atomic.StoreInt32(&s.generating, 0)
	return s.runGeneration(ctx, date, isManual)
}

// runGeneration 核心生成逻辑（已持有锁），被 GenerateDaily 和 Regenerate 复用
func (s *BriefService) runGeneration(ctx context.Context, date string, isManual bool) (*domainBrief.Brief, error) {
	// 定时任务跳过检查（手动重生成忽略此检查，无条件覆盖）
	if !isManual {
		existing, err := s.briefRepo.FindByDate(ctx, date)
		if err != nil {
			return nil, fmt.Errorf("检查简报状态失败: %w", err)
		}
		if existing != nil {
			switch existing.Status {
			case domainBrief.BriefStatusSucceeded:
				return existing, nil // 已成功，跳过
			case domainBrief.BriefStatusGenerating:
				if time.Since(existing.UpdatedAt) <= orphanLimit {
					return nil, domainBrief.ErrBriefInProgress // 正在生成
				}
				// >10min 视为孤儿，允许覆盖
			case domainBrief.BriefStatusFailed:
				// 允许覆盖重试
			}
		}
	}

	// 读取 4 类 top 10
	var articles []*domainContent.Article
	for _, source := range []string{"newsapi", "hackernews", "arxiv"} {
		items, err := s.articleRepo.ListByDate(ctx, source, date, 10)
		if err != nil {
			log.Printf("[brief] 读取文章失败 source=%s: %v", source, err)
			continue
		}
		articles = append(articles, items...)
	}

	projects, err := s.projectRepo.ListByDate(ctx, date, 10)
	if err != nil {
		log.Printf("[brief] 读取项目失败: %v", err)
		projects = nil
	}

	// 检查是否全空
	if len(articles) == 0 && len(projects) == 0 {
		return nil, domainBrief.ErrNoDataForDate
	}

	// 构建 prompt
	prompt := buildPrompt(articles, projects)

	// 写入 generating 状态
	brief := &domainBrief.Brief{
		Date:   date,
		Status: domainBrief.BriefStatusGenerating,
	}
	if err := s.briefRepo.Upsert(ctx, brief); err != nil {
		return nil, fmt.Errorf("写入简报初始状态失败: %w", err)
	}

	// 调用 LLM，重试 3 次
	var content, provider string
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		content, provider, lastErr = s.generator.Generate(ctx, prompt)
		if lastErr == nil {
			break
		}
		log.Printf("[brief] LLM 调用失败 attempt=%d/%d: %v", attempt+1, maxRetries+1, lastErr)
		if attempt < maxRetries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(s.retryDelays[attempt]):
			}
		}
	}

	now := time.Now()
	if lastErr == nil {
		brief.Status = domainBrief.BriefStatusSucceeded
		brief.Content = content
		brief.LLMProvider = provider
		brief.GeneratedAt = &now
	} else {
		brief.Status = domainBrief.BriefStatusFailed
		brief.ErrorMessage = lastErr.Error()
		brief.GeneratedAt = &now
	}

	if err := s.briefRepo.UpdateStatus(ctx, brief); err != nil {
		return nil, fmt.Errorf("更新简报状态失败: %w", err)
	}

	// LLM 全部重试失败：已持久化 failed 状态，同时向调用方返回错误
	if lastErr != nil {
		return brief, fmt.Errorf("LLM 生成失败（已重试 %d 次）: %w", maxRetries+1, lastErr)
	}

	return brief, nil
}

// Regenerate 手动重生成简报（异步）
// 返回当前状态，后台 goroutine 执行实际生成
func (s *BriefService) Regenerate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	existing, err := s.briefRepo.FindByDate(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("查询简报失败: %w", err)
	}
	if existing != nil && existing.Status == domainBrief.BriefStatusGenerating {
		if time.Since(existing.UpdatedAt) <= orphanLimit {
			return nil, domainBrief.ErrBriefInProgress
		}
	}

	if !atomic.CompareAndSwapInt32(&s.generating, 0, 1) {
		return nil, domainBrief.ErrBriefInProgress
	}

	go func() {
		defer atomic.StoreInt32(&s.generating, 0)
		if _, err := s.runGeneration(context.Background(), date, true); err != nil {
			log.Printf("[brief] regenerate failed date=%s: %v", date, err)
		}
	}()

	return &domainBrief.Brief{Date: date, Status: domainBrief.BriefStatusGenerating}, nil
}

// GetToday 获取当天简报
func (s *BriefService) GetToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return s.briefRepo.FindToday(ctx, today)
}

// GetByDate 获取指定日期简报
func (s *BriefService) GetByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	return s.briefRepo.FindByDate(ctx, date)
}

// List 获取简报历史列表
func (s *BriefService) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	return s.briefRepo.List(ctx, page, pageSize)
}

// buildPrompt 构建 LLM prompt
func buildPrompt(articles []*domainContent.Article, projects []*domainContent.Project) string {
	var b strings.Builder
	b.WriteString("请根据以下今日收集的 AI 相关内容，生成一份中文分类简报。\n")
	b.WriteString("要求：按类别分类，语言为中文，总字数 500-800 字。\n")
	b.WriteString("简报开头点明\"今日精选\"，结尾建议补充\"以上为今日精选\"。\n\n")

	// 按类别分组
	categories := map[string][]*domainContent.Article{
		"行业动态": {},
		"社区热议": {},
		"论文速递": {},
	}
	for _, a := range articles {
		switch a.Source {
		case "newsapi":
			categories["行业动态"] = append(categories["行业动态"], a)
		case "hackernews":
			categories["社区热议"] = append(categories["社区热议"], a)
		case "arxiv":
			categories["论文速递"] = append(categories["论文速递"], a)
		}
	}

	for cat, items := range categories {
		if len(items) == 0 {
			continue
		}
		b.WriteString(fmt.Sprintf("## %s\n", cat))
		for _, item := range items {
			summary := item.Summary
			if len([]rune(summary)) > 150 {
				summary = string([]rune(summary)[:150]) + "..."
			}
			b.WriteString(fmt.Sprintf("- %s: %s\n", item.Title, summary))
		}
		b.WriteString("\n")
	}

	if len(projects) > 0 {
		b.WriteString("## 项目亮点\n")
		for _, p := range projects {
			desc := p.Description
			if len([]rune(desc)) > 150 {
				desc = string([]rune(desc)[:150]) + "..."
			}
			b.WriteString(fmt.Sprintf("- %s (⭐%d, 今日+%d): %s\n", p.Name, p.Stars, p.StarsToday, desc))
		}
		b.WriteString("\n")
	}

	b.WriteString("请输出纯净的 Markdown 格式，每类用 ## 标题分隔。")
	return b.String()
}
