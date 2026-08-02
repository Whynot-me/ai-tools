---
change: token-bucket-rate-limit
design-doc: docs/superpowers/specs/2026-08-02-token-bucket-rate-limit-design.md
base-ref: 0dbb6e90c76c8ced95e6a294a174d711bb6b2ae3
archived-with: 2026-08-02-token-bucket-rate-limit
---

# 令牌桶 API 限流实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 基于令牌桶算法为后端公开只读 API 提供可配置的全局限流，opt-in 启用，超限返回 429 + 统一 `{code, message}` JSON + `Retry-After` 头。

**Architecture:** 新增 `middleware.RateLimit(cfg)` 中间件，内部持有全局单例 `*rate.Limiter`（`golang.org/x/time/rate`），`RATE_LIMIT_RATE <= 0` 时返回 no-op 闭包。`router.go` 将公开只读接口集中到 `public` 子组并仅对该组挂载限流；管理接口与健康检查不挂载。配置经 `shared.Config` 两个新字段 + `main.go loadConfig` 环境变量读取注入。

**Tech Stack:** Go 1.25、Gin、`golang.org/x/time/rate`（唯一新增依赖）。

## Global Constraints

（每条全局约束自动生效于所有任务，各任务不再重复列出）

- 限流 opt-in：未设置 `RATE_LIMIT_RATE`（或值 ≤0 / 非数字）时中间件 MUST 为 no-op，服务行为与现状完全一致，MUST NOT 拒绝任何请求。
- 仅 `/api/v1` 下的公开只读接口受限流：news（列表+详情）、projects（列表+详情）、languages、stats、collect/status、briefs（GET）。
- 管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）与健康检查（`/healthz`、`/ready`）MUST NOT 被限流。
- `RATE_LIMIT_BURST` 未设置或 ≤0 / 非数字时，桶容量回退为 `RATE_LIMIT_RATE` 四舍五入，最小 1。
- 超限响应：HTTP 429 + `{"code":1003,"message":"请求过于频繁，请稍后重试"}` + `Retry-After` 头（值 = `ceil(1/rate)` 秒，至少 1）。
- 错误码 `CodeTooManyRequests = 1003`，紧随 4xx 错误码 1001/1002 之后。
- 全局单桶（不按 IP / 每客户端区分）；`rate.Limiter` 协程安全，无需额外同步。
- 启用限流时须输出中间件初始化参数日志（rate/burst），便于排查误伤。
- 所有任务在 `backend/` 目录下执行 Go 命令；每个任务完成一个独立可验收的交付物并单独 commit。

archived-with: 2026-08-02-token-bucket-rate-limit
---

## File Structure

| 文件 | 动作 | 职责 |
|------|------|------|
| `backend/go.mod` / `backend/go.sum` | Modify | 新增 `golang.org/x/time` 依赖 |
| `backend/internal/shared/config.go` | Modify | `Config` 新增 `RateLimitRate float64` / `RateLimitBurst int`，默认 0 |
| `backend/internal/shared/errors.go` | Modify | 新增 `CodeTooManyRequests = 1003` |
| `backend/cmd/server/main.go` | Modify | `loadConfig` 读取 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST`（含非法值回退） |
| `backend/internal/interfaces/http/middleware/rate_limit.go` | Create | 令牌桶限流中间件 `RateLimit(cfg *shared.Config) gin.HandlerFunc` |
| `backend/internal/interfaces/http/router.go` | Modify | 公开只读接口集中到 `public` 子组并挂载限流；`NewRouter` 增加 `rateLimit gin.HandlerFunc` 参数 |
| `backend/internal/bootstrap/app.go` | Modify | 构造 `middleware.RateLimit(cfg)` 并传入 `NewRouter` |
| `backend/internal/interfaces/http/middleware/rate_limit_test.go` | Create | 中间件单测（burst 内放行/超限 429/Retry-After/禁用放行） |
| `backend/internal/interfaces/http/router_test.go` | Create | 路由级测试（公开受限/admin 与健康检查不受限） |
| `backend/internal/shared/config_test.go` | Modify | 默认配置测试（限流字段默认 0） |
| `backend/cmd/server/main_test.go` | Modify | `loadConfig` 解析测试（env 读取/RATE=0 关闭/非法 BURST 回退） |
| `backend/.env.example` | Modify | 补充限流环境变量说明 |
| `README.md` | Modify | 补充限流功能与配置说明 |

archived-with: 2026-08-02-token-bucket-rate-limit
---

### Task 1: 依赖与配置

**Files:**
- Modify: `backend/go.mod`、`backend/go.sum`（经 `go get golang.org/x/time` 更新）
- Modify: `backend/internal/shared/config.go`
- Modify: `backend/internal/shared/errors.go`
- Modify: `backend/cmd/server/main.go`
- Test: `backend/internal/shared/config_test.go`
- Test: `backend/cmd/server/main_test.go`

**Interfaces:**
- Consumes: 无（本任务为最底层）。
- Produces:
  - `shared.Config.RateLimitRate float64`、`shared.Config.RateLimitBurst int`（默认 0）
  - `shared.CodeTooManyRequests = 1003`
  - `loadConfig()` 解析 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST`（Task 2/3 依赖）

