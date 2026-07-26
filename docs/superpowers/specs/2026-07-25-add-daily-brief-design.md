---
comet_change: add-daily-brief
role: technical-design
canonical_spec: openspec
archived-with: 2026-07-26-add-daily-brief
status: final
---

# Technical Design — add-daily-brief

> 本文档是 Comet Design 阶段产物，基于 OpenSpec delta spec（canonical）做深度技术设计。
> 需求事实源：`openspec/changes/add-daily-brief/specs/daily-brief/spec.md`
> 上游产物：`openspec/changes/add-daily-brief/proposal.md`、`design.md`、`tasks.md`

## Context

当前站点已完成 content + collection 两个 bounded context，每日定时采集新闻/项目落库，前端只读展示原始列表。本 change 新增「每日分类简报」能力，在采集链路之后新增 LLM 加工环节，让站点从「原始料搬运」升级为「加工后内容」。

现有代码关键事实（影响设计）：
- 采集 cron 已部分可配置：`shared.Config.CronSpec`（env `CRON_SPEC`），非完全写死。本 change 规范化重命名为 `CollectCronSpec` + 新增 `BriefCronSpec` 对称配置。
- `cron.Scheduler` 用 `cron.WithSeconds()`，spec 表达式 6 字段，`Start()` 内做 `"0 "+spec` 的 5→6 字段转换。
- `ArticleRepository.List` 无 date 过滤能力，需新增 `ListByDate`。
- `CountPublishedToday` 用 `published_at::date = CURRENT_DATE`，依赖 DB 服务器时区——存在时区坑，本 change 顺带修复。
- `bootstrap.Initialize` 已有 `NewsAPIKey == ""` 跳过采集器的模式，简报 LLM 未配置跳过复用此模式。
- `CollectService` 用 `atomic.CompareAndSwapInt32` 防重复采集，简报 `BriefService` 复用同模式。

## Goals / Non-Goals

**Goals:**
- 每日自动生成中文分类简报（4 类 × top 10），1 篇/天，落库可查历史
- LLM 调用走通用 `LLMPort`，供应商可后接，Key 走环境变量
- 失败兜底：重试 3 次后静默标记 failed，首页提示，不阻塞原始列表
- 采集 cron 规范化可配置 + 新增简报 cron + 统一时区配置
- 管理接口可按日期手动重生成简报（异步）

**Non-Goals:**
- 不绑定具体 LLM 供应商（通用 OpenAI-compatible HTTP 端口）
- 不做 RAG / 站内搜索 / 向量检索
- 不做用户登录 / 收藏 / 偏好
- 不做邮件订阅推送
- 不做多语言简报
- 不做深度长文简报（γ 形态）
- 不做降级简报（LLM 失败即 failed，不伪造内容）
- 不做 regenerate 前端 UI（本期只留 API，用户体系 change 再加）
- 不修改现有采集器实现
- 不合并 `chat.LLMPort`（本期与 `domain/llm/LLMPort` 并存，后续 chat change 合并）

## Decisions

### D1：新增 `domain/brief/` bounded context

新建 `domain/brief/`，含 `Brief` 实体、`BriefRepository` 接口、`BriefGenerator` 端口（brief 友好的端口：`Generate(ctx, prompt) (content, model, error)`，返回字符串内容与使用的模型名，便于上层语义聚焦）。`infrastructure/llm/` 提供 `LLMPort` 的 OpenAI-compatible HTTP 实现，并在 bootstrap 层加一个 `llmBriefGenerator` 适配器把 `LLMResponse` 转成 `BriefGenerator.Generate` 形态。

理由：简报有独立生命周期（generating/succeeded/failed）和独立触发语义（定时 + 手动重生成），与 Article/Project 的「采集落库」语义不同。独立 context 为后续「订阅推送」留扩展点。

### D2：LLM 端口独立为 `domain/llm/`

新建 `domain/llm/`，定义 `LLMPort` 接口 + `LLMRequest`/`LLMResponse`/`Message` 值对象。`infrastructure/llm/` 提供通用 OpenAI-compatible HTTP 实现（标准库 `net/http` + `encoding/json`，无第三方 SDK），通过 `LLM_BASE_URL`/`LLM_API_KEY`/`LLM_MODEL`/`LLM_TIMEOUT` 配置，可适配 OpenAI / DeepSeek / 通义 / vLLM / Ollama 等任意兼容端点。

理由：brief 不应依赖 chat context；通用 HTTP 协议是事实标准，供应商未定时最灵活；后续 chat context 可复用同一 `LLMPort`。本期不合并 `chat.LLMPort`，两者并存无运行时冲突（chat 仅占位未实现）。

### D3：独立定时任务，默认 9:30，与采集解耦

cron 新增第二个 job，`BRIEF_CRON_SPEC` 默认 `30 9 * * *`，读当天已落库数据生成简报。两个 job 独立配置，都用 `cfg.Timezone` 的 `time.Location`。

理由：采集失败/延迟时不拖累简报；简报生成失败可独立重试；解耦符合稳扎稳打原则。

### D4：时区统一——新增 `TIMEZONE` 配置 + 仓储范围查询

