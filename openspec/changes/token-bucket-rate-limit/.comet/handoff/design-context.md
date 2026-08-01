# Comet Design Handoff

- Change: token-bucket-rate-limit
- Phase: design
- Mode: compact
- Context hash: 511421d83e518e48b152863671263b98b6f311b03181b2a1a8603097be7c48f9

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/token-bucket-rate-limit/proposal.md

- Source: openspec/changes/token-bucket-rate-limit/proposal.md
- Lines: 1-30
- SHA256: a8c3c61d617f6441f080f13723d7908770d0c2822c96a4ea6b3ded94c3f15da0

```md
## Why

后端公开 API 目前没有任何限流保护，单个客户端可无限量请求，存在被滥用导致服务过载的风险。需要一个基于令牌桶算法的限流能力，桶容量（大小）与补充速率均可配置，以低成本为公开接口提供基础保护。

## What Changes

- 新增依赖 `golang.org/x/time/rate`，基于令牌桶算法实现全局限流中间件
- 新增配置项 `RATE_LIMIT_RATE`（补充速率，单位 请求/秒）与 `RATE_LIMIT_BURST`（桶容量，即桶大小）
- 限流为 opt-in：未设置 `RATE_LIMIT_RATE` 时中间件不生效，存量部署行为不变
- 限流作用于 `/api/v1` 下的公开只读接口（news、projects、languages、stats、collect/status、briefs）
- 管理接口（`POST /collect`、`POST /briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不受限流影响
- 超限请求返回 HTTP 429，响应为标准 `{code, message}` JSON 错误，并附带 `Retry-After` 响应头
- `.env.example` 与 README 补充限流配置说明

## Capabilities

### New Capabilities

- `api-rate-limiting`: 公开 API 的全局令牌桶限流能力，含 opt-in 配置、429 响应与 Retry-After 头

### Modified Capabilities

<!-- 无既有 spec 的需求变更 -->

## Impact

- **代码**：`backend/internal/interfaces/http/middleware/`（新增限流中间件）、`backend/internal/interfaces/http/router.go`（挂载中间件）、`backend/internal/shared/config.go`（新增配置字段）、`backend/cmd/server/main.go`（读取 env）、`backend/internal/shared/errors.go`（新增 429 错误码）
- **依赖**：新增 `golang.org/x/time`
- **配置**：新增 `RATE_LIMIT_RATE`、`RATE_LIMIT_BURST` 环境变量
- **文档**：`backend/.env.example`、README
```

## openspec/changes/token-bucket-rate-limit/design.md

- Source: openspec/changes/token-bucket-rate-limit/design.md
- Lines: 1-74
- SHA256: 8c595e9714605539598993dd4d55e3d0a49081cf6535914fe14c3532db6d0430

```md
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
```

## openspec/changes/token-bucket-rate-limit/tasks.md

- Source: openspec/changes/token-bucket-rate-limit/tasks.md
- Lines: 1-28
- SHA256: 045af9ea4412abcb91e24211d6d4217144afb0d82d9f1ef75bb9e8f092db6ced

```md
## 1. 依赖与配置

- [ ] 1.1 添加 `golang.org/x/time` 依赖并更新 go.mod / go.sum
- [ ] 1.2 `shared.Config` 新增 `RateLimitRate float64` 与 `RateLimitBurst int` 字段及默认值
- [ ] 1.3 `main.go` loadConfig 读取 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST` 环境变量（含非法值回退逻辑）
- [ ] 1.4 `shared/errors.go` 新增错误码 `CodeTooManyRequests = 1003`

## 2. 限流中间件

- [ ] 2.1 实现 `middleware/rate_limit.go`：`RateLimit(cfg)` 根据配置构造全局 `rate.Limiter`，`RATE_LIMIT_RATE <= 0` 时返回 no-op 中间件
- [ ] 2.2 实现超限响应：HTTP 429 + `shared.NewError` JSON + `Retry-After` 头（补充 1 令牌所需秒数向上取整，至少 1）

## 3. 路由挂载

- [ ] 3.1 `router.go` 将公开只读接口集中到 public 子组并仅对该子组挂载 `RateLimit` 中间件；管理接口与健康检查不挂载
- [ ] 3.2 调整 `bootstrap/app.go` 与 `NewRouter` 签名以传入 `*shared.Config`

## 4. 测试

- [ ] 4.1 `middleware/rate_limit_test.go`：桶容量内放行、超限 429、`Retry-After` 头存在、未配置时全部放行
- [ ] 4.2 config 解析测试：env 读取、`RATE_LIMIT_RATE=0` 关闭、非法 BURST 回退默认
- [ ] 4.3 路由级测试：公开接口受限流、管理接口与健康检查不受限流
- [ ] 4.4 `go vet ./...`、`go build ./...`、`go test ./...` 全部通过

## 5. 文档

- [ ] 5.1 `backend/.env.example` 补充 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST` 说明
- [ ] 5.2 README 补充限流功能说明
```

## openspec/changes/token-bucket-rate-limit/specs/api-rate-limiting/spec.md

- Source: openspec/changes/token-bucket-rate-limit/specs/api-rate-limiting/spec.md
- Lines: 1-76
- SHA256: 6a0e1c8d88f7f486e529728010bbc66f6f66091cba67ca1f4fc46f9899086144

```md
## ADDED Requirements