- [x] **Step 1: 添加依赖**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go get golang.org/x/time
```

Expected: 成功更新 `go.mod`（新增 `golang.org/x/time` 至 require 块）与 `go.sum`。

- [x] **Step 2: 编写失败测试**

在 `backend/internal/shared/config_test.go` 末尾追加：

```go
// TestDefaultConfig_RateLimitDisabled verifies the rate-limit fields default
// to zero so the feature is opt-in: without RATE_LIMIT_RATE the middleware
// stays a no-op and public endpoints behave exactly as before.
func TestDefaultConfig_RateLimitDisabled(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 (disabled)", cfg.RateLimitRate)
	}
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (disabled)", cfg.RateLimitBurst)
	}
}
```

在 `backend/cmd/server/main_test.go` 的 `TestLoadConfig_DefaultValues` 中追加清空与断言（保持该基线测试覆盖新字段）：

```go
	t.Setenv("RATE_LIMIT_RATE", "")
	t.Setenv("RATE_LIMIT_BURST", "")
	// ...（文件原有断言之后追加）
	if cfg.RateLimitRate != want.RateLimitRate {
		t.Errorf("RateLimitRate = %v, want default %v", cfg.RateLimitRate, want.RateLimitRate)
	}
	if cfg.RateLimitBurst != want.RateLimitBurst {
		t.Errorf("RateLimitBurst = %d, want default %d", cfg.RateLimitBurst, want.RateLimitBurst)
	}
```

在 `backend/cmd/server/main_test.go` 末尾追加解析用例：

```go
// TestLoadConfig_RateLimitRate verifies RATE_LIMIT_RATE enables rate limiting.
func TestLoadConfig_RateLimitRate(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")

	cfg := loadConfig()
	if got, want := cfg.RateLimitRate, 10.0; got != want {
		t.Errorf("RateLimitRate = %v, want %v", got, want)
	}
}

// TestLoadConfig_RateLimitRateZero verifies RATE_LIMIT_RATE=0 disables
// rate limiting (field stays 0).
func TestLoadConfig_RateLimitRateZero(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "0")

	cfg := loadConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 when RATE=0", cfg.RateLimitRate)
	}
}

// TestLoadConfig_RateLimitRateInvalid verifies a non-numeric RATE_LIMIT_RATE
// is treated as disabled (0), never panics.
func TestLoadConfig_RateLimitRateInvalid(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "abc")

	cfg := loadConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 when RATE is non-numeric", cfg.RateLimitRate)
	}
}

// TestLoadConfig_RateLimitBurst verifies RATE_LIMIT_BURST overrides the bucket size.
func TestLoadConfig_RateLimitBurst(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "5")

	cfg := loadConfig()
	if got, want := cfg.RateLimitBurst, 5; got != want {
		t.Errorf("RateLimitBurst = %d, want %d", got, want)
	}
}

