## 1. 后端 — 优化 LLM Prompt

- [ ] 1.1 修改 `buildPrompt()`，在 prompt 中指定 emoji header 格式（💼/🗣/📄/⭐），添加 `---` 分隔线和「今日概览」行
- [ ] 1.2 更新 `buildPrompt()` 中项目亮点的条目格式，使其与新的结构化格式保持一致

## 2. 前端 — 新增 Section 解析器

- [ ] 2.1 创建 `frontend/utils/brief-parser.ts`，实现 `parseBrief(content: string): BriefSection[] | null`
- [ ] 2.2 定义 `BriefSection` 和 `BriefItem` TypeScript 接口
- [ ] 2.3 实现 section 分割逻辑（按 `## <emoji> <name>` 正则匹配）
- [ ] 2.4 实现条目解析逻辑（按 `\d+. [title](url): summary` 正则提取）
- [ ] 2.5 实现 emoji→type 映射表及模糊匹配（无 emoji 时按中文名匹配）
- [ ] 2.6 实现完全无法解析时的 null 降级逻辑

## 3. 前端 — 重构 BriefCard.vue（首页）

- [ ] 3.1 导入 `parseBrief`，根据解析结果决定卡片模式或 prose 降级模式
- [ ] 3.2 实现卡片容器布局（`grid grid-cols-1 md:grid-cols-2`），4 类卡片网格排列
- [ ] 3.3 实现分类卡片组件/模板，含 emoji header + 标题 + 条目列表
- [ ] 3.4 实现分类主题色映射（blue/amber/emerald/violet）
- [ ] 3.5 实现条目渲染（圈号数字 ①②③ + 链接 + 摘要）
- [ ] 3.6 实现底部概览条（合并 section 统计信息）
- [ ] 3.7 保留 loading / error / generating / failed 状态的处理

## 4. 前端 — 重构详情页

- [ ] 4.1 修改 `briefs/[date].vue`，复用 `parseBrief` 和卡片渲染逻辑
- [ ] 4.2 实现详情页的卡片布局（单列满宽卡片）
- [ ] 4.3 保留 prose 降级渲染作为 fallback

## 5. 前端 — 更新 Mock 数据

- [ ] 5.1 更新 `useMockData.ts` 中的 `mockBriefs` 内容为新格式（含 emoji header + 今日概览行）
- [ ] 5.2 验证 mock 模式下首页和详情页显示正常

## 6. 验证

- [ ] 6.1 `cd frontend && npx vitest run` 确保前端测试通过
- [ ] 6.2 `cd backend && go build ./...` 确保后端编译通过
- [ ] 6.3 `cd backend && go vet ./...` 确保后端静态检查通过
- [ ] 6.4 `cd frontend && npx nuxi build` 确保前端构建通过
