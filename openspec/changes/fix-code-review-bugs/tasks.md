## 1. Frontend Bug Fix

- [x] 1.1 Fix mock mode boolean comparison in `useApi.ts` — replace `=== 'true'` with `String(config.public.useMock) !== 'false'`

## 2. Backend Bug Fixes

- [x] 2.1 Fix `parseNumber` panic in `githubtrending.go` — add length guard before indexing `strings.Fields`
- [x] 2.2 Fix HN error log ID in `hackernews.go` — add `id` field to `storyResult` struct, write captured ID from goroutine, log actual ID on failure

## 3. Verify

- [x] 3.1 Restart backend and trigger collection — confirm no panic, confirm HN and GitHub Trending work
- [x] 3.2 Restart frontend without env var — confirm mock mode works