新增 `TIMEZONE` env（默认 `Asia/Shanghai`）。应用层用 `time.LoadLocation(cfg.Timezone)` 得到 `loc`，简报 date 和采集「当天」边界都用此 `loc` 算。

仓储 `ListByDate` 用**范围查询**而非 `::date`：
```go
start := time.Date(year, month, day, 0,0,0,0, loc)
end := start.Add(24*time.Hour)
// WHERE source=? AND published_at >= start AND published_at < end
```
完全脱离 DB 时区，只依赖应用 `cfg.Timezone`。顺带修复现有 `CountPublishedToday`/`CountCollectedToday` 的 `::date = CURRENT_DATE` 时区坑（改用范围查询 + 应用时区）。

理由：部署到云后 DB 时区可能 UTC，`::date = CURRENT_DATE` 会与用户感知的「今天」错位；现在规范化成本最低，且让简报和采集的「当天」严格对齐。

### D5：分类与 top N 挑选规则（简报 = 精选，非全量）

简报定位 = **今日精选 highlights**，不是全天全量摘要。4 类（按内容性质切分，非数据源），每类只取 top 10 喂 LLM：

| 类别 | 数据来源 | top 10 排序 |
|------|---------|------------|
| 行业动态 | source=newsapi | published_at DESC |
| 社区热议 | source=hackernews | published_at DESC |
| 论文速递 | source=arxiv | published_at DESC |
| 项目亮点 | projects | stars_today DESC, stars DESC 兜底 |

某类当天无数据则该类在简报中省略（不输出空类）。4 类全空则跳过生成（不写 brief）。

**top 10 之外的数据不丢失**：它们仍在首页下方的完整列表（现有 `/news`、`/projects` 接口，分页展示全部）。简报只是「今日最值得看的」精选摘要。

**消除"今天就这些"误解**：前端简报卡片下方规则化显示「今日共 N 条新闻 / M 个项目，查看完整列表 →」，N/M 复用现有 stats 接口数据（不调 LLM，零成本）。LLM prompt 要求开头/结尾点明「以上为今日精选」。

### D6：仓储新增 `ListByDate`，不动现有 `List`

```go
// domain/content/article.go ArticleRepository 新增
ListByDate(ctx, source, date string, limit int) ([]*Article, error)
// domain/content/project.go ProjectRepository 新增
ListByDate(ctx, date string, limit int) ([]*Project, error)
```
现有 `List` 签名不变，现有调用方零改动。`date` 为应用时区算出的 `YYYY-MM-DD`，仓储内部转范围查询。

### D7：content 格式 = 纯 Markdown

`briefs.content` 存 LLM 返回的 Markdown 全文。前端用 Markdown 渲染器（marked，build 阶段定具体库）。不存结构化 JSON——首页卡片渲染一段 Markdown 摘要即可，详情页渲染整篇。YAGNI：后续若需 4 类分卡片展示再加结构化字段。

### D8：LLM prompt 契约

输入：4 类 × top 10，每条 = title + 截断到 150 字的 summary，某类空则省略。
输出：中文 Markdown 分类简报，总长 500-800 字。
prompt 模板在 build 阶段迭代，本设计只定输入输出契约。

### D9：LLM 实现 = 通用 OpenAI-compatible HTTP 客户端

`infrastructure/llm/openaiCompatibleClient` 实现 `LLMPort`：
- `POST {LLM_BASE_URL}/v1/chat/completions`
- Header: `Authorization: Bearer {LLM_API_KEY}`
- Body: `{model, messages:[{role:"user",content:prompt}], temperature, max_tokens}`
- 解析 `choices[0].message.content`
- 超时 `LLM_TIMEOUT`（默认 60s），错误处理
- 标准库实现，无第三方 SDK

### D10：简报生成流程与并发控制

```
BriefService.GenerateDaily(ctx, date, isManual bool)
  1. atomic.CompareAndSwapInt32(&generating, 0, 1) → 失败返回 ErrBriefInProgress(409)
     defer 释放锁
  2. 查当天 brief: exists, status, updatedAt := repo.FindByDate(date)
     - 定时任务(isManual=false):
       exists && succeeded → 解锁, return (跳过)
       exists && generating && updatedAt > now-10min → 解锁, return (正在生成)
       exists && generating && updatedAt <= now-10min → 视为孤儿, 允许覆盖
       exists && failed → 允许覆盖重试
     - 手动重生成(isManual=true):
       exists && generating && updatedAt > now-10min → 解锁, return 409
       其余 → 无条件覆盖
  3. 读 4 类 top 10 (ListByDate)，全空 → 解锁, return (无数据跳过, 不写 brief)
  4. 构建 prompt (D8)
  5. Upsert brief: status=generating, date=today
  6. 调 LLMPort.Chat, 重试 3 次 (5s/15s/45s 指数退避)
     成功 → status=succeeded, content, llm_provider, generated_at
     全败 → status=failed, error_message, generated_at
  7. repo.UpdateStatus(brief) → 解锁, return
```

