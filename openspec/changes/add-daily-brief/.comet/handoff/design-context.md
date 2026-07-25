# Comet Design Handoff

- Change: add-daily-brief
- Phase: design
- Mode: compact
- Context hash: 5556f47bffbee0877c9d12dbc679eaa7394bfea0d51872fd60d7871c02ae1177

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/add-daily-brief/proposal.md

- Source: openspec/changes/add-daily-brief/proposal.md
- Lines: 1-32
- SHA256: a61dea8327c7b209c0c0d3b3377105411ec559ac46343ff877f2b1a6ea20d1de

```md
## Why

当前站点只做原始内容搬运（新闻标题 + 项目卡片），用户每天看到的是未加工的列表，缺乏粘性——「一次性看完就走」。要把站点从「自己本地用」演进为「给自己和别人用的网站」，第一步需让内容有加工价值：每日自动生成中文分类简报，让用户每天有理由打开。同时现有采集时间写死 9:00，需抽成可配置项以适应部署后的实际需要。

## What Changes

- 新增「每日分类简报」能力：独立定时任务（默认 9:30，cron spec 可配置）读取当天已采集的 articles/projects，按 4 类（行业动态 / 社区热议 / 论文速递 / 项目亮点）各取 top 10，调用 LLM 生成中文分类简报，1 篇/天，落库存储。
- 新增 domain 层通用 `LLMPort` 接口 + infrastructure 层占位实现（供应商未定，Key 走环境变量，后续可替换实现而不影响 domain/application）。
- 新增 brief bounded context：`Brief` 实体（含生成中/成功/失败状态生命周期）+ `BriefRepository` 接口 + `BriefGenerator` 端口。
- 新增前端首页置顶展示当天简报 + 简报历史查看页。
- 新增管理接口：按日期手动重新生成简报（覆盖当天，复用 LLM）。
- LLM 失败兜底：重试 3 次（指数退避），全败则静默标记失败，首页提示「今日简报暂不可用」，不阻塞原始列表展示。
- **采集时间可配置化**：现有 cron spec 从写死 9:00 改为配置项（`COLLECT_CRON_SPEC` 环境变量，默认 `0 9 * * *`），顺带纳入本 change。

## Capabilities

### New Capabilities
- `daily-brief`: 每日分类简报的生成、存储、展示与手动重生成；含 LLM 通用调用端口、失败兜底、采集时间可配置。

### Modified Capabilities
<!-- 无现有 spec 的 requirement 变更；bug-fixes spec 与本变更无关 -->

## Impact

- **后端 domain**：新增 `domain/brief/`（Brief 实体、BriefRepository、BriefGenerator、LLMPort 接口归属待 design 阶段定，倾向 LLM 端口独立于 brief context 以复用）
- **后端 application**：新增 `application/brief/`（BriefService：定时生成、手动重生成、查询列表/详情）
- **后端 infrastructure**：新增 `infrastructure/llm/`（LLMPort 占位实现 + 可配置供应商适配）、新增 `infrastructure/persistence/postgres/brief_repo.go` + briefs 表、修改 `infrastructure/cron/scheduler.go`（采集 cron 可配置 + 新增简报 cron 任务）
- **后端 interfaces/http**：新增简报查询 handler（公开）+ 简报重生成 handler（Bearer Token 鉴权）
- **后端 shared**：Config 新增 `BriefCronSpec`、`LLMProvider`、`LLMAPIKey`、`LLMModel`、`LLMTimeout` 等字段；`CollectCronSpec` 从写死改为可配置
- **前端**：首页置顶简报组件、新增简报详情/历史页、composables 对接
- **数据库**：新增 `briefs` 表（id, date, content, status, generated_at, error_message 等，schema 待 design 阶段定）
- **依赖**：可能新增 LLM SDK 依赖（待供应商定，本期先用通用 HTTP 占位）
- **配置/环境变量**：新增 `COLLECT_CRON_SPEC`、`BRIEF_CRON_SPEC`、`LLM_PROVIDER`、`LLM_API_KEY`、`LLM_MODEL`、`LLM_BASE_URL`、`LLM_TIMEOUT````

## openspec/changes/add-daily-brief/design.md

