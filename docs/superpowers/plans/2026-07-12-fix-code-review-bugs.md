---
change: fix-code-review-bugs
design-doc: docs/superpowers/specs/2026-07-12-fix-code-review-bugs-design.md
base-ref: e3b9f591fffbe1d4553d2a6424727be461698077
archived-with: 2026-07-13-fix-code-review-bugs
---

# 实施计划：修复代码评审发现的三个 Bug

## 任务列表

### 1. 修复前端 Mock 模式

**文件**: `frontend/composables/useApi.ts`
**改动**: 第 6 行 `=== 'true'` → `String(config.public.useMock) !== 'false'`
**验证**: 重启前端 dev server，不设 env var 时确认 Mock 数据正常渲染

### 2. 修复 parseNumber panic

**文件**: `backend/internal/infrastructure/collector/githubtrending/githubtrending.go`
**改动**: 第 216 行前后增加 len(fields) guard，空输入时返回 0
**验证**: `go build ./...` 通过

### 3. 修复 HN 错误日志 ID

**文件**: `backend/internal/infrastructure/collector/hackernews/hackernews.go`
**改动**:
- `storyResult` 结构体增加 `id int` 字段
- goroutine 处写入 `ch <- storyResult{id: id, ...}`
- 第 67 行 `%d` 参数从 `0` 改为 `result.id`
**验证**: `go build ./...` 通过

### 4. 验证

- 重启后端，触发采集，确认无 panic 且日志正确
- 重启前端确认 Mock 模式生效
