# Brainstorm Summary

- Change: fix-code-review-bugs
- Date: 2026-07-12

## 确认的技术方案

三个独立的 Bug 修复，每个改动 1-3 行：

1. **Mock 模式断路修复**（`useApi.ts`）：将 `=== 'true'` 改为 `String(val) !== 'false'`
2. **parseNumber panic 修复**（`githubtrending.go`）：在 `Fields()[0]` 前加 `len(fields)==0` guard，返回 0
3. **HN 日志 ID 丢失修复**（`hackernews.go`）：`storyResult` 加 `id int` 字段，闭包写入，日志用 `result.id`

## 关键取舍与风险

- parseNumber 返回 0 是合理 fallback，不影响采集流程完整性
- HN struct 改动仅限 `storyResult`，不涉及公共接口

## 测试策略

- 前端：切 env 值验证 Mock 模式
- 后端：触发采集确认不 panic + 日志正确

## Spec Patch

无