### Requirement: 限流 opt-in 启用

系统 SHALL 基于令牌桶算法为公开 API 提供限流，且默认不启用。未设置 `RATE_LIMIT_RATE` 环境变量时，限流中间件 MUST NOT 拒绝任何请求，服务行为与未引入限流时一致；设置 `RATE_LIMIT_RATE` 后才启用限流。

#### Scenario: 未配置时全部放行

- **WHEN** 服务未设置 `RATE_LIMIT_RATE` 环境变量，客户端连续快速请求公开接口
- **THEN** 所有请求均正常处理，不返回 429

#### Scenario: 配置后启用限流

- **WHEN** 服务设置 `RATE_LIMIT_RATE` 且 `RATE_LIMIT_BURST` 后，客户端请求频率超过桶容量
- **THEN** 超限请求返回 HTTP 429

### Requirement: 令牌桶参数可调节

系统 SHALL 支持通过环境变量调节令牌桶的补充速率与桶容量（大小）。`RATE_LIMIT_RATE`（单位：请求/秒）控制令牌补充速率，`RATE_LIMIT_BURST` 控制桶容量即允许的瞬时突发请求数。`RATE_LIMIT_BURST` 未设置时，系统 SHALL 使用 `RATE_LIMIT_RATE` 四舍五入后的值作为桶容量，且至少为 1。

#### Scenario: 桶容量内请求立即放行

- **WHEN** 客户端发起不超过 `RATE_LIMIT_BURST` 数量的请求且桶内有足够令牌
- **THEN** 所有请求立即放行，无额外延迟

#### Scenario: 未设置 BURST 时使用 RATE 作为桶容量

- **WHEN** 仅设置 `RATE_LIMIT_RATE=10` 而未设置 `RATE_LIMIT_BURST`
- **THEN** 桶容量为 10，单次突发可立即通过 10 个请求

### Requirement: 超限请求返回 429 与 Retry-After

系统 SHALL 对桶内令牌耗尽的请求返回 HTTP 429（Too Many Requests）。响应体 MUST 为统一 `{code, message}` JSON 错误格式。响应 MUST 附带 `Retry-After` 头，其值以秒为单位，为补充 1 个令牌所需时间的向上取整，且至少为 1。

#### Scenario: 桶耗尽返回 429

- **WHEN** 桶内令牌耗尽后客户端继续发起请求
- **THEN** 请求返回 HTTP 429，响应体为 `{"code": 1003, "message": "请求过于频繁，请稍后重试"}`

#### Scenario: 429 响应携带 Retry-After 头

- **WHEN** 请求被限流返回 429
- **THEN** 响应携带 `Retry-After` 头，其整数值不小于 1

### Requirement: 限流仅作用于公开接口

系统 SHALL 仅对 `/api/v1` 下的公开只读接口（news、projects、languages、stats、collect/status、briefs）应用限流。管理接口（`POST /collect`、`POST /briefs/regenerate`）与健康检查接口（`/healthz`、`/ready`）MUST NOT 被限流。

#### Scenario: 公开接口被限流

- **WHEN** 启用限流后客户端高速请求 `GET /api/v1/news`
- **THEN** 超过桶容量的请求返回 HTTP 429

#### Scenario: 管理接口不受限流

- **WHEN** 启用限流后携带有效 Bearer Token 调用 `POST /api/v1/collect`
- **THEN** 请求不会被限流拒绝，按既有鉴权与业务逻辑处理

#### Scenario: 健康检查不受限流

- **WHEN** 启用限流后客户端高速请求 `/healthz` 或 `/ready`
- **THEN** 所有健康检查请求均正常响应，不返回 429

### Requirement: 非法配置回退

系统 SHALL 在配置非法时安全回退。`RATE_LIMIT_RATE` 为非正数或非数字时，系统 SHALL 视为限流关闭。`RATE_LIMIT_BURST` 为非正数或非数字时，系统 SHALL 回退到默认桶容量（rate 四舍五入，至少 1）。

#### Scenario: RATE 置 0 关闭限流

- **WHEN** 设置 `RATE_LIMIT_RATE=0`
- **THEN** 限流关闭，所有公开接口请求正常处理

#### Scenario: 非法 BURST 回退默认

- **WHEN** 设置 `RATE_LIMIT_RATE=10` 且 `RATE_LIMIT_BURST=abc`（非数字）
- **THEN** 限流启用，桶容量回退为 10
```