// TestLoadConfig_RateLimitBurstInvalid verifies a non-numeric RATE_LIMIT_BURST
// falls back to 0 (the middleware computes the default bucket size from rate).
func TestLoadConfig_RateLimitBurstInvalid(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "abc")

	cfg := loadConfig()
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (fallback) when BURST is non-numeric", cfg.RateLimitBurst)
	}
}

// TestLoadConfig_RateLimitBurstNonPositive verifies a non-positive
// RATE_LIMIT_BURST falls back to 0 (the middleware computes the default).
func TestLoadConfig_RateLimitBurstNonPositive(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "-1")

	cfg := loadConfig()
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (fallback) when BURST <= 0", cfg.RateLimitBurst)
	}
}
```

- [x] **Step 3: 运行测试确认失败**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/shared/ ./cmd/server/
```

Expected: FAIL（编译错误：`cfg.RateLimitRate` undefined——字段尚不存在）。此即 TDD 的 red 状态。

- [x] **Step 4: 实现配置与解析**

`backend/internal/shared/config.go`——在 `DataRetentionDays int` 之后插入两字段：

```go
	DataRetentionDays int
	RateLimitRate     float64 // 令牌补充速率（请求/秒）；≤0 或未设置 → 限流关闭
	RateLimitBurst    int     // 桶容量（大小）；未设置时取 rate 四舍五入，最小 1
	Timezone          string  // IANA 时区，默认 "Asia/Shanghai"
```

`backend/internal/shared/config.go`——`DefaultConfig()` 返回结构中显式补零（注释说明 opt-in）：

```go
		DataRetentionDays: 30,
		RateLimitRate:     0, // 默认关闭，需显式配置 RATE_LIMIT_RATE 启用
		RateLimitBurst:    0, // 默认 0，中间件构造时回退为 rate 四舍五入（最小 1）
		Timezone:          "Asia/Shanghai",
```

`backend/internal/shared/errors.go`——常量块中 `CodeNotFound = 1002` 之后追加：

```go
	CodeTooManyRequests  = 1003 // 429 限流，跟在 4xx 错误码 1001/1002 之后
```

`backend/cmd/server/main.go`——`loadConfig()` 的 `DATA_RETENTION_DAYS` 块之后追加：

```go
	if v := os.Getenv("RATE_LIMIT_RATE"); v != "" {
		if r, err := strconv.ParseFloat(v, 64); err == nil && r > 0 {
			cfg.RateLimitRate = r
		}
		// 解析失败或 r <= 0 时保持 0（限流关闭）
	}
	if v := os.Getenv("RATE_LIMIT_BURST"); v != "" {
		if b, err := strconv.Atoi(v); err == nil && b > 0 {
			cfg.RateLimitBurst = b
		}
		// 解析失败或 b <= 0 时保持 0（中间件构造时回退默认桶容量）
	}
```

- [x] **Step 5: 运行测试确认通过**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/shared/ ./cmd/server/
```

Expected: PASS（全部用例，含既有用例与新用例）。

- [x] **Step 6: 静态检查与编译**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go vet ./... && go build ./...
```

Expected: 均无输出（通过）。

- [x] **Step 7: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools
git add backend/go.mod backend/go.sum backend/internal/shared/config.go backend/internal/shared/errors.go backend/cmd/server/main.go backend/internal/shared/config_test.go backend/cmd/server/main_test.go
git commit -m "feat: add rate limit config fields, env parsing, and error code 1003"
```

archived-with: 2026-08-02-token-bucket-rate-limit
---

### Task 2: 限流中间件

**Files:**
- Create: `backend/internal/interfaces/http/middleware/rate_limit.go`
- Test: `backend/internal/interfaces/http/middleware/rate_limit_test.go`

**Interfaces:**
- Consumes: `shared.Config.RateLimitRate`、`shared.Config.RateLimitBurst`、`shared.CodeTooManyRequests`、`shared.NewError`（来自 Task 1）。
- Produces: `middleware.RateLimit(cfg *shared.Config) gin.HandlerFunc`——`RateLimitRate <= 0` 时返回 no-op 闭包；否则返回消费全局令牌桶的闭包。Task 3 直接消费该函数。

- [x] **Step 1: 编写失败测试**

创建 `backend/internal/interfaces/http/middleware/rate_limit_test.go`：

```go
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
```

- [x] **Step 2: 运行测试确认失败**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/interfaces/http/middleware/ -run RateLimit
```