- Source: openspec/changes/add-daily-brief/design.md
- Lines: 1-151
- SHA256: e75a6aaa0075ca69505b2a2ad385bb6526c79f5a44710637bf6648e60eba6488

[TRUNCATED]

```md
# Design — add-daily-brief

## Context

当前站点（DESIGN.md 已实现部分）完成 content + collection 两个 bounded context，每日 9:00 定时采集新闻/项目落库，前端只读展示原始列表。要演进为「给别人用的网站」，第一步是让内容有加工粘性：每日中文分类简报。

现有架构约束：
- DDD 分层，domain 零外部依赖，依赖单向 `interfaces → application → domain ← infrastructure`
- 已预留 `domain/chat/LLMPort` 边界接口（未实现）
- 采集 cron spec 当前写死 `0 9 * * *`（`backend/internal/infrastructure/cron/scheduler.go`）
- `CollectService` 已有 `atomic` 锁防重复采集
- Config 在 `shared/config.go`，环境变量加载在 `cmd/server/main.go`

## Goals / Non-Goals

**Goals:**
- 每日自动生成中文分类简报（4 类 × top 10），1 篇/天，落库可查历史
- LLM 调用走通用端口，供应商可后接，Key 走环境变量
- 失败兜底：重试 3 次后静默，首页提示，不阻塞原始列表
- 采集 cron spec 从写死改为可配置（顺带纳入本 change）
- 管理接口可按日期手动重生成简报

**Non-Goals:**
- 不绑定具体 LLM 供应商（只留通用端口 + 占位实现）
- 不做 RAG / 站内搜索 / 向量检索
- 不做用户登录 / 收藏 / 偏好
- 不做邮件订阅推送
- 不做多语言简报
- 不做深度长文简报（γ 形态）
- 不修改现有采集器实现

## Decisions

### D1：新增 `domain/brief/` bounded context，而非并入 content

**选择**：新建 `domain/brief/`，含 `Brief` 实体、`BriefRepository`、`BriefGenerator` 端口。

**理由**：简报有独立生命周期（generating / succeeded / failed）和独立触发语义（定时生成 + 手动重生成），与 Article/Project 的「采集落库」语义不同。独立 context 也为后续「订阅推送」留扩展点。

**备选**：并入 `domain/content/`（简报也是一种内容）——拒绝，会让 content 承担两种生命周期语义。

### D2：LLM 端口独立为 `domain/llm/`，不复用 `chat.LLMPort`

**选择**：新建 `domain/llm/`，定义 `LLMPort` 接口 + `LLMRequest`/`LLMResponse` 值对象。`infrastructure/llm/` 提供占位实现（HTTP 通用 OpenAI-compatible chat completions 协议，`LLM_BASE_URL` 可指向任意兼容端点）。

**理由**：
- brief 不应依赖 chat context（brief 与 chat 是平行业务）
- 通用 OpenAI-compatible HTTP 协议可适配 OpenAI / DeepSeek / 通义 / 本地 vLLM / Ollama 等，供应商未定时最灵活
- 后续 chat context 实现时可复用同一 `LLMPort`，DESIGN.md 中 `chat.LLMPort` 占位将在后续 change 合并到 `domain/llm/`（本 change 不动 chat）

**备选**：复用 `chat.LLMPort`——拒绝，会让 brief 反向依赖 chat context；引入 LLM SDK——拒绝，供应商未定，先用通用 HTTP。

### D3：独立定时任务，默认 9:30，与采集解耦

**选择**：cron 新增第二个 job，`BRIEF_CRON_SPEC` 默认 `30 9 * * *`，读当天已落库数据生成简报。

**理由**：采集失败/延迟时不拖累简报；简报生成失败可独立重试；符合「稳扎稳打」的解耦原则。

**备选**：采集完顺带生成——拒绝，耦合两个生命周期；按需生成——拒绝，第一个访问者要等，体验差。

### D4：分类与 top N 挑选规则

**4 类切分**（按内容性质，非数据源）：
| 类别 | 数据来源 | top 10 排序 |
|------|---------|------------|
| 行业动态 | source=newsapi | published_at DESC |
| 社区热议 | source=hackernews | published_at DESC（HN points 无字段时回退时间） |
| 论文速递 | source=arxiv | published_at DESC |
| 项目亮点 | projects | stars_today DESC |

某类当天无数据则该类在简报中省略（不输出空类）。

### D5：简报生成流程与并发控制

```
BriefService.GenerateDaily(ctx, date)
  1. 检查当天 brief 是否已存在且 status=succeeded → 手动重生成时覆盖，定时任务时跳过
  2. 读当天 4 类 top 10（调 ArticleRepository.List / ProjectRepository.List）
  3. 构建 LLM prompt（4 类标题+摘要，要求中文分类简报输出）
  4. 创建 Brief 记录 status=generating
