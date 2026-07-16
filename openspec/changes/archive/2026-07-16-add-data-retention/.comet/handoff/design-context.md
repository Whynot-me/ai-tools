# Comet Design Handoff

- Change: add-data-retention
- Phase: design
- Mode: compact
- Context hash: 3c641829b0b4057b603eaab415e2f312639c463d3be0eb7ccd0b0220ab62301f

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/add-data-retention/proposal.md

- Source: openspec/changes/add-data-retention/proposal.md
- Lines: 1-30
- SHA256: 1f12d980c8bd58f7b60863a21334e6f77f5f926da3ff2b72c8748bad7aebb2c4

```md
## Why

目前采集的数据永久保留在数据库中，没有任何自动清理机制。
虽然当前数据量不大（252 条新闻、72 个项目），但长期运行后数据库会持续膨胀。
需要自动清理过期历史数据，减少存储占用。

## What Changes

- `shared.Config` 新增 `DataRetentionDays` 配置项（默认 30 天）
- 新增 `cleanup` service，按配置天数删除 articles、projects、collection_runs 中的过期记录
- 在 cron scheduler 的每日采集任务完成后，自动执行清理
- 环境变量 `DATA_RETENTION_DAYS` 可配置保留天数，设为 0 表示永久保留

## Capabilities

### New Capabilities
- `data-retention`: 自动清理历史数据，按天数保留

### Modified Capabilities
无

## Impact

| 文件 | 改动 |
|------|------|
| `shared/config.go` | 增加 `DataRetentionDays` 字段 |
| `internal/application/collection/` | 新增 cleanup logic |
| `infrastructure/cron/scheduler.go` | 采集后触发清理 |
| `bootstrap/app.go` | DI 注入 |
| `.env` / `.env.example` | 新增 `DATA_RETENTION_DAYS=30` |
```

## openspec/changes/add-data-retention/design.md

- Source: openspec/changes/add-data-retention/design.md
- Lines: 1-29
- SHA256: 94aa2b80114f43b5b0af7ab45b4378ca369d5cfe46edfe4e55fc150ca336b7c6

```md
## Context

现有 cron scheduler 在每日 9:00 UTC 触发采集。采集完成后需要自动清理过期数据。

## Goals / Non-Goals

**Goals:**
- 可配置的保留天数（默认 30 天）
- 清理 3 张表：articles、projects、collection_runs
- 采集完成后自动执行
- 保留天数为 0 时跳过清理

**Non-Goals:**
- 不新增独立的 cron job（复用现有采集流程）
- 不引入新依赖
- 不改数据库 schema

## Decisions

| 决策 | 方案 | 理由 |
|------|------|------|
| 执行时机 | 采集完成后串行执行 | 简单、`atomic` 锁内已完成，不影响采集互斥 |
| 清理位置 | `CollectService` 新增 `RunCleanup` 方法 | 共享 repository 和事务管理器 |
| 清理条件 | articles: `published_at`、projects: `collected_at`、runs: `created_at` | 与业务语义一致 |

## Risks / Trade-offs

- 串行执行会增加采集总耗时（通常 <100ms），可接受
- 保留天数 0 = 永久保留，需要文档说明
```

## openspec/changes/add-data-retention/tasks.md

- Source: openspec/changes/add-data-retention/tasks.md
- Lines: 1-18
- SHA256: b70b2e0ce7ade5c1d4a533e38b44d61215cb5872c02e040f3baae1960ebed644

```md
## 1. Config

- [ ] 1.1 Add `DataRetentionDays` to `shared.Config` with default 30
- [ ] 1.2 Add `DATA_RETENTION_DAYS` env loading in `main.go`

## 2. Cleanup Logic

- [ ] 2.1 Add `RunCleanup` method to `CollectService` — delete expired records from articles, projects, collection_runs
- [ ] 2.2 Skip cleanup when `DataRetentionDays == 0`

## 3. Schedule

- [ ] 3.1 Update cron scheduler to run cleanup after collection completes

## 4. Verify

- [ ] 4.1 Build passes
- [ ] 4.2 Manual test: trigger collection, verify old records are cleaned
```

