package collection

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

// CollectService 采集应用服务
type CollectService struct {
	running           int32
	articleCollectors []domainCollection.ArticleCollector
	projectCollectors []domainCollection.ProjectCollector
	articleRepo       domainContent.ArticleRepository
	projectRepo       domainContent.ProjectRepository
	runRepo           domainCollection.RunRepository
	txMgr             domainCollection.TransactionManager
	disabledSrcs      []string
	retentionDays     int
	location          *time.Location
}

func NewCollectService(
	articleCollectors []domainCollection.ArticleCollector,
	projectCollectors []domainCollection.ProjectCollector,
	articleRepo domainContent.ArticleRepository,
	projectRepo domainContent.ProjectRepository,
	runRepo domainCollection.RunRepository,
	txMgr domainCollection.TransactionManager,
	disabledSources []string,
	retentionDays int,
	location *time.Location,
) *CollectService {
	if location == nil {
		location = time.UTC
	}
	return &CollectService{
		articleCollectors: articleCollectors,
		projectCollectors: projectCollectors,
		articleRepo:       articleRepo,
		projectRepo:       projectRepo,
		runRepo:           runRepo,
		txMgr:             txMgr,
		disabledSrcs:      disabledSources,
		retentionDays:     retentionDays,
		location:          location,
	}
}

// TriggerCollection 触发采集，返回 runID
func (s *CollectService) TriggerCollection(ctx context.Context, triggerType string) (int64, error) {
	if !atomic.CompareAndSwapInt32(&s.running, 0, 1) {
		return 0, domainCollection.ErrCollectionInProgress
	}

	now := time.Now()
	run := &domainCollection.CollectionRun{
		TriggerType: triggerType,
		Status:      "running",
		StartedAt:   now,
	}
	if err := s.runRepo.CreateRun(ctx, run); err != nil {
		atomic.StoreInt32(&s.running, 0)
		return 0, err
	}

	go s.runCollection(run.ID)

	return run.ID, nil
}

// collectorResult 单个采集器的执行结果
type collectorResult struct {
	source  string
	status  string // ok / failed / skipped
	count   int
	errMsg  string
	skipped bool // key not configured
}