Expected: FAIL（编译错误：`undefined: RateLimit`）。

- [x] **Step 3: 实现中间件**

创建 `backend/internal/interfaces/http/middleware/rate_limit.go`：

```go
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
```

- [x] **Step 4: 运行测试确认通过**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/interfaces/http/middleware/ -run RateLimit -v
```

Expected: PASS（6 个用例全绿）。

- [x] **Step 5: 静态检查与编译**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go vet ./... && go build ./...
```

Expected: 均通过。

- [x] **Step 6: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools
git add backend/internal/interfaces/http/middleware/rate_limit.go backend/internal/interfaces/http/middleware/rate_limit_test.go
git commit -m "feat: add token bucket rate limit middleware with 429 + Retry-After"
```

archived-with: 2026-08-02-token-bucket-rate-limit
---

### Task 3: 路由挂载与依赖注入

**Files:**
- Modify: `backend/internal/interfaces/http/router.go`
- Modify: `backend/internal/bootstrap/app.go`
- Test: `backend/internal/interfaces/http/router_test.go`（Create）

**Interfaces:**
- Consumes: `middleware.RateLimit(cfg *shared.Config) gin.HandlerFunc`（Task 2）；既有 handler 构造函数（`handler.NewArticleHandler` / `NewProjectHandler` / `NewCollectHandler` / `NewHealthHandler` / `NewBriefHandler`）。
- Produces: `NewRouter(article, project, collect, health *..., brief *..., rateLimit gin.HandlerFunc) *Router`——新增末位参数 `rateLimit`；`Setup()` 将公开只读接口挂到 `public` 子组并 `public.Use(rateLimit)`。`bootstrap.Initialize` 组装 `rateLimitMW := middleware.RateLimit(cfg)` 传入。

- [x] **Step 1: 编写失败测试**

创建 `backend/internal/interfaces/http/router_test.go`：

```go
package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	appCollection "github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ---- 测试替身：实现 domain 仓储接口 ----

type routerMockArticleRepo struct{}

