## Why

每日简报中的 Markdown 链接目前渲染为普通 `<a href="...">` 标签，点击后会在当前标签页内跳转，导致用户离开当前页面。作为聚合阅读场景，所有外部链接应在新的标签页打开，以保持用户在当前页面的浏览上下文。

## What Changes

- 修改 `BriefCard.vue` 和 `briefs/[date].vue` 中的 Markdown 渲染逻辑，使所有 `<a>` 标签添加 `target="_blank"` 和 `rel="noopener noreferrer"`
- 无后端改动，无 API 变更，无新增依赖

## Capabilities

### New Capabilities
- （无新增 capability）

### Modified Capabilities
- （无 spec 级别行为变更）

## Impact

- 仅影响前端 2 个 Vue 组件（`BriefCard.vue`、`[date].vue`）
- 无后端影响，无 API 变更
- 不改变 DOMPurify 的 XSS 防护逻辑
