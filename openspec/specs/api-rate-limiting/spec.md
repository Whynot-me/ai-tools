# api-rate-limiting Specification

## Purpose
TBD - created by archiving change token-bucket-rate-limit. Update Purpose after archive.
## Requirements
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

