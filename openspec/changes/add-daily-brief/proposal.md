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
- **配置/环境变量**：新增 `COLLECT_CRON_SPEC`、`BRIEF_CRON_SPEC`、`LLM_PROVIDER`、`LLM_API_KEY`、`LLM_MODEL`、`LLM_BASE_URL`、`LLM_TIMEOUT`