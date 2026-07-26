# Brainstorm Summary

- Change: enrich-brief-items
- Date: 2026-07-26

## 确认的技术方案

修改 `buildPrompt()` 函数，在 prompt 数据中加入 `URL` 字段，要求 LLM 按 `N. [标题](URL) —— 摘要` 格式输出。编号按类别从 1 开始。前端 `marked` 渲染管线无需改动。

## 关键取舍与风险

- [低] LLM 偶尔不遵循格式 → 降级为纯文本，下次重生成自动修正
- [低] 旧数据无链接 → 正常显示，无 `<a>` 标签

## 测试策略

- 更新 `TestBuildPrompt_*` 断言检查新格式特征
- 新增 `TestBuildPrompt_URLIncluded` 验证 URL 嵌入
- Mock 数据同步更新

## Spec Patch

无。本 change 不涉及 spec 级功能变更。