并发锁：`BriefService` 内 `generating int32`，与 `CollectService` 同模式。4 次仓储查询本期串行（单用户场景足够）。

### D11：失败处理 = 三态，不降级

`generating` / `succeeded` / `failed`。LLM 重试 3 次全败即 `failed`，不伪造降级简报（用户看原始列表已有标题，降级价值有限且复杂化状态机）。

### D12：bootstrap 组装与 LLM 未配置处理

复用现有 `NewsAPIKey == ""` 跳过模式：
- `LLMAPIKey == ""` → 不创建 LLM adapter，不创建 BriefService（或创建但 GenerateDaily 直接返回 ErrLLMNotConfigured），cron 不注册简报 job
- `BriefHandler` 仍注册，用 `enabled bool` 标志，未启用时返回 `data:null` + 日志，不返回 500
- `/ready` 暴露 brief 状态（disabled）

### D13：HTTP 接口

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | /api/v1/briefs/today | 无 | 当天简报，无则 data:null |
| GET | /api/v1/briefs?date= | 无 | 指定日期简报，无则 data:null |
| GET | /api/v1/briefs?page=&page_size= | 无 | 历史列表，date DESC |
| POST | /api/v1/briefs/regenerate?date= | Bearer | 异步重生成，返回 202 |

regenerate **异步**（复用采集 202 模式）：立即返回 202 + date，后台 goroutine 生成，前端轮询 `GET /briefs?date=` 看 status。正在生成返回 409（错误码 2001）。当天无采集数据返回 400（错误码 1001）。LLM 未配置归入 `data:null` + 日志，不单独加错误码。

### D14：数据库表 `briefs`

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | |
| date | DATE NOT NULL UNIQUE | 简报日期，1 篇/天 |
| content | TEXT | Markdown 正文，generating 时为空 |
| status | VARCHAR(20) NOT NULL | generating/succeeded/failed |
| llm_provider | VARCHAR(50) | 供应商记录 |
| error_message | TEXT | failed 时填 |
| generated_at | TIMESTAMPTZ | 生成完成时间 |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

`UNIQUE(date)` 保证 1 篇/天；`Upsert` 用 `ON CONFLICT (date) DO UPDATE`（覆盖重生成）。

### D15：前端展示

- `composables/useBrief.ts`：对接 brief API，mock 模式走 `useMockData`
- `pages/index.vue`：顶部置顶 `<BriefCard>`，有简报渲染 Markdown 摘要 + 查看链接，无/failed 显示提示条，下方原始列表不变
- `pages/briefs/index.vue`：历史列表（分页，每条日期+状态+预览）
- `pages/briefs/[date].vue`：详情页，Markdown 渲染
- `components/BriefCard.vue`：首页置顶卡片
- `components/AppHeader.vue`：导航加「每日简报」入口
- `useMockData.ts`：补 brief mock（当天 + 一条历史）
- Markdown 渲染用 marked（轻量），build 阶段定具体库
- regenerate 本期不暴露前端 UI（管理接口，无登录体系）

## Risks / Trade-offs

- **[LLM 供应商未定]** → 通用 OpenAI-compatible HTTP 客户端，env 切换，不改 domain/application
- **[LLM 未配置]** → bootstrap 全链路不组装，BriefHandler enabled 标志，/ready 暴露 disabled
- **[简报质量]** → prompt 模板化 + 摘要截断 150 字 + 输出 500-800 字，本期不调优，靠人工反馈迭代
- **[LLM 耗时/超时]** → LLM_TIMEOUT 默认 60s，重试 3 次指数退避，cron 异步不阻塞 HTTP
- **[时区坑]** → 新增 TIMEZONE 配置，仓储用范围查询替代 ::date，顺带修 CountPublishedToday/CountCollectedToday
- **[generating 孤儿]** → >10min 视为孤儿，定时任务可覆盖
- **[domain/llm 与 chat.LLMPort 重复]** → 本期并存，后续 chat change 合并，无运行时冲突
- **[cron 双 job 调度]** → 独立 spec，简报 job 触发时检查当天采集数据，未完成跳过本轮
- **[regenerate 无前端 UI]** → 本期只留 API，用户体系 change 再加 UI

## Migration Plan

1. 新增 `domain/brief/` + `domain/llm/` 接口（不破坏现有）
2. 新增 `infrastructure/llm/` 通用 HTTP 客户端 + `brief_repo.go` + briefs 表 AutoMigrate
3. 仓储新增 `ListByDate`；顺带修 `CountPublishedToday`/`CountCollectedToday` 时区（范围查询）
4. 新增 `application/brief/BriefService` + cron 第二 job
5. Config 新增字段 + 重命名 `CronSpec`→`CollectCronSpec`（默认值不变，向后兼容）
6. 新增 HTTP handler + 前端页面
7. 无数据迁移（新表），回滚 = 删 briefs 表 + 移除新代码

## Open Questions

- LLM prompt 具体模板：build 阶段迭代，本设计只定输入输出契约
- Markdown 渲染库选择：build 阶段定（倾向 marked）
- 时区配置默认值 `Asia/Shanghai`：假设面向中文用户，部署海外时改 env 即可
