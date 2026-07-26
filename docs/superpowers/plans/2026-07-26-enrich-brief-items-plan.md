---
archived-with: 2026-07-26-enrich-brief-items
status: final
---
# Enrich Brief Items 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 给每日简报每条内容添加序号和可点击原文链接

**Architecture:** 仅修改 `buildPrompt()` 函数的数据拼接格式和 LLM 指令，前端渲染管线零改动

**Tech Stack:** Go (backend), Vue/Nuxt (frontend)

---
change: enrich-brief-items
design-doc: docs/superpowers/specs/2026-07-26-enrich-brief-items-design.md
base-ref: c520c770b8cb345651111a6cb20224c84d37c789
---

## 全局约束

- 前端 `marked + DOMPurify` 管线不作改动
- LLM prompt 仍为中文、4 类、500-800 字
- 编号按类别（行业动态/社区热议/论文速递/项目亮点）各自从 1 开始

---

### Task 1: 修改 `buildPrompt()` 函数

**文件：**
- 修改: `backend/internal/application/brief/brief_service.go:256-293`

**接口：**
- 提供: `buildPrompt(articles, projects)` 返回格式化的 prompt 字符串

- [x] **Step 1: 理解当前代码**

  当前 `buildPrompt()` 中 `categoryOrder` 定义了 3 篇文章类别，项目单独处理。
  每类数据用 `- Title: Summary` 格式拼接。末尾要求 LLM 输出纯净 markdown。

- [x] **Step 2: 修改文章类别的拼接格式**

  找到 `buildPrompt()` 中文章类别的循环（约第 268-276 行），将：
  ```go
  b.WriteString(fmt.Sprintf("- %s: %s\n", item.Title, summary))
  ```
  改为：
  ```go
  i++  // 通过局部变量 i 每类从 1 编号
  b.WriteString(fmt.Sprintf("%d. [%s](%s) —— %s\n", i, item.Title, item.URL, summary))
  ```

  注意：
  - 在 `for _, cat := range categoryOrder {` 内部、循环开始前声明 `i := 0`
  - 在 `for _, item := range items {` 循环内使用 `i++`

- [x] **Step 3: 修改项目类别的拼接格式**

  找到项目亮点的循环（约第 279-289 行），将：
  ```go
  b.WriteString(fmt.Sprintf("- %s (⭐%d, 今日+%d): %s\n", p.Name, p.Stars, p.StarsToday, desc))
  ```
  改为：
  ```go
  i++  // 项目自身从 1 编号
  b.WriteString(fmt.Sprintf("%d. [%s](%s) (⭐%d, 今日+%d): %s\n", i, p.Name, p.URL, p.Stars, p.StarsToday, desc))
  ```

- [x] **Step 4: 更新 LLM 指令**

  在第 259 行的「要求」后追加一条：
  ```go
  b.WriteString("每条按「序号. [标题](原文链接) —— 摘要」格式输出。\n")
  ```

- [x] **Step 5: 运行编译验证**

  ```bash
  cd backend && go build ./...
  ```
  预期：编译通过，无错误。

- [x] **Step 6: 提交**

  ```bash
  git add backend/internal/application/brief/brief_service.go
  git commit -m "feat(brief): add numbering and links to prompt format"
  ```

---

### Task 2: 更新测试

**文件：**
- 修改: `backend/internal/application/brief/brief_service_test.go:518-570`

- [x] **Step 1: 更新 `TestBuildPrompt_FourCategories`**

  当前断言只检查 `## 行业动态` 等标题存在。增加对新格式的断言：
  ```go
  // 验证新格式特征
  if !contains(prompt, "1. [") {
      t.Error("expected numbered items with link format '1. [title](url)'")
  }
  if !contains(prompt, "](") {
      t.Error("expected markdown link syntax in prompt")
  }
  ```

- [x] **Step 2: 更新 `TestBuildPrompt_SummaryTruncated150Chars`**

  验证截断后的摘要仍然出现（格式中的 `...` 仍在 `——` 之前）。

- [x] **Step 3: 新增 `TestBuildPrompt_URLIncluded`**

  添加测试验证 URL 出现在 prompt 中：
  ```go
  func TestBuildPrompt_URLIncluded(t *testing.T) {
      articles := []*domainContent.Article{
          {Title: "test", Source: "newsapi", Summary: "summary", URL: "https://example.com/article"},
      }
      prompt := buildPrompt(articles, nil)
      if !contains(prompt, "https://example.com/article") {
          t.Error("expected article URL in prompt")
      }
      if !contains(prompt, "[test](https://example.com/article)") {
          t.Error("expected markdown link [test](url) in prompt")
      }
  }
  ```

- [x] **Step 4: 运行测试**

  ```bash
  cd backend && go test ./internal/application/brief/ -v -run "TestBuildPrompt"
  ```
  预期：全部通过。

- [x] **Step 5: 提交**

  ```bash
  git add backend/internal/application/brief/brief_service_test.go
  git commit -m "test(brief): update and add tests for numbered+linked format"
  ```

---

### Task 3: 同步前端 Mock 数据

**文件：**
- 修改: `frontend/composables/useMockData.ts:122-152`

- [x] **Step 1: 修改第一条 mock brief 内容**

  在 `useMockData.ts` 第 118-144 行的 `mockBriefs` 数组中，将第一条 mock brief（今天的）的内容改为带编号和链接的格式：
  ```markdown
  ## 行业动态

  1. [OpenAI 发布 GPT-5，推理能力大幅提升](https://openai.com/blog/gpt-5): OpenAI 最新一代大语言模型 GPT-5 正式发布...
  
  ## 社区热议

  1. [AI 自主代理实验平台 AutoGPT 引发热议](https://news.ycombinator.com/item?id=123): 开发者社区对 AI 自主代理的热度持续升温...
  
  ## 论文速递

  1. [MIT 研究团队开发出新型神经网络架构](https://arxiv.org/abs/1234.56789): 新架构在 ImageNet 上达到 90.2%...
  
  ## 项目亮点

  1. [langchain-ai/langchain](https://github.com/langchain-ai/langchain) (⭐50000, 今日+120): 构建基于语言模型的应用程序的框架
  ```

- [x] **Step 2: 修改第二条 mock brief 内容**

  同样更新 `2026-07-24` 的 mock 数据。

- [x] **Step 3: 提交**

  ```bash
  git add frontend/composables/useMockData.ts
  git commit -m "chore(frontend): update mock brief data with numbered+linked format"
  ```

---

### Task 4: 端到端验证

- [x] **Step 1: 运行后端测试**

  ```bash
  cd backend && go test ./... 2>&1
  ```
  预期：全部通过。

- [x] **Step 2: 启动前端验证 Mock 模式渲染**

  ```bash
  cd frontend && NUXT_PUBLIC_USE_MOCK=true pnpm dev 2>&1 &
  ```
  预期：前端启动后，浏览器访问 `localhost:3000`，首页 BriefCard 和 `/briefs` 列表页的简报内容正常显示编号和链接。

- [x] **Step 3: 提交最终验证**

  ```bash
  git add . && git commit -m "chore: final verification"
  ```
