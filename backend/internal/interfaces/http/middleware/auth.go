package middleware

import (
	"net/http"
	"os"

	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// AdminAuth Bearer Token 鉴权中间件
func AdminAuth() gin.HandlerFunc {
	token := os.Getenv("ADMIN_TOKEN")
	hasToken := token != ""

	return func(c *gin.Context) {
		if !hasToken {
			c.AbortWithStatusJSON(http.StatusForbidden, shared.NewError(shared.CodeInternalError, "管理员 Token 未配置"))
			return
		}

		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, shared.NewError(shared.CodeBadRequest, "缺少 Authorization 请求头"))
			return
		}

		const prefix = "Bearer "
		if len(auth) < len(prefix) || auth[:len(prefix)] != prefix {
			c.AbortWithStatusJSON(http.StatusUnauthorized, shared.NewError(shared.CodeBadRequest, "Authorization 格式错误，期望 Bearer <token>"))
			return
		}

		actualToken := auth[len(prefix):]
		if actualToken != token {
			c.AbortWithStatusJSON(http.StatusForbidden, shared.NewError(shared.CodeBadRequest, "无效的 Token"))
			return
		}

		c.Next()
	}
}

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