```

Full source: openspec/changes/add-daily-brief/design.md

## openspec/changes/add-daily-brief/tasks.md

- Source: openspec/changes/add-daily-brief/tasks.md
- Lines: 1-65
- SHA256: a418ee99ad740fc96cb6bbd10c858816cc2ba777d3c16a4effd7e81f28ae7797

```md
# Tasks — add-daily-brief

## 1. Domain 层：brief + llm 接口

- [ ] 1.1 新建 `domain/brief/`：定义 `Brief` 实体（ID, Date, Content, Status, LLMProvider, ErrorMessage, GeneratedAt, CreatedAt, UpdatedAt）、`BriefRepository` 接口（FindByDate, FindToday, List, Upsert, UpdateStatus）、`BriefGenerator` 端口接口
- [ ] 1.2 新建 `domain/llm/`：定义 `LLMPort` 接口（`Chat(ctx, req) (resp, err)`）、`LLMRequest`/`LLMResponse` 值对象
- [ ] 1.3 domain 层单元测试：验证 Brief 状态流转（generating→succeeded/failed）逻辑

## 2. Infrastructure：LLM 占位实现

- [ ] 2.1 新建 `infrastructure/llm/`：通用 OpenAI-compatible HTTP 实现（POST `/v1/chat/completions`，读 `LLM_BASE_URL`/`LLM_API_KEY`/`LLM_MODEL`/`LLM_TIMEOUT`）
- [ ] 2.2 LLM 实现单元测试：mock HTTP server 验证请求构造、响应解析、超时、错误

## 3. Infrastructure：brief_repo + briefs 表

- [ ] 3.1 新建 `infrastructure/persistence/postgres/brief_repo.go`：实现 `BriefRepository`，`Upsert` 用 `ON CONFLICT (date) DO UPDATE`
- [ ] 3.2 `postgres/models.go` 新增 `briefModel` + `AutoMigrate` 注册 briefs 表（含 `UNIQUE(date)` 索引）
- [ ] 3.3 brief_repo 单元测试：用 SQLite/测试 DB 验证 Upsert/FindToday/List/UpdateStatus

## 4. Application：BriefService

- [ ] 4.1 新建 `application/brief/brief_service.go`：`GenerateDaily(ctx, date)`（读 4 类 top 10 → 构建 prompt → 调 LLMPort → 重试 3 次 → 存 brief）、`Regenerate(ctx, date)`、`GetToday`/`GetByDate`/`List`
- [ ] 4.2 `BriefService` 内 atomic 并发锁（generating int32），与 CollectService 同模式
- [ ] 4.3 top N 挑选逻辑：调 ArticleRepository.List（按 source 过滤）+ ProjectRepository.List（stars_today DESC）
- [ ] 4.4 LLM prompt 模板：4 类标题+摘要输入，要求中文 Markdown 分类简报输出
- [ ] 4.5 BriefService 单元测试：mock LLMPort + BriefRepository，验证成功/重试/全败/并发拒绝/无数据跳过

## 5. Shared：Config 可配置化

- [ ] 5.1 `shared/config.go` 新增字段：`CollectCronSpec`（默认 `0 9 * * *`）、`BriefCronSpec`（默认 `30 9 * * *`）、`LLMProvider`/`LLMAPIKey`/`LLMBaseURL`/`LLMModel`/`LLMTimeout`
- [ ] 5.2 `cmd/server/main.go` 加载新环境变量：`COLLECT_CRON_SPEC`/`BRIEF_CRON_SPEC`/`LLM_*`
- [ ] 5.3 `.env.example` 更新新增环境变量及注释

