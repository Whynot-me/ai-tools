## Fix: 为简报 Markdown 链接添加 target="_blank"

### 方案

在 DOMPurify 净化后的 HTML 上通过正则添加 `target="_blank"` 和 `rel="noopener noreferrer"` 属性到所有 `<a>` 标签。

流程：`content (Markdown) → marked() → DOMPurify.sanitize() → regex 添加 target/_blank → v-html`

### 修改文件

1. `frontend/components/BriefCard.vue` — 在 `renderedContent` 计算属性中，DOMPurify 净化后添加 `target="_blank"`
2. `frontend/pages/briefs/[date].vue` — 同上

### 安全

- 在 DOMPurify 净化之后添加属性，不存在 XSS 风险
- `rel="noopener noreferrer"` 防止新标签页访问 `window.opener`

### 不涉及

- 无后端修改
- 无新增依赖
- 无 API 变更
