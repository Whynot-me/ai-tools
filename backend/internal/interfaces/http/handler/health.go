package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthHandler 健康检查 HTTP 处理器
type HealthHandler struct {
	db           *gorm.DB
	briefEnabled bool
}

func NewHealthHandler(db *gorm.DB, briefEnabled bool) *HealthHandler {
	return &HealthHandler{db: db, briefEnabled: briefEnabled}
}

// Healthz GET /healthz 存活检查
func (h *HealthHandler) Healthz(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

// Ready GET /ready 就绪检查（含 DB 连接验证）
func (h *HealthHandler) Ready(c *gin.Context) {
	db, err := h.db.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "error",
			"database": "disconnected",
			"error":    err.Error(),
		})
		return
	}

	if err := db.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "error",
			"database": "disconnected",
			"error":    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"database": "connected",
		"brief":    map[string]bool{"enabled": h.briefEnabled},
	})
}
