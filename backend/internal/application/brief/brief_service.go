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

	// 读取 4 类 top 10。任一类查询出错都视为整体失败：宁可让本次生成失败并可重试，
	// 也不能用残缺数据生成一份 succeeded 简报落库——那会让后续定时任务永久跳过（succeeded 不重试）。
	var articles []*domainContent.Article
	for _, source := range []string{"newsapi", "hackernews", "arxiv"} {
		items, err := s.articleRepo.ListByDate(ctx, source, date, 10)
		if err != nil {
			return s.persistFailure(ctx, date, fmt.Errorf("读取文章失败 source=%s: %w", source, err))
		}
		articles = append(articles, items...)
	}

	projects, err := s.projectRepo.ListByDate(ctx, date, 10)
	if err != nil {
		return s.persistFailure(ctx, date, fmt.Errorf("读取项目失败: %w", err))
	}

	// 检查是否全空：4 类都是零结果（且无查询错误）才算"无数据可跳过"，
	// 与上面的"部分查询失败"严格区分。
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
		return brief, fmt.Errorf("LLM 生成失败（已经过 %d 次尝试）: %w", maxRetries+1, lastErr)
	}

	return brief, nil
}

// persistFailure 将失败原因持久化为 failed 状态的简报并回传原始错误。
// failed 状态可被后续定时任务/重生成覆盖重试，因此不会造成永久跳过。
func (s *BriefService) persistFailure(ctx context.Context, date string, cause error) (*domainBrief.Brief, error) {
	now := time.Now()
	brief := &domainBrief.Brief{
		Date:         date,
		Status:       domainBrief.BriefStatusFailed,
		ErrorMessage: cause.Error(),
		GeneratedAt:  &now,
	}
	if err := s.briefRepo.Upsert(ctx, brief); err != nil {
		return nil, fmt.Errorf("写入失败状态失败: %w (原始错误: %v)", err, cause)
	}
	return brief, cause
}

// HasDataForDate 判断指定日期是否存在可用于生成简报的采集数据（文章或项目）。
// 用于在接单前快速校验，避免"先返回 202、后台再发现无数据"的语义割裂。
func (s *BriefService) HasDataForDate(ctx context.Context, date string) (bool, error) {
	for _, source := range []string{"newsapi", "hackernews", "arxiv"} {
		items, err := s.articleRepo.ListByDate(ctx, source, date, 1)
		if err != nil {
			return false, fmt.Errorf("检查文章数据失败 source=%s: %w", source, err)
		}
		if len(items) > 0 {
			return true, nil
		}
	}
	projects, err := s.projectRepo.ListByDate(ctx, date, 1)
	if err != nil {
		return false, fmt.Errorf("检查项目数据失败: %w", err)
	}
	return len(projects) > 0, nil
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

	// 接单前校验当天是否有采集数据：无数据立即返回，调用方映射为 400/1001，
	// 而不是先返回 202 再让后台 goroutine 静默失败。
	hasData, err := s.HasDataForDate(ctx, date)
	if err != nil {
		return nil, err
	}
	if !hasData {
		return nil, domainBrief.ErrNoDataForDate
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

// categoryOrder 定义 prompt 中类别的固定顺序，避免 map 迭代随机导致输出不稳定
var categoryOrder = []struct {
	Name   string
	Source string
}{
	{"行业动态", "newsapi"},
	{"社区热议", "hackernews"},
	{"论文速递", "arxiv"},
}

// emoji 映射
var categoryEmoji = map[string]string{
	"行业动态": "💼",
	"社区热议": "🗣",
	"论文速递": "📄",
	"项目亮点": "⭐",
}

// buildPrompt 构建 LLM prompt
func buildPrompt(articles []*domainContent.Article, projects []*domainContent.Project) string {
	var b strings.Builder
	b.WriteString("以下是一组英文简报条目。请为每条内容撰写一句中文摘要，按以下要求生成中文简报：\n")
	b.WriteString("1. 每条内容撰写一句简洁的中文摘要（约15-30字），概括核心要点\n")
	b.WriteString("2. 每条条目格式为：序号. [标题](url): 中文摘要\n")
	b.WriteString("3. 不要合并或删除任何条目\n")
	b.WriteString("4. 每个分类使用 `## <emoji> <分类名>` 格式的标题\n")
	b.WriteString("5. emoji 映射：行业动态=💼，社区热议=🗣，论文速递=📄，项目亮点=⭐\n")
	b.WriteString("6. 末尾用 `---` 分隔后添加一行：今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条\n")
	b.WriteString("7. 项目亮点条目去掉 (⭐N, 今日+M) 后缀，只保留 [标题](链接): 摘要 格式\n")
	b.WriteString("8. 总字数保持 500-800 字\n\n")

	// 按固定顺序遍历类别，避免 map 迭代随机化
	for _, cat := range categoryOrder {
		items := filterArticlesBySource(articles, cat.Source)
		if len(items) == 0 {
			continue
		}
		emoji := categoryEmoji[cat.Name]
		b.WriteString(fmt.Sprintf("## %s %s\n", emoji, cat.Name))
		i := 0
			for _, item := range items {
			i++
			b.WriteString(fmt.Sprintf("%d. [%s](%s)\n", i, item.Title, item.URL))
			}
		b.WriteString("\n")
	}

	if len(projects) > 0 {
		b.WriteString("## ⭐ 项目亮点\n")
		i := 0
		for _, p := range projects {
			desc := p.Description
			if len([]rune(desc)) > 150 {
				desc = string([]rune(desc)[:150]) + "..."
			}
			i++
			b.WriteString(fmt.Sprintf("%d. [%s](%s): %s\n", i, p.Name, p.URL, desc))
		}
		b.WriteString("\n")
	}

	b.WriteString("请严格按上述格式生成中文简报，每条内容撰写一句简洁的中文摘要，每个分类使用对应的 emoji 标题。")
	return b.String()
}

// filterArticlesBySource 按 source 过滤文章，保持原始顺序
func filterArticlesBySource(articles []*domainContent.Article, source string) []*domainContent.Article {
	var out []*domainContent.Article
	for _, a := range articles {
		if a.Source == source {
			out = append(out, a)
		}
	}
	return out
}