## 6. Infrastructure：cron 双 job

- [ ] 6.1 修改 `infrastructure/cron/scheduler.go`：采集 job 用 `cfg.CollectCronSpec` 替换写死值
- [ ] 6.2 cron 新增简报 job：按 `cfg.BriefCronSpec` 调度 `BriefService.GenerateDaily`，启动前检查 `LLMAPIKey` 为空则跳过注册并日志警告
- [ ] 6.3 简报 job 触发时检查当天采集是否完成（articles 数 > 0），未完成则跳过本轮

## 7. Interfaces/HTTP：handler + 路由

- [ ] 7.1 新建 `interfaces/http/handler/brief.go`：`GetToday`/`GetByDate`/`List`（公开）、`Regenerate`（Bearer Token）
- [ ] 7.2 `router.go` 注册新路由：`GET /api/v1/briefs/today`、`GET /api/v1/briefs`、`GET /api/v1/briefs/regenerate` 鉴权组
- [ ] 7.3 handler 单元测试：httptest 各端点 + 鉴权

## 8. Bootstrap：DI 组装

- [ ] 8.1 `bootstrap/app.go` 组装 LLM adapter → BriefService → BriefHandler，注入 cron 第二 job
- [ ] 8.2 启动时检测 `LLMAPIKey` 为空 → 跳过简报相关组装但保留采集链路，日志警告

## 9. 前端：简报展示

- [ ] 9.1 新增 `composables/useBrief`：对接 brief API（today/byDate/list）
- [ ] 9.2 首页 `pages/index.vue` 置顶简报卡片组件（无简报时提示 + 原始列表不隐藏）
- [ ] 9.3 新增 `pages/briefs/index.vue` 简报历史列表页 + `pages/briefs/[date].vue` 详情页（Markdown 渲染）
- [ ] 9.4 `AppHeader` 加简报导航入口
- [ ] 9.5 useMockData 补充简报 mock 数据，保证 mock 模式可用

## 10. 集成验证

- [ ] 10.1 端到端：配置 LLM Key，启动后端，手动触发采集 → 等待 → 验证简报生成落库
- [ ] 10.2 验证 LLM 未配置时简报 cron 跳过、采集正常、/ready 暴露状态
- [ ] 10.3 验证 `COLLECT_CRON_SPEC`/`BRIEF_CRON_SPEC` 修改生效
- [ ] 10.4 验证 regenerate 接口覆盖当天简报 + 并发生成返回 409
- [ ] 10.5 前端联调：首页简报 + 历史页 + 详情页 Markdown 渲染
- [ ] 10.6 `go vet ./...` + `go build ./...` 通过```

## openspec/changes/add-daily-brief/specs/daily-brief/spec.md

- Source: openspec/changes/add-daily-brief/specs/daily-brief/spec.md
- Lines: 1-131
- SHA256: 64cd3b913edee1cb1d7a12a9e1d2e4a70cea7a58c75ef53998b81be0bb5881c3

[TRUNCATED]

```md
## ADDED Requirements

### Requirement: 每日分类简报自动生成
系统 SHALL 每日按配置的 cron 时间（默认 09:30，`BRIEF_CRON_SPEC` 可配置）自动生成一份中文分类简报，包含 4 类：行业动态、社区热议、论文速递、项目亮点。

#### Scenario: 采集已完成时正常生成
- **WHEN** 简报 cron 触发且当天 articles/projects 已落库
- **THEN** 系统读取当天 4 类各 top 10 数据，调用 LLM 生成中文分类简报，存入 briefs 表，status=succeeded

#### Scenario: 当天无采集数据时跳过
- **WHEN** 简报 cron 触发但当天 articles 数为 0
- **THEN** 系统跳过本次简报生成，不创建 generating 记录，等待下次触发

#### Scenario: 简报已 succeeded 时定时任务跳过
- **WHEN** 简报 cron 触发但当天 status=succeeded 的 brief 已存在
- **THEN** 系统跳过生成，不重复覆盖

