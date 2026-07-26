package handler

import (
	"errors"
	"net/http"
	"strconv"

	appCollection "github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// CollectHandler 采集 HTTP 处理器
type CollectHandler struct {
	svc *appCollection.CollectService
}

func NewCollectHandler(svc *appCollection.CollectService) *CollectHandler {
	return &CollectHandler{svc: svc}
}

// TriggerCollection POST /api/v1/collect
func (h *CollectHandler) TriggerCollection(c *gin.Context) {
	runID, err := h.svc.TriggerCollection(c.Request.Context(), "manual")
	if err != nil {
		if errors.Is(err, domainCollection.ErrCollectionInProgress) {
			c.JSON(http.StatusConflict, shared.NewError(shared.CodeCollectionRunning, "采集正在进行中，请稍后重试"))
			return
		}
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeInternalError, "触发采集失败"))
		return
	}

	c.JSON(http.StatusAccepted, shared.NewSuccess(gin.H{"run_id": runID}))
}

// GetCollectionStatus GET /api/v1/collect/status
func (h *CollectHandler) GetCollectionStatus(c *gin.Context) {
	runIDStr := c.Query("run_id")
	if runIDStr == "" {
		c.JSON(http.StatusBadRequest, shared.NewError(shared.CodeBadRequest, "缺少 run_id 参数"))
		return
	}

	runID, err := strconv.ParseInt(runIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, shared.NewError(shared.CodeBadRequest, "无效的 run_id"))
		return
	}

	status, err := h.svc.GetCollectionStatus(c.Request.Context(), runID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询采集状态失败"))
		return
	}
	if status == nil {
		c.JSON(http.StatusNotFound, shared.NewError(shared.CodeCollectionNotFound, "采集记录不存在"))
		return
	}

	c.JSON(http.StatusOK, shared.NewSuccess(status))
}

// GetLatestStats GET /api/v1/stats
func (h *CollectHandler) GetLatestStats(c *gin.Context) {
	stats, err := h.svc.GetLatestStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询概览统计失败"))
		return
	}

	c.JSON(http.StatusOK, shared.NewSuccess(stats))
}
