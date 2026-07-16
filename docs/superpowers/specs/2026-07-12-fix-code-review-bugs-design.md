---
comet_change: fix-code-review-bugs
role: technical-design
canonical_spec: openspec
archived-with: 2026-07-13-fix-code-review-bugs
status: final
---

# 修复代码评审发现的三个 Bug

## 概述

基于代码评审结果，修复 3 个影响开发体验和运行稳定性的 Bug。均为单文件/单函数级别缺陷，不涉及架构或数据变更。

## 改动清单

### 1. 前端 Mock 模式断路

**文件**: `frontend/composables/useApi.ts`

**问题**: `=== 'true'` 字符串严格比较，当 `nuxt.config` 生成布尔值时永远返回 `false`。

**方案**: 用 `String(val) !== 'false'` 统一处理，兼容布尔值和字符串两种来源。

**风险**: 无。仅在开发 mock/real 切换路径生效。

### 2. parseNumber 空输入 panic

**文件**: `backend/internal/infrastructure/collector/githubtrending/githubtrending.go`

**问题**: `strings.Fields("")[0]` 在空输入时 panic。

**方案**: 先检查 len(fields)，为 0 时返回 0。

**风险**: 空输入返回 0，对应行 star 数暂失，不影响采集流程。

### 3. HN 错误日志 ID=0

**文件**: `backend/internal/infrastructure/collector/hackernews/hackernews.go`

**问题**: storyResult 未携带 ID 字段，错误日志永久输出字面量 0。

**方案**: struct 加 `id int` → goroutine 写入 `ch <- storyResult{id: id, ...}` → 日志用 `result.id`。

**风险**: 不改公共接口，不影响其他采集器。
