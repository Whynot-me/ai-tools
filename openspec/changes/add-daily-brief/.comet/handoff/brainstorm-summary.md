# Brainstorm Summary

- Change: add-daily-brief
- Date: 2026-07-25

## 确认的技术方案

新增 `domain/brief/`（Brief 实体 + BriefRepository，不定义 BriefGenerator）+ `domain/llm/`（LLMPort 通用端口，brief 与 chat 共用，本期不合并 chat.LLMPort）。BriefService 直接依赖 LLMPort，复用 CollectService 的 atomic 并发锁模式。

LLM 实现 = 通用 OpenAI-compatible HTTP 客户端（标准库 net/http + encoding/json，无第三方 SDK），接任意兼容端点。独立定时任务 9:30（BRIEF_CRON_SPEC），与采集解耦。

content 格式 = 纯 Markdown。LLM prompt 输入 4 类×top10（每条 title+截断150字 summary），输出中文 Markdown 500-800 字。

失败处理 = 三态 generating/succeeded/failed，重试 3 次（5s/15s/45s），全败即 failed，不降级。定时任务仅跳过 succeeded，failed 和 generating 孤儿(>10min) 可重试覆盖。手动 regenerate 异步返回 202。

bootstrap：LLM 未配置时简报全链路不组装，BriefHandler enabled 标志返回 data:null，/ready 暴露 disabled。

## 关键取舍与风险

- 时区：新增 TIMEZONE 配置（默认 Asia/Shanghai），仓储用范围查询替代 ::date，顺带修 CountPublishedToday/CountCollectedToday 时区坑
- 仓储新增 ListByDate，不动现有 List（现有调用方零改动）
- domain/llm 与 chat.LLMPort 本期并存，后续 chat change 合并
- regenerate 本期不暴露前端 UI（无登录体系）
- 项目排序 stars_today DESC, stars DESC 兜底
- 简报 quality 靠人工反馈迭代，本期不调优 prompt

## 测试策略

单元测试：domain/brief 状态流转；infrastructure/llm mock httptest（请求/响应/超时/错误）；brief_repo + ListByDate 范围查询含时区边界；application/brief mock LLMPort+仓储验证成功/重试/全败/并发/无数据跳过/succeeded 跳过/孤儿覆盖/regenerate 覆盖；handler httptest + 鉴权 + enabled=false。
集成验证：配置 LLM Key 端到端、LLM 未配置跳过、cron/timezone 配置生效、regenerate 异步+409、前端联调、go vet/build。
不做真实 LLM 端到端测试（用 mock）；不引入前端单元测试框架。

## Spec Patch

已回写 delta spec：
1. 「简报已存在时定时任务跳过」细化为 4 个场景：succeeded 跳过 / failed 重试覆盖 / generating 孤儿(>10min) 覆盖 / generating 未超时跳过
2. 新增「时区统一配置」requirement（TIMEZONE + 范围查询 + 修 CountPublishedToday/CountCollectedToday）
3. 「采集 cron 可配置」修正为规范化重命名 + TIMEZONE 时区触发 + 向后兼容
4. 「手动重生成」补充异步 202 + 无数据 400 场景