// runCollection 后台执行采集（持锁运行）
func (s *CollectService) runCollection(runID int64) {
	defer atomic.StoreInt32(&s.running, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	start := time.Now()

	total := len(s.articleCollectors) + len(s.projectCollectors)
	ch := make(chan collectorResult, total)

	// 并行启动所有采集器
	for _, ac := range s.articleCollectors {
		ac := ac
		go func() {
			ch <- s.runArticleCollector(ctx, runID, ac)
		}()
	}
	for _, pc := range s.projectCollectors {
		pc := pc
		go func() {
			ch <- s.runProjectCollector(ctx, runID, pc)
		}()
	}

	// 收集结果
	var failedCount, skipCount int
	for i := 0; i < total; i++ {
		res := <-ch
		if res.skipped {
			skipCount++
		} else if res.status == "failed" {
			failedCount++
		}
	}

	// 计算总体状态
	successCount := total - failedCount - skipCount
	status := "completed"
	if successCount == 0 && failedCount > 0 {
		status = "failed"
	} else if failedCount > 0 {
		status = "partial"
	}

	durationMs := int(time.Since(start).Milliseconds())
	now := time.Now()
	run := &domainCollection.CollectionRun{
		ID:         runID,
		Status:     status,
		FinishedAt: &now,
		DurationMs: &durationMs,
	}
	if err := s.runRepo.UpdateRun(ctx, run); err != nil {
		log.Printf("[collect] 更新采集运行状态失败: %v", err)
	}

	log.Printf("[collect] 采集完成 run_id=%d status=%s duration=%dms success=%d failed=%d skipped=%d",
		runID, status, durationMs, successCount, failedCount, skipCount)

	// 清理过期历史数据
	s.RunCleanup(ctx)

}

// runArticleCollector 运行单个文章采集器
func (s *CollectService) runArticleCollector(ctx context.Context, runID int64, ac domainCollection.ArticleCollector) collectorResult {
	name := ac.Name()
	log.Printf("[collect] 开始采集 source=%s", name)

	collected, err := ac.FetchArticles(ctx)
	if err != nil {
		if errors.Is(err, domainCollection.ErrCollectorKeyNotSet) {
			log.Printf("[collect] 采集器 Key 未配置 source=%s", name)
			return collectorResult{source: name, status: "skipped", skipped: true}
		}
		log.Printf("[collect] 采集失败 source=%s err=%v", name, err)
		return s.saveSourceResult(ctx, runID, name, "failed", 0, err.Error())
	}

	log.Printf("[collect] 采集成功 source=%s count=%d", name, len(collected))

	// 转换为领域实体
	articles := make([]*domainContent.Article, len(collected))
	for i, ca := range collected {
		articles[i] = &domainContent.Article{
			Title:       ca.Title,
			Summary:     ca.Summary,
			Source:      ca.Source,
			SourceName:  ca.SourceName,
			SourceID:    ca.SourceID,
			URL:         ca.URL,
			ExternalID:  ca.ExternalID,
			PublishedAt: ca.PublishedAt,
		}
	}

	// 在独立事务中写入
	if err := s.txMgr.Execute(ctx, func(txCtx context.Context) error {
		if err := s.articleRepo.BatchUpsert(txCtx, articles); err != nil {
			return err
		}
		sr := &domainCollection.SourceResult{
			RunID:     runID,
			Source:    name,
			Status:    "ok",
			ItemCount: len(collected),
		}
		return s.runRepo.AddSourceResult(txCtx, sr)
	}); err != nil {
		log.Printf("[collect] 写入数据库失败 source=%s err=%v", name, err)
		return s.saveSourceResult(ctx, runID, name, "failed", len(collected), err.Error())
	}

	return collectorResult{source: name, status: "ok", count: len(collected)}
}

// runProjectCollector 运行单个项目采集器
func (s *CollectService) runProjectCollector(ctx context.Context, runID int64, pc domainCollection.ProjectCollector) collectorResult {
	name := pc.Name()
	log.Printf("[collect] 开始采集 source=%s", name)

	collected, err := pc.FetchProjects(ctx)
	if err != nil {
		if errors.Is(err, domainCollection.ErrCollectorKeyNotSet) {
			log.Printf("[collect] 采集器 Key 未配置 source=%s", name)
			return collectorResult{source: name, status: "skipped", skipped: true}
		}
		log.Printf("[collect] 采集失败 source=%s err=%v", name, err)
		return s.saveSourceResult(ctx, runID, name, "failed", 0, err.Error())
	}

	log.Printf("[collect] 采集成功 source=%s count=%d", name, len(collected))

	// 以应用时区的当天零点作为采集日期，避免依赖容器本地时区 / UTC。
	nowLoc := time.Now().In(s.location)
	today := time.Date(nowLoc.Year(), nowLoc.Month(), nowLoc.Day(), 0, 0, 0, 0, s.location)
	projects := make([]*domainContent.Project, len(collected))
	for i, cp := range collected {
		projects[i] = &domainContent.Project{
			Name:        cp.Name,
			Description: cp.Description,
			URL:         cp.URL,
			Language:    cp.Language,
			Stars:       cp.Stars,
			StarsToday:  cp.StarsToday,
			Forks:       cp.Forks,
			Topics:      cp.Topics,
			CollectedAt: today,
		}
	}

	if err := s.txMgr.Execute(ctx, func(txCtx context.Context) error {
		if err := s.projectRepo.BatchUpsert(txCtx, projects); err != nil {
			return err
		}
		sr := &domainCollection.SourceResult{
			RunID:     runID,
			Source:    name,
			Status:    "ok",
			ItemCount: len(collected),
		}
		return s.runRepo.AddSourceResult(txCtx, sr)
	}); err != nil {
		log.Printf("[collect] 写入数据库失败 source=%s err=%v", name, err)
		return s.saveSourceResult(ctx, runID, name, "failed", len(collected), err.Error())
	}

	return collectorResult{source: name, status: "ok", count: len(collected)}
}

// saveSourceResult 记录源采集结果（失败/跳过时直接写入，不参与事务）
func (s *CollectService) saveSourceResult(ctx context.Context, runID int64, source, status string, itemCount int, errMsg string) collectorResult {
	sr := &domainCollection.SourceResult{
		RunID:        runID,
		Source:       source,
		Status:       status,
		ItemCount:    itemCount,
		ErrorMessage: errMsg,
	}
	if err := s.runRepo.AddSourceResult(ctx, sr); err != nil {
		log.Printf("[collect] 记录源采集结果失败 source=%s err=%v", source, err)
	}
	return collectorResult{source: source, status: status}
}

// GetCollectionStatus 查询采集运行状态
func (s *CollectService) GetCollectionStatus(ctx context.Context, runID int64) (*CollectionStatus, error) {
	run, err := s.runRepo.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, nil
	}

	sources, err := s.runRepo.GetLatestSourceResults(ctx, runID)
	if err != nil {
		return nil, err
	}

	sourceStatuses := make([]SourceStatus, len(sources))
	for i, sr := range sources {
		sourceStatuses[i] = SourceStatus{
			Source:       sr.Source,
			Status:       sr.Status,
			ItemCount:    sr.ItemCount,
			ErrorMessage: sr.ErrorMessage,
		}
	}

	return &CollectionStatus{
		RunID:       run.ID,
		Status:      run.Status,
		TriggerType: run.TriggerType,
		StartedAt:   run.StartedAt,
		DurationMs:  run.DurationMs,
		Sources:     sourceStatuses,
	}, nil
}

