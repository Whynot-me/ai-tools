package middleware

import (
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimit 返回基于令牌桶的全局限流中间件。
// cfg.RateLimitRate <= 0 时返回 no-op（直接 c.Next()），router 可无条件挂载。
func RateLimit(cfg *shared.Config) gin.HandlerFunc {
	if cfg.RateLimitRate <= 0 {
		return func(c *gin.Context) { c.Next() }
	}

	// burst 未配置或非法时回退为 rate 四舍五入，最小 1
	burst := cfg.RateLimitBurst
	if burst <= 0 {
		burst = int(math.Round(cfg.RateLimitRate))
		if burst < 1 {
			burst = 1
		}
	}

	limiter := rate.NewLimiter(rate.Limit(cfg.RateLimitRate), burst)

	// Retry-After = 补充 1 个令牌所需秒数向上取整，至少 1
	retryAfter := int(math.Ceil(1 / cfg.RateLimitRate))
	if retryAfter < 1 {
		retryAfter = 1
	}

	log.Printf("[rate_limit] 限流已启用: rate=%.3g/s burst=%d retry_after=%ds", cfg.RateLimitRate, burst, retryAfter)

	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, shared.NewError(shared.CodeTooManyRequests, "请求过于频繁，请稍后重试"))
			return
		}
		c.Next()
	}
}
