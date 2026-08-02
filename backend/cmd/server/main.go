package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Whynot-me/ai-tools/backend/internal/bootstrap"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Println("[main] AI News + GitHub Projects 后端服务启动中...")

	// 1. 加载配置
	cfg := loadConfig()

	// 2. 初始化应用
	app, err := bootstrap.Initialize(cfg)
	if err != nil {
		log.Fatalf("[main] 应用初始化失败: %v", err)
	}

	// 3. 启动 HTTP 服务
	srv := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: app.Engine,
	}

	go func() {
		log.Printf("[main] HTTP 服务已启动, 监听 %s", cfg.ListenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[main] HTTP 服务启动失败: %v", err)
		}
	}()

	// 4. 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[main] 正在关闭服务...")

	// 停止定时任务
	app.Scheduler.Stop()

	// 关闭 HTTP 服务
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[main] HTTP 服务关闭失败: %v", err)
	}

	log.Println("[main] 服务已安全关闭")
}

// loadConfig 从环境变量加载配置
func loadConfig() *shared.Config {
	cfg := shared.DefaultConfig()

	if v := os.Getenv("DSN"); v != "" {
		cfg.DSN = v
	}
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("COLLECT_CRON_SPEC"); v != "" {
		cfg.CollectCronSpec = v
	} else if v := os.Getenv("CRON_SPEC"); v != "" {
		cfg.CollectCronSpec = v // 向后兼容：旧部署只设 CRON_SPEC 也能工作
	}
	if v := os.Getenv("BRIEF_CRON_SPEC"); v != "" {
		cfg.BriefCronSpec = v
	}
	if v := os.Getenv("ADMIN_TOKEN"); v != "" {
		cfg.AdminToken = v
	}
	if v := os.Getenv("TIMEZONE"); v != "" {
		cfg.Timezone = v
	}
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		cfg.LLMAPIKey = v
	}
	if v := os.Getenv("LLM_BASE_URL"); v != "" {
		cfg.LLMBaseURL = v
	}
	if v := os.Getenv("LLM_MODEL"); v != "" {
		cfg.LLMModel = v
	}
	if v := os.Getenv("LLM_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.LLMTimeout = d
		}
	}
	if v := os.Getenv("NEWSAPI_KEY"); v != "" {
		cfg.NewsAPIKey = v
	}
	if v := os.Getenv("DATA_RETENTION_DAYS"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d >= 0 {
			cfg.DataRetentionDays = d
		}
	}
	if v := os.Getenv("RATE_LIMIT_RATE"); v != "" {
		if r, err := strconv.ParseFloat(v, 64); err == nil && r > 0 {
			cfg.RateLimitRate = r
		}
		// 解析失败或 r <= 0 时保持 0（限流关闭）
	}
	if v := os.Getenv("RATE_LIMIT_BURST"); v != "" {
		if b, err := strconv.Atoi(v); err == nil && b > 0 {
			cfg.RateLimitBurst = b
		}
		// 解析失败或 b <= 0 时保持 0（中间件构造时回退默认桶容量）
	}

	return cfg
}
