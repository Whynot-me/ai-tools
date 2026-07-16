## Why

GitHub Trending 项目页面上所有项目的 star 数都显示为 0，必须点进每个项目的 GitHub 页面才能看到真实 star 数。首页和项目页的统计数字无法反映项目的真实热度。

## Root Cause

GitHub Trending 页面上的 star 数使用简写格式如 `12.3k stars`。后端的 `parseNumber` 函数使用 `strings.Fields(cleaned)[0]` 提取出 `"12.3k"` 后，用 `strconv.Atoi("12.3k")` 解析，因包含非数字字符而返回 0。

而 `stars_today` 的格式是纯数字如 `"471 stars today"`，`Fields[0]` 提取到 `"471"`，所以能正常解析。

## What Changes

`backend/internal/infrastructure/collector/githubtrending/githubtrending.go` 的 `parseNumber` 函数增加对 `k`/`K`（×1000）和 `m`/`M`（×1000000）后缀的支持。
