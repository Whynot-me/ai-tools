package http

import (
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
	"github.com/gin-gonic/gin"
)

// Router 路由注册器
type Router struct {
	article   *handler.ArticleHandler
	project   *handler.ProjectHandler
	collect   *handler.CollectHandler
	health    *handler.HealthHandler
	brief     *handler.BriefHandler
	rateLimit gin.HandlerFunc
}

func NewRouter(
	article *handler.ArticleHandler,
	project *handler.ProjectHandler,
	collect *handler.CollectHandler,
	health *handler.HealthHandler,
	brief *handler.BriefHandler,
	rateLimit gin.HandlerFunc,
) *Router {
	return &Router{
		article:   article,
		project:   project,
		collect:   collect,
		health:    health,
		brief:     brief,
		rateLimit: rateLimit,
	}
}

// Setup 注册所有路由并返回 gin.Engine
func (r *Router) Setup() *gin.Engine {
	engine := gin.Default()

	// 全局中间件
	engine.Use(middleware.CORS())

	// 健康检查（无需 /api/v1 前缀，不受限流）
	engine.GET("/healthz", r.health.Healthz)
	engine.GET("/ready", r.health.Ready)

	// API v1 路由组
	v1 := engine.Group("/api/v1")
	{
		// 公开只读接口（统一挂载限流中间件）
		public := v1.Group("")
		public.Use(r.rateLimit)
		{
			news := public.Group("/news")
			{
				news.GET("", r.article.ListArticles)
				news.GET("/:id", r.article.GetArticle)
			}

			projects := public.Group("/projects")
			{
				projects.GET("", r.project.ListProjects)
				projects.GET("/:id", r.project.GetProject)
			}

			public.GET("/languages", r.project.ListLanguages)
			public.GET("/stats", r.collect.GetLatestStats)
			public.GET("/collect/status", r.collect.GetCollectionStatus)

			// 简报接口
			briefs := public.Group("/briefs")
			{
				briefs.GET("/today", r.brief.GetToday)
				briefs.GET("", r.brief.GetBrief) // ?date= 单条 OR ?page=&page_size= 列表
			}
		}

		// 管理接口（需鉴权，不受限流）
		admin := v1.Group("")
		admin.Use(middleware.AdminAuth())
		{
			admin.POST("/collect", r.collect.TriggerCollection)
			admin.POST("/briefs/regenerate", r.brief.Regenerate)
		}
	}

	return engine
}
