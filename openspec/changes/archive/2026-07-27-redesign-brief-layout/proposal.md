## Why

当前每日简报以纯 Markdown 文案展示，分类区隔弱、视觉层次单一，用户体验不佳。希望通过前端卡片式布局 + 优化 LLM Prompt 输出结构，提升阅读体验。

## What Changes

- **LLM Prompt 优化**: 在 `buildPrompt()` 中增加结构化分区标记和 emoji header，使输出格式更清晰可解析
- **新增 Section 解析工具**: 将 LLM 输出的 Markdown 按 section 解析为结构化数据（标题、条目列表、emoji）
- **BriefCard.vue 重新设计**: 首页卡片改为分类独立卡片渲染，每类有独立的视觉主题（色彩/图标）
- **简报详情页重设计**: `/briefs/[date]` 页面同样卡片化渲染，替换纯 prose 容器
- **Mock 数据更新**: `useMockData.ts` 中的示例数据同步为新格式
- **向后兼容**: 旧格式数据仍可降级显示，不破坏已有数据

## Capabilities

### New Capabilities
- `brief-content-structure`: LLM 输出内容的结构化标记格式定义，包含分区标记、emoji header、条目格式
- `brief-card-display`: 前端卡片式分类渲染，含 section 解析、主题配色、交互行为

### Modified Capabilities
- 无（本次不改动现有 spec）

## Impact

| 层 | 影响文件 | 改动类型 |
|----|---------|---------|
| 后端应用层 | `backend/internal/application/brief/brief_service.go` | 修改 Prompt |
| 前端组件 | `frontend/components/BriefCard.vue` | 重构 |
| 前端页面 | `frontend/pages/briefs/[date].vue` | 重构 |
| 前端 Mock | `frontend/composables/useMockData.ts` | 更新 |
| 前端工具 | 新增 `frontend/utils/brief-parser.ts` | 新增 |
