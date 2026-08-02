## 1. 依赖与配置

- [x] 1.1 添加 `golang.org/x/time` 依赖并更新 go.mod / go.sum
- [x] 1.2 `shared.Config` 新增 `RateLimitRate float64` 与 `RateLimitBurst int` 字段及默认值
- [x] 1.3 `main.go` loadConfig 读取 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST` 环境变量（含非法值回退逻辑）
- [x] 1.4 `shared/errors.go` 新增错误码 `CodeTooManyRequests = 1003`

## 2. 限流中间件

- [x] 2.1 实现 `middleware/rate_limit.go`：`RateLimit(cfg)` 根据配置构造全局 `rate.Limiter`，`RATE_LIMIT_RATE <= 0` 时返回 no-op 中间件
- [x] 2.2 实现超限响应：HTTP 429 + `shared.NewError` JSON + `Retry-After` 头（补充 1 令牌所需秒数向上取整，至少 1）

## 3. 路由挂载

- [x] 3.1 `router.go` 将公开只读接口集中到 public 子组并仅对该子组挂载 `RateLimit` 中间件；管理接口与健康检查不挂载
- [x] 3.2 调整 `bootstrap/app.go` 与 `NewRouter` 签名以传入 `*shared.Config`

## 4. 测试

- [ ] 4.1 `middleware/rate_limit_test.go`：桶容量内放行、超限 429、`Retry-After` 头存在、未配置时全部放行
- [ ] 4.2 config 解析测试：env 读取、`RATE_LIMIT_RATE=0` 关闭、非法 BURST 回退默认
- [ ] 4.3 路由级测试：公开接口受限流、管理接口与健康检查不受限流
- [ ] 4.4 `go vet ./...`、`go build ./...`、`go test ./...` 全部通过

## 5. 文档

- [ ] 5.1 `backend/.env.example` 补充 `RATE_LIMIT_RATE` / `RATE_LIMIT_BURST` 说明
- [ ] 5.2 README 补充限流功能说明
