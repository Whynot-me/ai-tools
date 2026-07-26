# Tasks — add-daily-brief

## 1. Domain 层：brief + llm 接口

- [x] 1.1 新建 `domain/brief/`：定义 `Brief` 实体（ID, Date, Content, Status, LLMProvider, ErrorMessage, GeneratedAt, CreatedAt, UpdatedAt）、`BriefRepository` 接口（FindByDate, FindToday, List, Upsert, UpdateStatus）、`BriefGenerator` 端口接口
- [x] 1.2 新建 `domain/llm/`：定义 `LLMPort` 接口（`Chat(ctx, req) (resp, err)`）、`LLMRequest`/`LLMResponse` 值对象
- [x] 1.3 domain 层单元测试：验证 Brief 状态流转（generating→succeeded/failed）逻辑

## 2. Infrastructure：LLM 占位实现

- [x] 2.1 新建 `infrastructure/llm/`：通用 OpenAI-compatible HTTP 实现（POST `/v1/chat/completions`，读 `LLM_BASE_URL`/`LLM_API_KEY`/`LLM_MODEL`/`LLM_TIMEOUT`）
- [x] 2.2 LLM 实现单元测试：mock HTTP server 验证请求构造、响应解析、超时、错误

## 3. Infrastructure：brief_repo + briefs 表

- [x] 3.1 新建 `infrastructure/persistence/postgres/brief_repo.go`：实现 `BriefRepository`，`Upsert` 用 `ON CONFLICT (date) DO UPDATE`
- [x] 3.2 `postgres/models.go` 新增 `briefModel` + `AutoMigrate` 注册 briefs 表（含 `UNIQUE(date)` 索引）
- [x] 3.3 brief_repo 单元测试：用 SQLite/测试 DB 验证 Upsert/FindToday/List/UpdateStatus

## 4. Application：BriefService

- [x] 4.1 新建 `application/brief/brief_service.go`：`GenerateDaily(ctx, date)`（读 4 类 top 10 → 构建 prompt → 调 LLMPort → 重试 3 次 → 存 brief）、`Regenerate(ctx, date)`、`GetToday`/`GetByDate`/`List`
- [x] 4.2 `BriefService` 内 atomic 并发锁（generating int32），与 CollectService 同模式
- [x] 4.3 top N 挑选逻辑：调 ArticleRepository.List（按 source 过滤）+ ProjectRepository.List（stars_today DESC）
- [x] 4.4 LLM prompt 模板：4 类标题+摘要输入，要求中文 Markdown 分类简报输出
- [x] 4.5 BriefService 单元测试：mock LLMPort + BriefRepository，验证成功/重试/全败/并发拒绝/无数据跳过

## 5. Shared：Config 可配置化

- [x] 5.1 `shared/config.go` 新增字段：`CollectCronSpec`（默认 `0 9 * * *`）、`BriefCronSpec`（默认 `30 9 * * *`）、`LLMProvider`/`LLMAPIKey`/`LLMBaseURL`/`LLMModel`/`LLMTimeout`
- [x] 5.2 `cmd/server/main.go` 加载新环境变量：`COLLECT_CRON_SPEC`/`BRIEF_CRON_SPEC`/`LLM_*`
- [x] 5.3 `.env.example` 更新新增环境变量及注释

## 6. Infrastructure：cron 双 job

- [x] 6.1 修改 `infrastructure/cron/scheduler.go`：采集 job 用 `cfg.CollectCronSpec` 替换写死值
- [x] 6.2 cron 新增简报 job：按 `cfg.BriefCronSpec` 调度 `BriefService.GenerateDaily`，启动前检查 `LLMAPIKey` 为空则跳过注册并日志警告
- [x] 6.3 简报 job 触发时检查当天采集是否完成（articles 数 > 0），未完成则跳过本轮

## 7. Interfaces/HTTP：handler + 路由

- [x] 7.1 新建 `interfaces/http/handler/brief.go`：`GetToday`/`GetByDate`/`List`（公开）、`Regenerate`（Bearer Token）
- [x] 7.2 `router.go` 注册新路由：`GET /api/v1/briefs/today`、`GET /api/v1/briefs`、`GET /api/v1/briefs/regenerate` 鉴权组
- [x] 7.3 handler 单元测试：httptest 各端点 + 鉴权

## 8. Bootstrap：DI 组装

- [x] 8.1 `bootstrap/app.go` 组装 LLM adapter → BriefService → BriefHandler，注入 cron 第二 job
- [x] 8.2 启动时检测 `LLMAPIKey` 为空 → 跳过简报相关组装但保留采集链路，日志警告

## 9. 前端：简报展示

- [x] 9.1 新增 `composables/useBrief`：对接 brief API（today/byDate/list）
- [x] 9.2 首页 `pages/index.vue` 置顶简报卡片组件（无简报时提示 + 原始列表不隐藏）
- [x] 9.3 新增 `pages/briefs/index.vue` 简报历史列表页 + `pages/briefs/[date].vue` 详情页（Markdown 渲染）
- [x] 9.4 `AppHeader` 加简报导航入口
- [x] 9.5 useMockData 补充简报 mock 数据，保证 mock 模式可用

## 10. 集成验证

- [x] 10.1 端到端：配置 LLM Key，启动后端，手动触发采集 → 等待 → 验证简报生成落库
- [x] 10.2 验证 LLM 未配置时简报 cron 跳过、采集正常、/ready 暴露状态
- [x] 10.3 验证 `COLLECT_CRON_SPEC`/`BRIEF_CRON_SPEC` 修改生效
- [x] 10.4 验证 regenerate 接口覆盖当天简报 + 并发生成返回 409
- [x] 10.5 前端联调：首页简报 + 历史页 + 详情页 Markdown 渲染
- [x] 10.6 `go vet ./...` + `go build ./...` 通过