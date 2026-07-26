# daily-brief Specification

## Purpose
TBD - created by archiving change add-daily-brief. Update Purpose after archive.
## Requirements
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

### Requirement: 手动重生成简报
系统 SHALL 提供管理接口 `POST /api/v1/briefs/regenerate?date=`（Bearer Token 鉴权），按日期异步覆盖重新生成简报（立即返回 202，后台生成，前端轮询状态）。

#### Scenario: 手动重生成成功
- **WHEN** 管理员调用 regenerate 接口且当天有采集数据且无正在进行的生成
- **THEN** 系统返回 202，后台覆盖当天 brief 重新调 LLM 生成

#### Scenario: 重生成时正在生成
- **WHEN** 简报正在生成中（status=generating 且未超 10 分钟孤儿阈值）时调用 regenerate
- **THEN** 返回 409 Conflict（错误码 2001）

#### Scenario: 重生成时当天无采集数据
- **WHEN** 管理员调用 regenerate 接口但当天无采集数据
- **THEN** 返回 400（错误码 1001），提示当天无采集数据

### Requirement: 时区统一配置
系统 SHALL 新增 `TIMEZONE` 配置项（默认 `Asia/Shanghai`），应用层用此时区计算简报 date 与采集「当天」边界，仓储按显式 date 范围查询（`published_at >= start AND < end`），不依赖数据库服务器时区。现有 `CountPublishedToday`/`CountCollectedToday` 的 `::date = CURRENT_DATE` 依赖 DB 时区的实现 SHALL 改为应用时区范围查询。

#### Scenario: 简报与采集当天边界对齐
- **WHEN** 设置 `TIMEZONE=Asia/Shanghai` 且采集在 09:00(UTC+8) 触发、简报在 09:30(UTC+8) 触发
- **THEN** 简报读取的「当天」与采集写入的「当天」属同一日期，简报能读到当天采集的数据

#### Scenario: 部署到 UTC 时区数据库
- **WHEN** 数据库服务器时区为 UTC 但应用 `TIMEZONE=Asia/Shanghai`
- **THEN** 简报 date 与采集当天边界仍按 Asia/Shanghai 计算，不受 DB 时区影响

### Requirement: 采集 cron 可配置
系统 SHALL 将采集 cron spec 规范化为可配置项 `COLLECT_CRON_SPEC`（env，默认 `0 9 * * *`，向后兼容原 `CRON_SPEC`/`CronSpec` 默认值），与简报 cron `BRIEF_CRON_SPEC` 独立配置。两个 cron job 都使用 `TIMEZONE` 配置的时区触发。

#### Scenario: 修改采集时间
- **WHEN** 设置 `COLLECT_CRON_SPEC=0 10 * * *` 并重启
- **THEN** 采集任务按 10:00（TIMEZONE 时区）执行，简报任务仍按 09:30（除非也改）

#### Scenario: 默认值向后兼容
- **WHEN** 未设置 `COLLECT_CRON_SPEC`
- **THEN** 采集按默认 `0 9 * * *` 执行，与原行为一致

### Requirement: 简报前端展示
前端 SHALL 在首页置顶展示当天简报（无简报时显示提示并仍展示原始列表），并新增简报历史列表页与详情页，简报内容按 Markdown 渲染。

#### Scenario: 首页有当天简报
- **WHEN** 用户访问首页且当天简报 status=succeeded
- **THEN** 首页置顶展示简报卡片，卡片下方显示今日新闻/项目总数统计与「查看完整列表」入口，下方仍展示原始新闻/项目列表

#### Scenario: 首页无当天简报
- **WHEN** 用户访问首页且当天简报不存在或 failed
- **THEN** 首页展示「今日简报暂不可用」提示，原始列表正常展示

#### Scenario: 查看历史简报
- **WHEN** 用户访问 `/briefs` 列表页并点击某日期
- **THEN** 跳转 `/briefs/[date]` 详情页，按 Markdown 渲染该日简报

