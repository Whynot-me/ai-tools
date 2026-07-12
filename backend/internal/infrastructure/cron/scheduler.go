package cron

import (
	"context"
	"log"

	"github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务适配器
type Scheduler struct {
	svc  *collection.CollectService
	cron *cron.Cron
}

// NewScheduler 创建定时任务调度器
func NewScheduler(svc *collection.CollectService) *Scheduler {
	return &Scheduler{
		svc:  svc,
		cron: cron.New(cron.WithSeconds()),
	}
}

// Start 启动定时任务，spec 为 cron 表达式
// 默认 "0 9 * * *" 表示每天 9:00（5 字段）
// 使用 WithSeconds 后需要 6 字段: "0 0 9 * * *"
func (s *Scheduler) Start(spec string) error {
	// 将 5 字段 spec 转为 6 字段（默认添加秒字段为 0）
	sixField := "0 " + spec

	_, err := s.cron.AddFunc(sixField, func() {
		log.Printf("[cron] 触发定时采集")
		_, err := s.svc.TriggerCollection(context.Background(), "scheduled")
		if err != nil {
			log.Printf("[cron] 定时采集触发失败: %v", err)
		}
	})
	if err != nil {
		return err
	}

	s.cron.Start()
	log.Printf("[cron] 定时任务已启动, spec=%s", spec)
	return nil
}

// Stop 停止定时任务
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Printf("[cron] 定时任务已停止")
}
