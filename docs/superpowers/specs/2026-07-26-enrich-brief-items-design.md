---
comet_change: enrich-brief-items
role: technical-design
canonical_spec: openspec
archived-with: 2026-07-26-enrich-brief-items
status: final
---

# 简报条目增强：编号 + 链接

## 变更概要

修改 `buildPrompt()` 函数的 prompt 格式，为每日简报的每条内容添加序号和可点击的原文链接。

## 目标与非目标

**目标：**
- 每条简报条目显示序号（按类从 1 开始）
- 每条简报条目标题可点击跳转到原文出处
- 零前端渲染管线改动

**非目标：**
- 不改变数据模型（Article/Project 已有 URL 字段）
- 不动 API 接口
- 不动前端组件

## 设计细节

### Prompt 数据拼接

修改 `buildPrompt()` 中 4 类数据的拼接格式：

```
// 改前（当前）
- Title: Summary

// 改后
1. [Title](URL) —— Summary
```

两类数据源处理方式：
- **文章**（newsapi / hackernews / arxiv）：`N. [item.Title](item.URL) —— summary`
- **项目**（GitHub Trending）：`N. [item.Name](item.URL) (⭐stars, 今日+stars_today) —— description`

### 编号策略

每类（行业动态/社区热议/论文速递/项目亮点）各自从 1 开始编号。用局部变量 `i` 在循环中递增，每个类别重置。

### LLM 指令微调

在 prompt 首段 `要求` 中追加一条：

```
每条内容格式：序号. [标题](原文链接) —— 摘要
```

末尾指令从：

```
请输出纯净的 Markdown 格式，每类用 ## 标题分隔。
```

改为：

```
请输出纯净的 Markdown 格式，每类用 ## 标题分隔。每条保留序号和链接。
```

### 前端渲染

零改动。现有流程：
1. `marked(brief.content, { breaks: true })` 自动将 `[Title](URL)` 渲染为 HTML `<a>` 标签
2. `DOMPurify.sanitize(html)` 默认放行 `<a href>` 属性
3. `v-html` 输出

## 测试策略

- **TestBuildPrompt_FourCategories**：断言新格式特征 `1. [`、`](`、` —— `
- **TestBuildPrompt_URLIncluded**（新增）：验证 URL 出现在 prompt 中
- **TestBuildPrompt_SummaryTruncated150Chars**：截断逻辑不变，调断言
- **Mock 数据**：更新 `useMockData.ts` 中的示例内容

## 风险

| 风险 | 影响 | 应对 |
|------|------|------|
| LLM 不严格遵循格式 | 降级为纯文本，无链接 | 下次重生成自动修正；READY 接口无格式依赖 |
| URL 中包含特殊字符破坏 Markdown | 渲染异常 | URL 不包含 `[]()` 字符（标准 URL），风险极低 |