func (m *routerMockArticleRepo) FindByID(ctx context.Context, id int64) (*domainContent.Article, error) {
	return nil, nil
}
func (m *routerMockArticleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) {
	return nil, 0, nil
}
func (m *routerMockArticleRepo) BatchUpsert(ctx context.Context, articles []*domainContent.Article) error {
	return nil
}
func (m *routerMockArticleRepo) IsEmpty(ctx context.Context) (bool, error) {
	return true, nil
}
func (m *routerMockArticleRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockArticleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockArticleRepo) ListByDate(ctx context.Context, source, date string, limit int) ([]*domainContent.Article, error) {
	return nil, nil
}
func (m *routerMockArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockProjectRepo struct{}

func (m *routerMockProjectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	return nil, 0, nil
}
func (m *routerMockProjectRepo) ListLanguages(ctx context.Context) ([]string, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) BatchUpsert(ctx context.Context, projects []*domainContent.Project) error {
	return nil
}
func (m *routerMockProjectRepo) IsEmpty(ctx context.Context) (bool, error) {
	return true, nil
}
func (m *routerMockProjectRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockProjectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockRunRepo struct{}

func (m *routerMockRunRepo) CreateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	return nil
}
func (m *routerMockRunRepo) UpdateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	return nil
}
func (m *routerMockRunRepo) AddSourceResult(ctx context.Context, result *domainCollection.SourceResult) error {
	return nil
}
func (m *routerMockRunRepo) GetRun(ctx context.Context, runID int64) (*domainCollection.CollectionRun, error) {
	return nil, nil
}
func (m *routerMockRunRepo) GetLatestRun(ctx context.Context) (*domainCollection.CollectionRun, error) {
	return nil, nil
}
func (m *routerMockRunRepo) GetLatestSourceResults(ctx context.Context, runID int64) ([]*domainCollection.SourceResult, error) {
	return nil, nil
}
func (m *routerMockRunRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockTxMgr struct{}

func (m *routerMockTxMgr) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// newRouterEngine 用 mock 仓储构造完整路由引擎。rateLimit 为待测挂载的中间件。
// 注意：ADMIN_TOKEN 需要在调用前用 t.Setenv 设置，因为 AdminAuth() 在 Setup 时读取环境变量。
func newRouterEngine(rateLimit gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	loc := time.UTC
	articleRepo := &routerMockArticleRepo{}
	projectRepo := &routerMockProjectRepo{}

	articleSvc := appContent.NewArticleService(articleRepo)
	projectSvc := appContent.NewProjectService(projectRepo)
	collectSvc := appCollection.NewCollectService(
		nil, nil, // 无采集器：TriggerCollection 立即完成，不产生真实网络调用
		articleRepo, projectRepo,
		&routerMockRunRepo{}, &routerMockTxMgr{},
		nil, 30, loc,
	)

	articleHandler := handler.NewArticleHandler(articleSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	collectHandler := handler.NewCollectHandler(collectSvc)
	// 零值 gorm.DB：Ready 走 err 分支返回 503；本测试只关心"非 429"
	healthHandler := handler.NewHealthHandler(&gorm.DB{}, false)
	briefHandler := handler.NewBriefHandler(nil, loc) // 简报未启用，GET /briefs 返回 enabled=false 的 200

	r := NewRouter(articleHandler, projectHandler, collectHandler, healthHandler, briefHandler, rateLimit)
	return r.Setup()
}

// TestRouter_PublicEndpoint_RateLimited verifies that a public read-only
// endpoint mounted under the public group is rate-limited when enabled.
func TestRouter_PublicEndpoint_RateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	codes := make([]int, 0, 3)
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/news", nil))
		codes = append(codes, w.Code)
	}
	if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
		t.Fatalf("前 2 个请求应放行, got %v", codes)
	}
	if codes[2] != http.StatusTooManyRequests {
		t.Errorf("第 3 个请求应返回 429, got %d", codes[2])
	}
}

