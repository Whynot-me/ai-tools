## Context

后端是 Go + Gin 的 DDD 分层应用。当前路由在 `router.go` 中注册：全局挂载 CORS 中间件，`/api/v1` 下公开只读接口与管理接口（Bearer Token 鉴权）并存，健康检查在 `/api/v1` 之外。没有任何限流机制，公开接口可被无限制请求。

## Goals / Non-Goals

**Goals:**
- 基于令牌桶算法为公开 API 提供全局限流
- 桶容量（大小）与补充速率均可通过环境变量调节
- opt-in 启用，未配置时行为与现状完全一致
- 超限返回 429 + 统一 JSON 错误 + `Retry-After` 头

**Non-Goals:**
- 按 IP / 每客户端限流（本次为全局单桶）
- 管理接口与健康检查限流
- 分布式限流、持久化、限流管理界面
- 限流指标上报

## Decisions

### D1: 使用 `golang.org/x/time/rate` 实现令牌桶

标准库没有令牌桶实现。`golang.org/x/time/rate` 是 Go 社区事实标准的令牌桶实现（`rate.NewLimiter(rate.Limit(rps), burst)`），成熟稳定，底层为原子操作与协程安全，符合"不重复造轮子"。

- 备选：手写令牌桶（约 60 行）→ 被拒，需自行处理并发正确性与边界测试

### D2: 全局单例 limiter，禁用时挂载 no-op 中间件

在 `middleware` 包新增 `RateLimit(cfg *shared.Config) gin.HandlerFunc`：

- `cfg.RateLimitRate <= 0` 时返回 no-op 中间件（直接 `c.Next()`），router 可无条件挂载
- 启用时构造一个全局 `*rate.Limiter`，每个请求 `limiter.Allow()` 消耗 1 个令牌，不放行则 429

路由挂载方式：`/api/v1` 下将公开只读接口集中到一个 `public` 子组，仅该子组挂载 `RateLimit` 中间件，管理接口与健康检查保持不挂载。

### D3: 配置项 `RATE_LIMIT_RATE` + `RATE_LIMIT_BURST`

`Config` 新增两个字段（`main.go` loadConfig 读取 env）：

| 环境变量 | 类型 | 语义 | 默认 |
|---|---|---|---|
| `RATE_LIMIT_RATE` | float（请求/秒） | 令牌补充速率 | 空/0 → 限流关闭 |
| `RATE_LIMIT_BURST` | int | 桶容量（大小） | 未设置时取 rate 四舍五入，最小 1 |

- `RATE_LIMIT_RATE` 未设置或 ≤ 0 → 限流整体关闭（opt-in，兼容存量部署）
- `RATE_LIMIT_BURST` 非法（≤0 或非数字）→ 回退默认
- `RATE_LIMIT_RATE` 非法（非数字或 <0）→ 视为关闭

### D4: 429 响应与 Retry-After

- 状态码：`http.StatusTooManyRequests` (429)
- 响应体：`shared.NewError(code, "请求过于频繁，请稍后重试")`，统一 `{code, message}` JSON
- 新增错误码 `CodeTooManyRequests = 1003`（跟在现有 4xx 类错误码 1001/1002 之后）
- `Retry-After` 头：`math.Ceil(1/rate)` 秒（补充 1 个令牌所需时间，至少 1），告知客户端等待时间

### D5: 中间件位置与测试

- 新增 `middleware/rate_limit.go` + `middleware/rate_limit_test.go`
- 测试覆盖：burst 内放行、超 burst 拒绝 429、`Retry-After` 存在、禁用时全部放行、路由级挂载验证（公开接口受限 / 管理接口与健康检查不受限）

## Risks / Trade-offs

- [全局单桶无法区分客户端，单用户打满会影响所有用户] → 缓解：用户已明确选择全局单桶；文档注明可通过调大 burst/rate 缓解
- [新增外部依赖 `golang.org/x/time`] → 缓解：官方维护的成熟库，API 稳定
- [`Retry-After` 按速率取整，快速率下精度有限] → 缓解：至少 1 秒，满足基本客户端退避需求
- [限流触发可能误伤正常使用的前端轮询] → 缓解：默认关闭，需显式配置才启用，部署方可按需调整参数

## Migration Plan

无数据库 schema 变更。部署步骤：合并代码 → `go mod tidy` 拉取新依赖 → 按需在 `.env` 配置 `RATE_LIMIT_RATE`/`RATE_LIMIT_BURST`。回滚：移除 env 配置或回退代码版本即可，不配置即不限流。

## Open Questions

- 无（关键决策已通过需求澄清确认）
