package http

import (
	"github.com/gin-gonic/gin"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
)

// Router 路由注册器
type Router struct {
	article *handler.ArticleHandler
	project *handler.ProjectHandler
	collect *handler.CollectHandler
	health  *handler.HealthHandler
}

func NewRouter(
	article *handler.ArticleHandler,
	project *handler.ProjectHandler,
	collect *handler.CollectHandler,
	health *handler.HealthHandler,
) *Router {
	return &Router{
		article: article,
		project: project,
		collect: collect,
		health:  health,
	}
}

// Setup 注册所有路由并返回 gin.Engine
func (r *Router) Setup() *gin.Engine {
	engine := gin.Default()

	// 全局中间件
	engine.Use(middleware.CORS())

	// 健康检查（无需 /api/v1 前缀）
	engine.GET("/healthz", r.health.Healthz)
	engine.GET("/ready", r.health.Ready)

	// API v1 路由组
	v1 := engine.Group("/api/v1")
	{
		// 公开接口
		news := v1.Group("/news")
		{
			news.GET("", r.article.ListArticles)
			news.GET("/:id", r.article.GetArticle)
		}

		projects := v1.Group("/projects")
		{
			projects.GET("", r.project.ListProjects)
			projects.GET("/:id", r.project.GetProject)
		}

		v1.GET("/languages", r.project.ListLanguages)
		v1.GET("/stats", r.collect.GetLatestStats)
		v1.GET("/collect/status", r.collect.GetCollectionStatus)

		// 管理接口（需鉴权）
		admin := v1.Group("")
		admin.Use(middleware.AdminAuth())
		{
			admin.POST("/collect", r.collect.TriggerCollection)
		}
	}

	return engine
}