// GetLatestStats 获取概览统计
func (s *CollectService) GetLatestStats(ctx context.Context) (*Stats, error) {
	totalNews, err := s.articleRepo.CountAll(ctx)
	if err != nil {
		return nil, err
	}
	totalProjects, err := s.projectRepo.CountAll(ctx)
	if err != nil {
		return nil, err
	}
	todayNews, err := s.articleRepo.CountPublishedToday(ctx)
	if err != nil {
		return nil, err
	}
	todayProjects, err := s.projectRepo.CountCollectedToday(ctx)
	if err != nil {
		return nil, err
	}

	stats := &Stats{
		TodayNewsCount:     int(todayNews),
		TodayProjectsCount: int(todayProjects),
		TotalNewsCount:     totalNews,
		TotalProjectsCount: totalProjects,
		DisabledSources:    s.disabledSources(),
	}

	// 获取最近一次采集信息
	latestRun, err := s.runRepo.GetLatestRun(ctx)
	if err != nil {
		return nil, err
	}
	if latestRun != nil {
		stats.LastCollectTime = latestRun.FinishedAt
		if stats.LastCollectTime == nil {
			stats.LastCollectTime = &latestRun.StartedAt
		}
		stats.LastCollectStatus = latestRun.Status
		runID := latestRun.ID
		stats.LastCollectRunID = &runID

		// 获取失败源列表
		sources, err := s.runRepo.GetLatestSourceResults(ctx, latestRun.ID)
		if err != nil {
			return nil, err
		}
		for _, sr := range sources {
			if sr.Status == "failed" {
				stats.FailedSources = append(stats.FailedSources, sr.Source)
			}
		}
	}

	return stats, nil
}

// disabledSources 获取因配置缺失而禁用的采集器列表
func (s *CollectService) disabledSources() []string {
	return s.disabledSrcs
}

// RunCleanup 清理超过保留天数的历史数据
func (s *CollectService) RunCleanup(ctx context.Context) {
	if s.retentionDays <= 0 {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -s.retentionDays)
	log.Printf("[collect] 开始清理 %d 天前的历史数据, cutoff=%s", s.retentionDays, cutoff.Format("2006-01-02"))

	if err := s.articleRepo.DeleteOlderThan(ctx, cutoff); err != nil {
		log.Printf("[collect] 清理文章失败: %v", err)
	}
	if err := s.projectRepo.DeleteOlderThan(ctx, cutoff); err != nil {
		log.Printf("[collect] 清理项目失败: %v", err)
	}
	if err := s.runRepo.DeleteOlderThan(ctx, cutoff); err != nil {
		log.Printf("[collect] 清理采集记录失败: %v", err)
	}
	log.Printf("[collect] 历史数据清理完成")
}
