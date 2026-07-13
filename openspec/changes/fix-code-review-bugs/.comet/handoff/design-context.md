# Comet Design Handoff

- Change: fix-code-review-bugs
- Phase: design
- Mode: compact
- Context hash: 2a3a912c5517a13d14f00afb5e2fe6fc4d48752c3f8e1f3329a6e68941fc6160

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/fix-code-review-bugs/proposal.md

- Source: openspec/changes/fix-code-review-bugs/proposal.md
- Lines: 1-32
- SHA256: 117c3d0aed8800026636bc33ccc046177124edd66873161c3b977c87f9e7dc7a

```md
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
```

## openspec/changes/fix-code-review-bugs/design.md

- Source: openspec/changes/fix-code-review-bugs/design.md
- Lines: 1-29
- SHA256: c386ee424db67ae5a34406dc24dd84e0d18922131ed13ef33017851e7e7cb97d

```md
## Context

代码评审发现 3 个 Bug，均为单文件/单函数级别缺陷，不涉及架构变更、数据库变更或新增依赖。每个 Bug 的修复方案独立且直球。

## Goals / Non-Goals

**Goals:**
- 修复 Mock 模式在前端默认配置下无法激活的问题
- 消除 GitHub Trending HTML 解析过程中因空字符串导致 panic 的风险
- 让 Hacker News 采集失败日志携带真实 story ID

**Non-Goals:**
- 不修 #4~#8 的次要问题（BatchUpsert 语义、CORS 硬编码等）
- 不改数据库 schema 或新增依赖
- 不改架构分层或接口定义

## Decisions

| 决策 | 方案 | 理由 |
|------|------|------|
| Mock 模式比较方式 | `String(config.public.useMock) !== 'false'` | 兼容环境变量字符串和 nuxt.config 布尔值两种来源 |
| parseNumber guard | 在 `len(fields)==0` 时返回 0 | 与现有 `n, _ := strconv.Atoi("")` 返回 0 的行为一致 |
| HN storyResult 结构 | 加 `id int` 字段，goroutine 写入 | 最小侵入改动，不改变外部接口 |
| 所有修复一次性提交 | 一个 commit | 同一来源（评审报告）、互不依赖 |

## Risks / Trade-offs

- **parseNumber 返回 0 是合理 fallback**：之前空字符串会 panic，现在返回 0，采集流程继续。极端情况下该条项目的 stars/stars_today 为 0，但项目记录会被正确保留
- **HN struct 改动最小化**：没有改 `storyResult` 之外的公共接口，不会影响其他采集器
```

## openspec/changes/fix-code-review-bugs/tasks.md

- Source: openspec/changes/fix-code-review-bugs/tasks.md
- Lines: 1-13
- SHA256: 35a084fdae4bc0c6d6c6a4770a263b80eb22f1c930ea04fa89741625b631511a

```md
## 1. Frontend Bug Fix

- [ ] 1.1 Fix mock mode boolean comparison in `useApi.ts` — replace `=== 'true'` with `String(config.public.useMock) !== 'false'`

## 2. Backend Bug Fixes

- [ ] 2.1 Fix `parseNumber` panic in `githubtrending.go` — add length guard before indexing `strings.Fields`
- [ ] 2.2 Fix HN error log ID in `hackernews.go` — add `id` field to `storyResult` struct, write captured ID from goroutine, log actual ID on failure

## 3. Verify

- [ ] 3.1 Restart backend and trigger collection — confirm no panic, confirm HN and GitHub Trending work
- [ ] 3.2 Restart frontend without env var — confirm mock mode works
```

## openspec/changes/fix-code-review-bugs/specs/bug-fixes/spec.md

- Source: openspec/changes/fix-code-review-bugs/specs/bug-fixes/spec.md
- Lines: 1-38
- SHA256: 07458b788af4812a6e702a29fe10c57d9759aebc8d688efe34d4d107de0ab100

```md
## ADDED Requirements

### Requirement: Mock mode auto-detection
The frontend SHALL correctly detect whether to use mock mode regardless of whether the NUXT_PUBLIC_USE_MOCK environment variable is set or unset, and regardless of its type (boolean from nuxt.config or string from env).

#### Scenario: No env var set
- **WHEN** `NUXT_PUBLIC_USE_MOCK` is not set in environment
- **THEN** mock mode SHALL be active (`useMock === true`)

#### Scenario: Env var set to true
- **WHEN** `NUXT_PUBLIC_USE_MOCK=true` is set
- **THEN** mock mode SHALL be active

#### Scenario: Env var set to false
- **WHEN** `NUXT_PUBLIC_USE_MOCK=false` is set
- **THEN** mock mode SHALL NOT be active (real API mode)

### Requirement: Parse number resilience
The GitHub Trending collector SHALL gracefully handle empty or whitespace-only text when parsing numeric fields (stars, forks, stars today).

#### Scenario: Empty text
- **WHEN** the HTML parser encounters an empty text node in a numeric field
- **THEN** the parser SHALL return 0 instead of panicking with index out of range

#### Scenario: Whitespace-only text
- **WHEN** the HTML parser encounters whitespace-only text in a numeric field
- **THEN** the parser SHALL return 0 instead of panicking

### Requirement: Story ID in error logs
The Hacker News collector SHALL include the actual story ID in error logs when a story fetch fails.

#### Scenario: Fetch failure
- **WHEN** `fetchStory` returns an error for a specific story ID
- **THEN** the error log SHALL contain that story ID rather than a placeholder 0

#### Scenario: Successful fetch
- **WHEN** `fetchStory` succeeds and the story is not AI-relevant
- **THEN** the collector SHALL continue to the next story without logging an error
```

