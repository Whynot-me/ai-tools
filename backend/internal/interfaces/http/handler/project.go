package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

// ProjectHandler 项目 HTTP 处理器
type ProjectHandler struct {
	svc *appContent.ProjectService
}

func NewProjectHandler(svc *appContent.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// ListProjects GET /api/v1/projects
func (h *ProjectHandler) ListProjects(c *gin.Context) {
	page, pageSize := parsePagination(c)
	language := c.Query("language")
	date := c.Query("date")

	projects, total, err := h.svc.ListProjects(c.Request.Context(), page, pageSize, language, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询项目列表失败"))
		return
	}

	c.JSON(http.StatusOK, shared.NewPaginated(projects, total, page, pageSize))
}

// GetProject GET /api/v1/projects/:id
func (h *ProjectHandler) GetProject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, shared.NewError(shared.CodeBadRequest, "无效的项目 ID"))
		return
	}

	project, err := h.svc.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询项目详情失败"))
		return
	}
	if project == nil {
		c.JSON(http.StatusNotFound, shared.NewError(shared.CodeNotFound, "项目不存在"))
		return
	}

	c.JSON(http.StatusOK, shared.NewSuccess(project))
}

// ListLanguages GET /api/v1/languages
func (h *ProjectHandler) ListLanguages(c *gin.Context) {
	languages, err := h.svc.ListLanguages(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询语言列表失败"))
		return
	}

	c.JSON(http.StatusOK, shared.NewSuccess(languages))
}
