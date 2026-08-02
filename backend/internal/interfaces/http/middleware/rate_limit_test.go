package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// newRateLimitEngine 构造仅挂载限流中间件的最小 gin.Engine。
// 目标处理器固定返回 200，便于隔离观察限流行为。
func newRateLimitEngine(cfg *shared.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(RateLimit(cfg))
	e.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	return e
}

// serveN 连续发送 n 个 GET / 请求，返回每次的响应记录器。
func serveN(e *gin.Engine, n int) []*httptest.ResponseRecorder {
	recs := make([]*httptest.ResponseRecorder, 0, n)
	for i := 0; i < n; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		recs = append(recs, w)
	}
	return recs
}

// TestRateLimit_WithinBurst_AllowsAll verifies that up to the bucket capacity
// of requests pass immediately with 200.
func TestRateLimit_WithinBurst_AllowsAll(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{RateLimitRate: 10, RateLimitBurst: 2})

	recs := serveN(e, 2)
	for i, w := range recs {
		if w.Code != http.StatusOK {
			t.Errorf("burst 内第 %d 个请求 = %d, want 200", i+1, w.Code)
		}
	}
}

// TestRateLimit_ExceedsBurst_Returns429 verifies that requests beyond the
// bucket capacity are rejected with HTTP 429.
func TestRateLimit_ExceedsBurst_Returns429(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{RateLimitRate: 10, RateLimitBurst: 2})

	recs := serveN(e, 3)
	if recs[0].Code != http.StatusOK || recs[1].Code != http.StatusOK {
		t.Fatalf("前 2 个请求应放行, got %d, %d", recs[0].Code, recs[1].Code)
	}
	if recs[2].Code != http.StatusTooManyRequests {
		t.Errorf("第 3 个请求 = %d, want 429", recs[2].Code)
	}
}

// TestRateLimit_ResponseBody verifies the 429 body is the unified
// {code, message} JSON with code 1003.
func TestRateLimit_ResponseBody(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{RateLimitRate: 10, RateLimitBurst: 2})

	recs := serveN(e, 3)
	var errResp shared.ErrorResponse
	if err := json.Unmarshal(recs[2].Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal 429 body failed: %v", err)
	}
	if errResp.Code != shared.CodeTooManyRequests {
		t.Errorf("code = %d, want %d", errResp.Code, shared.CodeTooManyRequests)
	}
	if errResp.Message == "" {
		t.Error("message 不应为空")
	}
}

// TestRateLimit_RetryAfterHeader verifies the 429 response carries a
// Retry-After header whose integer value is at least 1.
func TestRateLimit_RetryAfterHeader(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{RateLimitRate: 10, RateLimitBurst: 2})

	recs := serveN(e, 3)
	h := recs[2].Header().Get("Retry-After")
	if h == "" {
		t.Fatal("429 响应缺少 Retry-After 头")
	}
	secs, err := strconv.Atoi(h)
	if err != nil {
		t.Fatalf("Retry-After = %q, 非整数: %v", h, err)
	}
	if secs < 1 {
		t.Errorf("Retry-After = %d, want >= 1", secs)
	}
}

// TestRateLimit_Disabled_AllowsAll verifies that with RateLimitRate <= 0 the
// middleware is a no-op and every request passes.
func TestRateLimit_Disabled_AllowsAll(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{}) // RateLimitRate = 0

	recs := serveN(e, 20)
	for i, w := range recs {
		if w.Code != http.StatusOK {
			t.Errorf("未启用限流时第 %d 个请求 = %d, want 200", i+1, w.Code)
		}
	}
}

// TestRateLimit_BurstDefault_FromRate verifies that when Burst is not set
// (<= 0) the bucket size falls back to round(Rate), so rate=10 gives burst=10.
func TestRateLimit_BurstDefault_FromRate(t *testing.T) {
	e := newRateLimitEngine(&shared.Config{RateLimitRate: 10}) // Burst = 0

	recs := serveN(e, 11)
	for i := 0; i < 10; i++ {
		if recs[i].Code != http.StatusOK {
			t.Errorf("回退桶容量内第 %d 个请求 = %d, want 200", i+1, recs[i].Code)
		}
	}
	if recs[10].Code != http.StatusTooManyRequests {
		t.Errorf("第 11 个请求 = %d, want 429（桶容量应回退为 10）", recs[10].Code)
	}
}