// TestRouter_AdminEndpoint_NotRateLimited verifies POST /api/v1/collect is
// never rate-limited; it is handled by auth + business logic instead.
func TestRouter_AdminEndpoint_NotRateLimited(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "test-token")
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/collect", nil)
		req.Header.Set("Authorization", "Bearer test-token")
		e.ServeHTTP(w, req)
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("管理接口第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}

// TestRouter_Healthz_NotRateLimited verifies /healthz (outside /api/v1) is
// never rate-limited.
func TestRouter_Healthz_NotRateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("/healthz 第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}

// TestRouter_Ready_NotRateLimited verifies /ready (outside /api/v1) is never
// rate-limited. 注意：零值 gorm.DB 使 /ready 返回 503，但测试只断言非 429。
func TestRouter_Ready_NotRateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("/ready 第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}
```

- [x] **Step 2: 运行测试确认失败**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/interfaces/http/ -run TestRouter
```

Expected: FAIL（编译错误：`NewRouter` 参数数量不匹配——新签名需 6 个参数，当前只有 5 个）。

- [x] **Step 3: 重构路由并注入中间件**

`backend/internal/interfaces/http/router.go`——`NewRouter` 增加末位参数：

```go
func NewRouter(
	article *handler.ArticleHandler,
	project *handler.ProjectHandler,
	collect *handler.CollectHandler,
	health *handler.HealthHandler,
	brief *handler.BriefHandler,
	rateLimit gin.HandlerFunc,
) *Router {
	return &Router{
		article: article,
		project: project,
		collect: collect,
		health:  health,
		brief:   brief,
	}
}
```

`backend/internal/interfaces/http/router.go`——`Setup()` 中，将公开只读接口集中到 `public` 子组并挂载限流（health 与 admin 保持不变）：

```go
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
		public.Use(rateLimit)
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
```

`backend/internal/bootstrap/app.go`——import 块追加：

```go
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
```

`backend/internal/bootstrap/app.go`——第 7 步「路由」替换为：

```go
	// 7. 路由（RateLimit 在 RATE_LIMIT_RATE 未配置时返回 no-op，可无条件挂载）
	rateLimitMW := middleware.RateLimit(cfg)
	router := httppkg.NewRouter(articleHandler, projectHandler, collectHandler, healthHandler, briefHandler, rateLimitMW)
	engine := router.Setup()
```

- [x] **Step 4: 运行路由测试确认通过**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go test ./internal/interfaces/http/ -run TestRouter -v
```

Expected: PASS（4 个用例全绿）。

- [x] **Step 5: 运行全量测试与质量门禁**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go vet ./... && go build ./... && go test ./...
```

Expected: 全部通过（app.go 新签名已编译，无既有测试回归）。

- [x] **Step 6: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools
git add backend/internal/interfaces/http/router.go backend/internal/bootstrap/app.go backend/internal/interfaces/http/router_test.go
git commit -m "feat: mount rate limit on public read-only routes, keep admin/health unlimited"
```

archived-with: 2026-08-02-token-bucket-rate-limit
---

### Task 4: 全量质量门禁验证

**Files:**
- 无代码改动。本任务为 tasks.md 4.4 的显式验证关卡。

**Interfaces:**
- Consumes: Task 1-3 的全部产物。
- Produces: 无新接口；确认 `go vet`、`go build`、`go test` 全绿。

- [x] **Step 1: 全量质量门禁**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend
go vet ./...
go build ./...
go test ./...
```

Expected: 三个命令全部成功；`go test ./...` 输出 `ok`，无 `FAIL`。若任一失败，按 superpowers:systematic-debugging 定位根因后再续。

- [x] **Step 2: 确认工作区状态并提交（如有遗留改动）**

```bash
cd /home/wjy/GolandProjects/ai-tools
git status --short
```

Expected: 工作区干净（Task 1-3 均已提交）。若有未提交改动，单独评审后提交。

archived-with: 2026-08-02-token-bucket-rate-limit
---

### Task 5: 文档

**Files:**
- Modify: `backend/.env.example`
- Modify: `README.md`

**Interfaces:**
- Consumes: Task 1 的环境变量名与语义（`RATE_LIMIT_RATE` / `RATE_LIMIT_BURST`）。
- Produces: 部署方可发现的限流配置说明。

- [x] **Step 1: 更新 `.env.example`**

`backend/.env.example`——`DATA_RETENTION_DAYS` 块之后追加：

```
# 公开 API 限流（令牌桶，opt-in；RATE_LIMIT_RATE 为空 / ≤0 / 非数字时限流关闭）
# RATE_LIMIT_RATE=10       # 令牌补充速率（请求/秒）
# RATE_LIMIT_BURST=20      # 桶容量（瞬时突发请求数）；未设置时取 RATE 四舍五入，最小 1
```

- [x] **Step 2: 更新 README 环境变量表**

`README.md`——「后端（backend/.env）」环境变量表中，`LLM_TIMEOUT` 行之后追加两行：

```markdown
| `RATE_LIMIT_RATE` | 无（关闭） | 公开 API 限流的令牌补充速率（请求/秒）。为空 / ≤0 / 非数字时限流关闭；设置后才启用全局限流 |
| `RATE_LIMIT_BURST` | 无（取 RATE 四舍五入，最小 1） | 令牌桶容量（瞬时突发请求数）。为空 / ≤0 / 非数字时回退默认 |
```

- [x] **Step 3: 更新 README 限流说明**

`README.md`——「## 每日简报」之后、`## Mock 模式`之前插入小节：

```markdown
## 公开 API 限流

公开只读接口（news、projects、languages、stats、collect/status、briefs 的 GET）默认不限流。设置 `RATE_LIMIT_RATE` 后启用基于令牌桶的全局限流：

- 所有公开请求共享同一个令牌桶，`RATE_LIMIT_RATE` 控制补充速率，`RATE_LIMIT_BURST` 控制瞬时突发容量
- 桶内令牌耗尽时返回 HTTP 429，响应体为 `{"code":1003,"message":"请求过于频繁，请稍后重试"}`，并附带 `Retry-After` 头（建议的等待秒数）
- 管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不受限流
- 全局单桶无法区分客户端：单个客户端打满会影响所有用户，可按需调大 rate/burst 缓解
```

- [x] **Step 4: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools
git add backend/.env.example README.md
git commit -m "docs: document rate limit env vars and behavior"
```

archived-with: 2026-08-02-token-bucket-rate-limit
---

## Self-Review

**1. Spec coverage（对照 `specs/api-rate-limiting/spec.md`）：**

| Spec Requirement | 覆盖任务 |
|---|---|
| 限流 opt-in（未设置 RATE_LIMIT_RATE 全放行） | Task 1（默认 0）+ Task 2（no-op 中间件）+ Task 4 中间件单测 `TestRateLimit_Disabled_AllowsAll` |
| 配置后启用限流（超桶容量 429） | Task 2 `TestRateLimit_ExceedsBurst_Returns429` + Task 3 路由级 `TestRouter_PublicEndpoint_RateLimited` |
| 令牌桶参数可调节（RATE / BURST 环境变量） | Task 1（config.go + loadConfig）+ Task 1 解析测试 |
| 未设置 BURST 时用 RATE 作为桶容量（四舍五入，至少 1） | Task 2 `TestRateLimit_BurstDefault_FromRate` + 中间件回退逻辑 |
| 桶容量内立即放行 | Task 2 `TestRateLimit_WithinBurst_AllowsAll` |
| 超限 429 + `{code,message}`（code=1003） | Task 2 `TestRateLimit_ResponseBody` |
| 429 携带 Retry-After（≥1 秒） | Task 2 `TestRateLimit_RetryAfterHeader` + `retryAfter` 下限保护 |
| 仅公开只读接口受限流 | Task 3（public 子组）+ `TestRouter_PublicEndpoint_RateLimited` |
| 管理接口不受限流 | Task 3 `TestRouter_AdminEndpoint_NotRateLimited` |
| 健康检查不受限流 | Task 3 `TestRouter_Healthz_NotRateLimited` / `TestRouter_Ready_NotRateLimited` |
| RATE 非正数/非数字 → 关闭 | Task 1 `TestLoadConfig_RateLimitRateZero` / `TestLoadConfig_RateLimitRateInvalid` |
| BURST 非正数/非数字 → 回退默认 | Task 1 `TestLoadConfig_RateLimitBurstInvalid` / `TestLoadConfig_RateLimitBurstNonPositive` + Task 2 回退逻辑 |
| 质量门禁 vet/build/test | 每个任务 Step + Task 4 |

**2. Placeholder scan:** 全部步骤均含具体文件路径、完整代码块与可验证命令；无 TBD/TODO/"适当错误处理"等占位。

**3. Type consistency:**
- 签名链：`shared.Config.RateLimitRate/RateLimitBurst` → `middleware.RateLimit(cfg)` → `NewRouter(..., rateLimit gin.HandlerFunc)` → `bootstrap.Initialize` 中 `middleware.RateLimit(cfg)`，全程一致。
- 错误码：Task 1 定义 `shared.CodeTooManyRequests = 1003`，Task 2 中间件与测试引用同名常量。
- 测试替身方法签名与 `domain/content`、`domain/collection` 仓储接口逐方法核对一致（`ArticleRepository`、`ProjectRepository`、`RunRepository`、`TransactionManager`）。
- 既有测试基线 `TestLoadConfig_DefaultValues` 在 Task 1 中同步扩展清空与断言，避免脏环境干扰。
