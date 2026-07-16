---
comet_change: add-data-retention
role: technical-design
canonical_spec: openspec
archived-with: 2026-07-16-add-data-retention
status: final
---

# 自动清理历史数据

## 概述

每日采集完成后自动清理超过保留天数的历史数据。默认保留 30 天。

## 实现

### Config

`shared.Config` 新增 `DataRetentionDays` 字段（默认 30），从环境变量 `DATA_RETENTION_DAYS` 加载。为 0 时跳过清理。

### Cleanup

在 `CollectService.runCollection()` 末尾（所有采集器完成后）调用 `RunCleanup()`：

```go
func (s *CollectService) RunCleanup(ctx context.Context) {
    days := s.cfg.DataRetentionDays
    if days <= 0 { return }
    cutoff := time.Now().AddDate(0, 0, -days)
    
    s.articleRepo.DeleteOlderThan(ctx, cutoff)
    s.projectRepo.DeleteOlderThan(ctx, cutoff)
    s.runRepo.DeleteOlderThan(ctx, cutoff)
}
```

### Repository 新方法

- `ArticleRepository.DeleteOlderThan(ctx, cutoff)` → `DELETE FROM articles WHERE published_at < ?`
- `ProjectRepository.DeleteOlderThan(ctx, cutoff)` → `DELETE FROM projects WHERE collected_at < ?`
- `RunRepository.DeleteOlderThan(ctx, cutoff)` → `DELETE FROM collection_runs WHERE created_at < ?`
