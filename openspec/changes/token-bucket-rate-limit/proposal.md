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
