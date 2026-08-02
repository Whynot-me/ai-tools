package bootstrap

import (
	"fmt"
	"log"
	"time"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	appCollection "github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/arxiv"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/githubtrending"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/hackernews"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/newsapi"
	cronpkg "github.com/Whynot-me/ai-tools/backend/internal/infrastructure/cron"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/llm"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/persistence/postgres"
	httppkg "github.com/Whynot-me/ai-tools/backend/internal/interfaces/http"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// App 应用根容器
type App struct {
	DB        *gorm.DB
	Cfg       *shared.Config
	Engine    *gin.Engine
	Scheduler *cronpkg.Scheduler
}

// Initialize 组装所有依赖
func Initialize(cfg *shared.Config) (*App, error) {
	// 1. 数据库连接
	db, err := postgres.NewDB(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	// 2. 自动迁移
	if err := postgres.AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 3. 仓储层
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Printf("[bootstrap] 无法加载时区 %q，回退到 UTC: %v", cfg.Timezone, err)
		loc = time.UTC
	}
	articleRepo := postgres.NewArticleRepo(db, loc)
	projectRepo := postgres.NewProjectRepo(db, loc)
	runRepo := postgres.NewRunRepo(db)
	txMgr := postgres.NewTransactionManager(db)

	// 4. 采集器
	var articleCollectors []domainCollection.ArticleCollector
	var projectCollectors []domainCollection.ProjectCollector
	var disabledSrcs []string

	articleCollectors = append(articleCollectors, arxiv.New(cfg))

	if cfg.NewsAPIKey != "" {
		articleCollectors = append(articleCollectors, newsapi.New(cfg))
	} else {
		disabledSrcs = append(disabledSrcs, "newsapi")
	}

	articleCollectors = append(articleCollectors, hackernews.New(cfg))
	projectCollectors = append(projectCollectors, githubtrending.New(cfg))

	// 5. 应用服务
	articleSvc := appContent.NewArticleService(articleRepo)
	projectSvc := appContent.NewProjectService(projectRepo)
	collectSvc := appCollection.NewCollectService(
		articleCollectors,
		projectCollectors,
		articleRepo,
		projectRepo,
		runRepo,
		txMgr,
		disabledSrcs,
		cfg.DataRetentionDays,
		loc,
	)

	// 6. HTTP 处理器
	articleHandler := handler.NewArticleHandler(articleSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	collectHandler := handler.NewCollectHandler(collectSvc)

	// 6b. 简报（依赖 LLM）
	briefRepo := postgres.NewBriefRepo(db, loc)

	var briefSvc *appBrief.BriefService
	var briefHandler *handler.BriefHandler
	briefEnabled := false
	if cfg.LLMAPIKey != "" {
		llmClient := llm.NewOpenAIClient(
			cfg.LLMBaseURL,
			cfg.LLMAPIKey,
			cfg.LLMModel,
			cfg.LLMProvider,
			cfg.LLMTimeout,
		)
		gen := llm.NewBriefGenerator(llmClient)
		briefSvc = appBrief.NewBriefService(articleRepo, projectRepo, briefRepo, gen)
		briefEnabled = true
	}
	briefHandler = handler.NewBriefHandler(briefSvc, loc)

	healthHandler := handler.NewHealthHandler(db, briefEnabled)

	// 7. 路由（RateLimit 在 RATE_LIMIT_RATE 未配置时返回 no-op，可无条件挂载）
	rateLimitMW := middleware.RateLimit(cfg)
	router := httppkg.NewRouter(articleHandler, projectHandler, collectHandler, healthHandler, briefHandler, rateLimitMW)
	engine := router.Setup()

	// 8. 定时任务（简报服务可能为 nil，调度器内部会跳过）
	scheduler := cronpkg.NewScheduler(collectSvc, briefSvc, loc)
	if err := scheduler.Start(cfg.CollectCronSpec, cfg.BriefCronSpec); err != nil {
		return nil, fmt.Errorf("启动定时任务失败: %w", err)
	}

	log.Printf("[bootstrap] 应用初始化完成, listen=%s, collect=%s, brief=%s", cfg.ListenAddr, cfg.CollectCronSpec, cfg.BriefCronSpec)
	return &App{
		DB:        db,
		Cfg:       cfg,
		Engine:    engine,
		Scheduler: scheduler,
	}, nil
}
