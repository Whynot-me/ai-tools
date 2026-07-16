## Why

代码评审（code-review）发现项目中存在 3 个真实的 Bug，影响开发体验和运行稳定性：
- Mock 模式在前端默认配置下无法激活，导致开发时必须连接真实后端
- GitHub Trending 采集器在非预期 HTML 输入时会 panic 崩溃，导致整个采集流程中断
- Hacker News 采集器在故事获取失败时日志永远输出 ID=0，无法排查问题

这 3 个 Bug 修复成本极低（每个改动 1-3 行或同级 struct 调整），但各自都有可感知的危害。因此一次性修复。

## What Changes

- **#1 Mock 模式断路修复**（`frontend/composables/useApi.ts`）：将 `=== 'true'` 字符串严格比较改为兼容布尔值和字符串的比较，使默认未设环境变量时 Mock 模式正常激活
- **#2 parseNumber 空输入 panic 修复**（`backend/internal/infrastructure/collector/githubtrending/githubtrending.go`）：在 `strings.Fields(cleaned)[0]` 前增加空切片长度检查，非预期 HTML 结构不再导致进程崩溃
- **#3 HN 错误日志 ID 丢失修复**（`backend/internal/infrastructure/collector/hackernews/hackernews.go`）：给 `storyResult` 结构体增加 `id` 字段，goroutine 将捕获的 story ID 通过 channel 传递，日志输出真实 ID 而非字面量 `0`

## Capabilities

### New Capabilities

无。本次变更为纯缺陷修复，不引入新能力。

### Modified Capabilities

无。本次变更不涉及 spec 级别行为变化。

## Impact

| 文件 | 改动量 | 说明 |
|------|--------|------|
| `frontend/composables/useApi.ts` | 1 行 | 比较逻辑修正 |
| `backend/.../githubtrending.go` | 3 行 | 增加 nil guard |
| `backend/.../hackernews.go` | 略大 | struct 加字段 + 两处使用点 |
