# Comet Design Handoff

- Change: enrich-brief-items
- Phase: design
- Mode: compact
- Context hash: 5804c9e13789ce98ef2cc4edc305f3ba8f06f5b85b71692240bd11dadba5bb25

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/enrich-brief-items/proposal.md

- Source: openspec/changes/enrich-brief-items/proposal.md
- Lines: 1-28
- SHA256: 3c43e72678e1758b5ec0e30978f19862b8257da973e3b6a448f6a2b27375a41a

```md
## Why

每日简报的每条内容目前没有编号和链接，用户无法快速定位和跳转到原始出处。通过在 LLM prompt 中嵌入序号和原文链接，让简报可读性和导航性更强。

## What Changes

- 修改 `buildPrompt()` 函数，为每条数据（文章/项目）加入 `URL` 字段
- 在 prompt 中为每条内容添加序号（按类别从 1 开始）
- 在 prompt 中要求 LLM 输出 `N. [标题](链接) —— 摘要` 格式
- 更新 mock 数据中的简报示例，反映新格式
- 更新单元测试断言，验证新格式

## Capabilities

### New Capabilities

无新增 capability。

### Modified Capabilities

无 spec 级功能变更。

## Impact

- `backend/internal/application/brief/brief_service.go` — `buildPrompt()` 函数修改
- `backend/internal/application/brief/brief_service_test.go` — Prompt 测试断言更新
- `frontend/composables/useMockData.ts` — Mock 简报内容更新
- 不需要改：数据模型、API 接口、前端组件、路由、LLM 调用链、渲染管道
```

## openspec/changes/enrich-brief-items/design.md

- Source: openspec/changes/enrich-brief-items/design.md
- Lines: 1-29
- SHA256: 6a79ea68ced93a262f362d26f4d9baf13c2cf6eba102d02b31d7181f07f8f116

```md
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
```

## openspec/changes/enrich-brief-items/tasks.md

- Source: openspec/changes/enrich-brief-items/tasks.md
- Lines: 1-20
- SHA256: 2402b0572c617867185bffb546359f64886996800e026815ca31d97bcdfaeb0d

```md
## 1. Prompt 格式改造

- [ ] 1.1 修改 `buildPrompt()`，在每条数据中嵌入 `URL` 字段
- [ ] 1.2 在 prompt 中加入序号输出指令和链接格式要求
- [ ] 1.3 验证 prompt 输出符合预期格式

## 2. 测试更新

- [ ] 2.1 更新 `TestBuildPrompt_FourCategories` 断言检查新格式
- [ ] 2.2 更新 `TestBuildPrompt_SummaryTruncated150Chars` 适配新格式
- [ ] 2.3 运行 `go test ./...` 确保全部通过

## 3. 前端 Mock 数据同步

- [ ] 3.1 更新 `useMockData.ts` 中的 mock brief 内容示例

## 4. 验证

- [ ] 4.1 启动后端 `go run ./cmd/server/` 确认无编译错误
- [ ] 4.2 启动前端确认简报渲染正常（Mock 模式）
```

