package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// BriefHandler 简报 HTTP 处理器
type BriefHandler struct {
	svc      *appBrief.BriefService
	enabled  bool
	location *time.Location
}

// NewBriefHandler 构造简报处理器。location 用于计算"今天"的日期（GetToday/Regenerate），
// 必须与采集/定时任务使用同一应用时区；传 nil 时回退到 UTC。
func NewBriefHandler(svc *appBrief.BriefService, location *time.Location) *BriefHandler {
	if location == nil {
		location = time.UTC
	}
	return &BriefHandler{
		svc:      svc,
		enabled:  svc != nil,
		location: location,
	}
}

func (h *BriefHandler) IsEnabled() bool { return h.enabled }

// GetToday GET /api/v1/briefs/today
func (h *BriefHandler) GetToday(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": false}))
		return
	}
	today := time.Now().In(h.location).Format("2006-01-02")
	brief, err := h.svc.GetToday(c.Request.Context(), today)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报失败"))
		return
	}
	if brief == nil {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": true}))
		return
	}
	c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": brief, "enabled": true}))
}

// GetBrief GET /api/v1/briefs?date=YYYY-MM-DD 或 ?page=&page_size=
// 当 date 提供时返回指定日期简报；否则返回分页列表
func (h *BriefHandler) GetBrief(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": false}))
		return
	}
	if date := c.Query("date"); date != "" {
		brief, err := h.svc.GetByDate(c.Request.Context(), date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报失败"))
			return
		}
		if brief == nil {
			c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": true}))
			return
		}
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": brief, "enabled": true}))
		return
	}
	h.listBriefs(c)
}

// listBriefs 内部辅助，分页列表
func (h *BriefHandler) listBriefs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	briefs, total, err := h.svc.List(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报列表失败"))
		return
	}

	items := make([]interface{}, len(briefs))
	for i, b := range briefs {
		items[i] = b
	}
	c.JSON(http.StatusOK, shared.NewPaginated(items, total, page, pageSize))
}

// Regenerate POST /api/v1/briefs/regenerate?date=YYYY-MM-DD
func (h *BriefHandler) Regenerate(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewError(shared.CodeInternalError, "简报功能未启用"))
		return
	}
	date := c.Query("date")
	if date == "" {
		date = time.Now().In(h.location).Format("2006-01-02")
	}

	brief, err := h.svc.Regenerate(c.Request.Context(), date)
	if err != nil {
		if errors.Is(err, domainBrief.ErrBriefInProgress) {
			c.JSON(http.StatusConflict, shared.NewError(shared.CodeBriefInProgress, "简报正在生成中"))
			return
		}
		if errors.Is(err, domainBrief.ErrNoDataForDate) {
			c.JSON(http.StatusBadRequest, shared.NewError(shared.CodeBadRequest, "指定日期没有可用于生成简报的采集数据"))
			return
		}
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeInternalError, "重生成简报失败"))
		return
	}

	c.JSON(http.StatusAccepted, shared.NewSuccess(gin.H{"date": brief.Date, "status": brief.Status}))
}
