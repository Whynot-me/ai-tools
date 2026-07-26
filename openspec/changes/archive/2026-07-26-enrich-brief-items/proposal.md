## Why

每日简报的每条内容目前没有编号和链接，用户无法快速定位和跳转到原始出处。通过在 LLM prompt 中嵌入序号和原文链接，让简报可读性和导航性更强。

## What Changes

- 修改 `buildPrompt()` 函数，为每条数据（文章/项目）加入 `URL` 字段
- 在 prompt 中为每条内容添加序号（按类别从 1 开始）
- 在 prompt 中要求 LLM 输出 `N. [标题](链接) —— 摘要` 格式
- 更新 mock 数据中的简报示例，反映新格式
- 更新单元测试断言，验证新格式

## Capabilities

### New Capabilities

无新增 capability。

### Modified Capabilities

无 spec 级功能变更。

## Impact

- `backend/internal/application/brief/brief_service.go` — `buildPrompt()` 函数修改
- `backend/internal/application/brief/brief_service_test.go` — Prompt 测试断言更新
- `frontend/composables/useMockData.ts` — Mock 简报内容更新
- 不需要改：数据模型、API 接口、前端组件、路由、LLM 调用链、渲染管道
