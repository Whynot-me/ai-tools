package handler

import (
	"net/http"
	"strconv"

	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// ArticleHandler 文章 HTTP 处理器
type ArticleHandler struct {
	svc *appContent.ArticleService
}

func NewArticleHandler(svc *appContent.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

// ListArticles GET /api/v1/news
func (h *ArticleHandler) ListArticles(c *gin.Context) {
	page, pageSize := parsePagination(c)
	source := c.Query("source")

	articles, total, err := h.svc.ListArticles(c.Request.Context(), page, pageSize, source)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询文章列表失败"))
		return
	}

	c.JSON(http.StatusOK, shared.NewPaginated(articles, total, page, pageSize))
}

// GetArticle GET /api/v1/news/:id
func (h *ArticleHandler) GetArticle(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, shared.NewError(shared.CodeBadRequest, "无效的文章 ID"))
		return
	}

	article, err := h.svc.GetArticle(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询文章详情失败"))
		return
	}
	if article == nil {
		c.JSON(http.StatusNotFound, shared.NewError(shared.CodeNotFound, "文章不存在"))
		return
	}

	c.JSON(http.StatusOK, shared.NewSuccess(article))
}

// parsePagination 解析分页参数
func parsePagination(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 20

	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 && v <= 100 {
			pageSize = v
		}
	}
	return
}
