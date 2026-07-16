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
