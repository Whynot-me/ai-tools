# Brainstorm Summary

- Change: token-bucket-rate-limit
- Date: 2026-08-02

## 确认的技术方案

基于 `golang.org/x/time/rate` 的全局令牌桶限流，opt-in 启用，仅作用于公开只读接口。

1. **依赖与配置**：新增 `golang.org/x/time/rate`。`shared.Config` 新增 `RateLimitRate float64`（补充速率，请求/秒，≤0 视为关闭）与 `RateLimitBurst int`（桶容量，未设置时取 rate 四舍五入，最小 1）。`main.go` loadConfig 读取 `RATE_LIMIT_RATE`/`RATE_LIMIT_BURST`，非法值回退（RATE 非正/非数字 → 关闭；BURST 非正/非数字 → 回退默认）。
2. **中间件** `middleware/rate_limit.go`：`RateLimit(cfg *shared.Config) gin.HandlerFunc`。`RateLimitRate <= 0` 时返回 no-op（`c.Next()`）。启用时构造全局 `*rate.Limiter`，每请求 `limiter.Allow()` 消耗 1 令牌，不放行则 429。
3. **429 响应**：`shared.NewError(1003, "请求过于频繁，请稍后重试")`，统一 `{code, message}` JSON；新增错误码 `CodeTooManyRequests = 1003`；`Retry-After` 头 = `math.Ceil(1/rate)` 秒，至少 1。
4. **路由挂载（依赖注入）**：`router.go` 将公开只读接口（news、projects、languages、stats、collect/status、briefs）集中到 `public := v1.Group("")` 并挂载 RateLimit；管理接口（`POST /collect`、`POST /briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不挂载。`NewRouter(...)` 签名增加 `rateLimit gin.HandlerFunc` 参数，`bootstrap/app.go` 构造 `middleware.RateLimit(cfg)` 注入。

## 关键取舍与风险

- 全局单桶无法区分客户端，单用户打满影响所有用户 → 用户已确认全局单桶；文档注明可调大 rate/burst 缓解
- 新增外部依赖 `golang.org/x/time` → 官方维护成熟库，API 稳定
- `Retry-After` 按速率取整精度有限 → 至少 1 秒，满足基本客户端退避
- 限流可能误伤前端轮询 → 默认关闭，需显式配置才启用

## 测试策略

- 中间件单测：burst 内放行、超 burst 返回 429、`Retry-After` 存在且 ≥1、禁用时全部放行
- config 解析测试：env 读取、`RATE_LIMIT_RATE=0` 关闭、非法 BURST 回退默认
- 路由级测试：公开接口受限流、管理接口与健康检查不受限流
- `go vet ./...`、`go build ./...`、`go test ./...` 全部通过

## Spec Patch

无 — 现有 delta spec 5 个需求（限流 opt-in 启用、令牌桶参数可调节、超限请求返回 429 与 Retry-After、限流仅作用于公开接口、非法配置回退）已完整覆盖验收场景，无需回写。
