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
