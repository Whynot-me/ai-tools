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
  5. 调 LLMPort.Chat，重试 3 次（指数退避 5s/15s/45s）
  6. 成功 → status=succeeded, content=LLM输出
     全败 → status=failed, error_message=最后错误
  7. 并发锁：复用 atomic 模式，防止同一天简报并发生成
```

**并发锁**：`BriefService` 内 `generating int32`，与 `CollectService` 同模式。手动重生成时若正在生成返回 409。

### D6：失败兜底与前端展示

- LLM 全败：brief 记录 `status=failed`，首页读当天 brief，若 failed 或不存在 → 展示「今日简报暂不可用」，原始新闻/项目列表正常
- 9:30 时当天无采集数据：简报任务跳过，不生成 `generating` 记录，下次定时再试；若到次日仍无数据则当天无简报

### D7：采集 cron 可配置化

`shared/config.go` 新增 `CollectCronSpec string`（默认 `0 9 * * *`，env `COLLECT_CRON_SPEC`）。`scheduler.go` 用 `cfg.CollectCronSpec` 替换写死值。`BRIEF_CRON_SPEC` 同理。两个 cron job 独立配置。

### D8：数据库表 `briefs`

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | |
| date | DATE NOT NULL UNIQUE | 简报日期，1 篇/天 |
| content | TEXT | 简报正文（Markdown） |
| status | VARCHAR(20) NOT NULL | generating / succeeded / failed |
| llm_provider | VARCHAR(50) | 使用的 LLM 供应商记录 |
| error_message | TEXT | 失败时填 |
| generated_at | TIMESTAMPTZ | 生成完成时间 |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

`UNIQUE(date)` 保证 1 篇/天；手动重生成时 UPDATE 同一行。

### D9：HTTP 接口

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | /api/v1/briefs/today | 无 | 取当天简报（无则返回 null data） |
| GET | /api/v1/briefs?date= | 无 | 取指定日期简报 |
| GET | /api/v1/briefs?page=&page_size= | 无 | 简报历史列表 |
| POST | /api/v1/briefs/regenerate?date= | Bearer Token | 按日期手动重生成 |

### D10：前端展示

- 首页置顶：当天简报卡片（4 类摘要），无简报时显示提示 + 仍展示原始列表
- 新增 `/briefs` 历史列表页 + `/briefs/[date]` 详情页
- 简报内容按 Markdown 渲染

## Risks / Trade-offs

- **[LLM 供应商未定]** → 通用 OpenAI-compatible HTTP 端口 + 占位实现，`LLM_BASE_URL`+`LLM_API_KEY`+`LLM_MODEL` 走 env，后续接真实供应商只改 infrastructure/llm 实现
- **[LLM 未配置时]** → 启动时检测 `LLM_API_KEY` 为空则跳过简报 cron job（类似 NewsAPI 无 Key 静默跳过模式），日志警告，/ready 暴露简报源状态
- **[简报质量不稳定]** → top N 挑选规则固定 + prompt 模板化，本期不调优；质量评估靠「我自己每天愿不愿意看」人工反馈，后续迭代
- **[LLM 调用耗时/超时]** → `LLM_TIMEOUT` 默认 60s，重试 3 次指数退避，cron job 异步不阻塞 HTTP
- **[cron 双 job 调度]** → 两个 job 独立 spec，简报 job 启动前检查采集是否已完成（当天 articles 数 > 0），未完成则跳过本轮等下次触发
- **[简报 date 时区]** → 用服务器本地日期（与采集 collected_at 一致），UTC 9:00 采集对应北京时间 17:00——需确认时区策略（见 Open Questions）
- **[domain/llm 与 chat.LLMPort 重复]** → 本期并存，后续 chat change 时合并，DEIGN.md 占位接口仅定义未实现，无运行时冲突

## Migration Plan

1. 新增 domain/brief + domain/llm 接口（不破坏现有）
2. 新增 infrastructure/llm 占位 + brief_repo + briefs 表 AutoMigrate
3. 新增 application/brief service + cron 第二 job
4. Config 新增字段，采集 cron 改可配置（向后兼容：默认值 = 原写死值）
5. 新增 HTTP handler + 前端页面
6. 无数据迁移（新表），回滚 = 删 briefs 表 + 移除新代码

## Open Questions

1. **时区**：采集 cron 用 UTC（DESIGN.md 写默认 UTC 09:00），简报 date 用哪个时区？建议统一用服务器本地日期，或新增 `TIMEZONE` 配置——留 design 后期 / verify 阶段确认
2. **LLM prompt 模板**：具体 prompt 工程留 build 阶段迭代，design 只定输入（4 类 top 10 标题+摘要）输出（中文 Markdown 分类简报）契约
3. **简报 content 格式**：Markdown 还是结构化 JSON（4 类分字段）？倾向 Markdown 简单，前端渲染——build 阶段定