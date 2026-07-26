package cron

import (
	"context"
	"log"
	"sync"
	"time"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	"github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务适配器
type Scheduler struct {
	collectSvc  *collection.CollectService
	briefSvc    *appBrief.BriefService
	cron        *cron.Cron
	location    *time.Location
	collectSpec string
	briefSpec   string
	mu          sync.Mutex
	running     bool
}

// NewScheduler 构造调度器。location 决定 cron 表达式的解释时区，并用于计算简报的"今天"。
// 传 nil 时回退到 UTC，与 D7 spec 的 TIMEZONE 语义保持一致。
func NewScheduler(collectSvc *collection.CollectService, briefSvc *appBrief.BriefService, location *time.Location) *Scheduler {
	if location == nil {
		location = time.UTC
	}
	return &Scheduler{
		collectSvc: collectSvc,
		briefSvc:   briefSvc,
		location:   location,
		cron:       cron.New(cron.WithSeconds(), cron.WithLocation(location)),
	}
}

// Start 启动定时任务
func (s *Scheduler) Start(collectSpec, briefSpec string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.collectSpec = collectSpec
	s.briefSpec = briefSpec

	// 采集 job
	collectSixField := "0 " + collectSpec
	if _, err := s.cron.AddFunc(collectSixField, func() {
		log.Printf("[cron] 触发定时采集")
		_, err := s.collectSvc.TriggerCollection(context.Background(), "scheduled")
		if err != nil {
			log.Printf("[cron] 定时采集触发失败: %v", err)
		}
	}); err != nil {
		return err
	}

	// 简报 job（如果 briefSvc 不为空）
	if s.briefSvc != nil && briefSpec != "" {
		briefSixField := "0 " + briefSpec
		if _, err := s.cron.AddFunc(briefSixField, func() {
			today := time.Now().In(s.location).Format("2006-01-02")
			log.Printf("[cron] 触发定时简报生成 date=%s", today)
			if _, err := s.briefSvc.GenerateDaily(context.Background(), today, false); err != nil {
				log.Printf("[cron] 定时简报生成失败: %v", err)
			}
		}); err != nil {
			return err
		}
	}

	s.cron.Start()
	s.running = true
	log.Printf("[cron] 定时任务已启动, collect=%s, brief=%s", collectSpec, briefSpec)
	return nil
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
	log.Printf("[cron] 定时任务已停止")
}

func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}
