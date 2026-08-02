---
comet_change: token-bucket-rate-limit
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-02-token-bucket-rate-limit
status: final
---

# 令牌桶 API 限流设计

## 背景与目标

后端公开 API 目前没有任何限流保护，单个客户端可无限量请求，存在被滥用导致服务过载的风险。本变更基于令牌桶算法为公开只读接口提供全局限流能力。

**目标：**
- 基于令牌桶算法提供全局限流（桶容量与补充速率均可配置）
- opt-in 启用：未配置 `RATE_LIMIT_RATE` 时行为与现状完全一致
- 仅作用于 `/api/v1` 下的公开只读接口；管理接口与健康检查不受限
- 超限返回 HTTP 429 + 统一 `{code, message}` JSON + `Retry-After` 头

**非目标：**
- 按 IP / 每客户端限流（全局单桶）
- 管理接口与健康检查限流
- 分布式限流、持久化、限流管理界面、指标上报

## 架构

```
请求 → CORS → /api/v1/public (RateLimit) → 处理器
             │        │
             │  Allow? ├─ 是 → 正常处理
             │        └─ 否 → 429 + Retry-After（立即返回）
             ├─ admin (AdminAuth)     → 处理器（不限流）
/healthz、/ready（/api/v1 之外）     → 处理器（不限流）
```

全局单例 `*rate.Limiter` 在中间件构造时创建，所有公开请求共享同一个令牌桶。`rate.Limiter` 底层为原子操作与协程安全，无需额外同步。

## 详细设计

### 1. 依赖与配置

**依赖**：`golang.org/x/time`（`go mod tidy` 拉取）。

**`shared.Config` 新增字段：**

| 字段 | 类型 | 语义 |
|---|---|---|
| `RateLimitRate` | `float64` | 令牌补充速率（请求/秒）；≤0 或未设置 → 限流关闭 |
| `RateLimitBurst` | `int` | 桶容量（大小）；未设置时取 rate 四舍五入，最小 1 |

`DefaultConfig()` 中两字段默认值均为 0（关闭）。

**`main.go` loadConfig 读取逻辑：**
- `RATE_LIMIT_RATE`：`strconv.ParseFloat` 解析，解析失败或值 ≤ 0 → 视为关闭（保持 0）
- `RATE_LIMIT_BURST`：`strconv.Atoi` 解析，解析失败或值 ≤ 0 → 回退默认桶容量（rate 四舍五入，最小 1；rate 关闭时此字段无意义，保留 0）

### 2. 中间件 `middleware/rate_limit.go`

```go
// RateLimit 返回基于令牌桶的全局限流中间件。
// cfg.RateLimitRate <= 0 时返回 no-op（直接 c.Next()），router 可无条件挂载。
func RateLimit(cfg *shared.Config) gin.HandlerFunc {
    if cfg.RateLimitRate <= 0 {
        return func(c *gin.Context) { c.Next() }
    }
    burst := cfg.RateLimitBurst
    if burst <= 0 {
        burst = int(math.Round(cfg.RateLimitRate))
        if burst < 1 {
            burst = 1
        }
    }
    limiter := rate.NewLimiter(rate.Limit(cfg.RateLimitRate), burst)
    retryAfter := int(math.Ceil(1 / cfg.RateLimitRate))
    if retryAfter < 1 {
        retryAfter = 1
    }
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

要点：
- burst 回退逻辑（非法值回退默认）在中间件内兜底，保证 Config 未设置 Burst 时也能工作
- `limiter.Allow()` 每次请求消耗 1 个令牌
- `Retry-After` = `math.Ceil(1/rate)` 秒，至少 1

### 3. 错误码与响应

`shared/errors.go` 新增：

```go
CodeTooManyRequests = 1003 // 跟在 4xx 类错误码 1001/1002 之后
```

响应体通过 `shared.NewError(CodeTooManyRequests, "请求过于频繁，请稍后重试")` 生成标准 `{code, message}` JSON。

### 4. 路由挂载（依赖注入）

**`router.go` 重构：**
- 公开只读接口（news、projects、languages、stats、collect/status、briefs 的 GET）集中到 `public := v1.Group("")`，`public.Use(rateLimit)` 后挂载
- 管理接口 `admin` 组保持 `v1.Group("")` + `AdminAuth`，不挂载限流
- 健康检查 `/healthz`、`/ready` 保持挂载在 `/api/v1` 之外，不受限流
- `NewRouter(...)` 签名增加 `rateLimit gin.HandlerFunc` 参数

**`bootstrap/app.go`：**
- 构造 `rateLimitMW := middleware.RateLimit(cfg)` 并传入 `NewRouter`（第 7 步路由组装处）

## 错误处理

| 场景 | 行为 |
|---|---|
| 桶内令牌充足 | 请求正常通过 |
| 桶内令牌耗尽 | HTTP 429 + `{code: 1003, message: "请求过于频繁，请稍后重试"}` + `Retry-After` |
| `RATE_LIMIT_RATE` 未设置 / ≤0 / 非数字 | 中间件 no-op，全部放行 |
| `RATE_LIMIT_BURST` 未设置 / ≤0 / 非数字 | 桶容量回退为 rate 四舍五入，最小 1 |

## 测试策略

| 层 | 用例 |
|---|---|
| 中间件单测（`rate_limit_test.go`） | burst 内放行；超 burst 返回 429；`Retry-After` 存在且 ≥1；未配置时全部放行；429 响应体为 `{code:1003, message}` |
| config 解析测试 | env 读取正确映射；`RATE_LIMIT_RATE=0` 关闭；非法 BURST（非数字/≤0）回退默认 |
| 路由级测试 | 启用限流后公开接口（如 `GET /api/v1/news`）超限返回 429；`POST /api/v1/collect`、`/healthz`、`/ready` 高速请求不受限 |
| 质量门禁 | `go vet ./...`、`go build ./...`、`go test ./...` 全部通过 |

## 边界条件

- rate 为极小正值（如 0.1）时：burst 默认回退为 1；`Retry-After` 为 10 秒
- rate 为极大值时：`Retry-After` 取整为 1 秒（下限保护）
- 并发请求：`rate.Limiter` 协程安全，无锁竞争问题
- 启用限流时日志输出中间件初始化参数，便于排查误伤

## 风险与缓解

| 风险 | 缓解 |
|---|---|
| 全局单桶无法区分客户端，单用户打满影响所有用户 | 用户已确认全局单桶；`.env.example`/README 注明可通过调大 rate/burst 缓解 |
| 新增外部依赖 `golang.org/x/time` | 官方维护成熟库，API 稳定 |
| `Retry-After` 按速率取整，快速率下精度有限 | 至少 1 秒，满足基本客户端退避需求 |
| 限流可能误伤前端轮询 | 默认关闭，需显式配置才启用，部署方可按需调整参数 |
