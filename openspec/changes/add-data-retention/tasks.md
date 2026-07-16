## 1. Config

- [x] 1.1 Add `DataRetentionDays` to `shared.Config` with default 30
- [x] 1.2 Add `DATA_RETENTION_DAYS` env loading in `main.go`

## 2. Cleanup Logic

- [x] 2.1 Add `RunCleanup` method to `CollectService` — delete expired records from articles, projects, collection_runs
- [x] 2.2 Skip cleanup when `DataRetentionDays == 0`

## 3. Schedule

- [x] 3.1 Update cron scheduler to run cleanup after collection completes

## 4. Verify

- [x] 4.1 Build passes
- [x] 4.2 Manual test: trigger collection, verify old records are cleaned
