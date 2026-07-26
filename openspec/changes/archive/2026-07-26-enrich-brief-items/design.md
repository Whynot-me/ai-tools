## Context

当前 `buildPrompt()` 函数将文章和项目数据按 4 类组织后发送给 LLM，但不包含 URL 字段。LLM 输出自由格式的 Markdown 简报。用户希望每条内容有编号和可点击链接。

## Goals / Non-Goals

**Goals:**
- 简报每条内容显示序号（按类从 1 开始）
- 简报每条内容的标题可点击跳转到原文出处
- 仅修改 `buildPrompt()` 函数，不改渲染逻辑

**Non-Goals:**
- 不改变数据模型（Article/Project 已有 URL 字段）
- 不动前端渲染管线（marked + DOMPurify 自动处理 Markdown 链接）
- 不动 API 接口

## Decisions

| 决策 | 选项 | 选择 | 理由 |
|------|------|------|------|
| 实现方式 | A) 改 prompt / B) 前端解析结构化数据 | **A) 改 prompt** | 改动最小，一行前端代码不用动 |
| 编号方式 | A) 全局编号 / B) 按类编号 | **B) 按类编号** | 每类独立编号，阅读更自然 |
| 链接目标 | A) 外部原文 / B) 站内详情页 | **A) 外部原文** | 直达原始出处，信息完整 |
| 链接嵌入 | A) 在 prompt 数据中带 URL / B) 生成后 Regex 替换 | **A) prompt 带 URL** | LLM 直接输出规范 Markdown 链接，零后处理 |

## Risks / Trade-offs

- [低] LLM 偶尔不遵循格式 → 不影响渲染（降级为纯文本），下次重生成自动修正
- [低] 旧数据无链接 → 不报错，正常显示，仅无 `<a>` 标签