#### Scenario: 简报 failed 时定时任务重试覆盖
- **WHEN** 简报 cron 触发且当天 brief 存在但 status=failed
- **THEN** 系统重新生成并覆盖该 brief（自动补救，无需人工）

#### Scenario: generating 孤儿被定时任务覆盖
- **WHEN** 简报 cron 触发且当天 brief status=generating 但 updated_at 距今超过 10 分钟
- **THEN** 系统视为上次生成崩溃的孤儿记录，重新生成并覆盖

#### Scenario: generating 未超时时定时任务跳过
- **WHEN** 简报 cron 触发且当天 brief status=generating 且 updated_at 距今不足 10 分钟
- **THEN** 系统视为正在生成，跳过本次触发

### Requirement: 分类与 top N 挑选规则
系统 SHALL 按 4 类切分简报数据，每类取 top 10 作为 LLM 输入：行业动态（source=newsapi，published_at DESC）、社区热议（source=hackernews，published_at DESC）、论文速递（source=arxiv，published_at DESC）、项目亮点（projects，stars_today DESC）。某类当天无数据时该类在简报中省略。简报定位为「今日精选」，top 10 之外的数据仍通过现有完整列表接口展示，不在简报中丢失。

#### Scenario: 某类无数据时省略
- **WHEN** 当天 arxiv 无采集数据
- **THEN** 生成的简报中不出现「论文速递」分类，其余类正常

#### Scenario: 项目按今日 Star 排序
- **WHEN** 读取项目亮点类 top 10
- **THEN** 按 stars_today 降序取前 10

#### Scenario: top 10 之外数据仍可访问
- **WHEN** 当天采集 50 条新闻但简报只基于 top 10 生成
- **THEN** 简报为精选摘要，首页下方完整新闻列表仍展示全部 50 条，简报不替代完整列表

### Requirement: LLM 通用调用端口
系统 SHALL 在 domain 层定义通用 `LLMPort` 接口，infrastructure 层提供 OpenAI-compatible HTTP 实现，通过 `LLM_BASE_URL`/`LLM_API_KEY`/`LLM_MODEL`/`LLM_TIMEOUT` 环境变量配置，供应商可在不改动 domain/application 的前提下替换。

#### Scenario: LLM 未配置时静默跳过
- **WHEN** `LLM_API_KEY` 为空
- **THEN** 简报 cron job 不启动，日志输出警告，/ready 暴露简报源状态为 disabled，其余功能不受影响

#### Scenario: 供应商替换
- **WHEN** 修改 `LLM_BASE_URL` 指向另一兼容端点
- **THEN** 简报生成走新端点，无需改动 domain/application 代码

### Requirement: 简报生成失败兜底
系统 SHALL 在 LLM 调用失败时重试 3 次（指数退避 5s/15s/45s），全部失败则将 brief 标记为 status=failed 并记录 error_message，不抛出异常影响其他功能。

#### Scenario: LLM 调用全部失败
- **WHEN** LLM 调用重试 3 次均失败
- **THEN** brief 记录 status=failed，error_message 填最后错误，首页展示「今日简报暂不可用」，原始新闻/项目列表正常展示

#### Scenario: LLM 首次失败重试后成功
- **WHEN** LLM 首次调用失败，第二次成功
- **THEN** brief 记录 status=succeeded，content 为第二次返回内容

### Requirement: 简报存储与历史查询
系统 SHALL 将每日简报存入 briefs 表（1 篇/天，UNIQUE(date)），支持查询当天、指定日期、历史列表。

#### Scenario: 查询当天简报
- **WHEN** 调用 `GET /api/v1/briefs/today`
- **THEN** 返回当天简报；当天无简报时 data 为 null

#### Scenario: 查询指定日期简报
- **WHEN** 调用 `GET /api/v1/briefs?date=2026-07-25`
- **THEN** 返回该日期简报；不存在时 data 为 null

#### Scenario: 查询简报历史列表
- **WHEN** 调用 `GET /api/v1/briefs?page=1&page_size=20`
- **THEN** 返回简报分页列表，按 date DESC 排序
```

Full source: openspec/changes/add-daily-brief/specs/daily-brief/spec.md

