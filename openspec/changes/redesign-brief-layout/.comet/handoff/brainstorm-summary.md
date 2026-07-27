# Brainstorm Summary

- Change: redesign-brief-layout
- Date: 2026-07-26

## 确认的技术方案

### 布局
- **首页**: 2×2 网格 (`grid grid-cols-1 md:grid-cols-2`)，4 类卡片自适应排列
- **详情页**: 单列满宽卡片堆叠

### LLM Prompt 新格式
- emoji header：`## 💼 行业动态` / `## 🗣 社区热议` / `## 📄 论文速递` / `## ⭐ 项目亮点`
- 条目格式：`N. [title](url): 中文摘要`
- 末尾 `---` + `今日概览：行业动态 N 条 | ...`
- 去掉 `> 以上为今日精选。`

### Section 解析器 (`brief-parser.ts`)
- 按 `\n## ` 分割 sections
- 正则提取 emoji、标题、条目
- emoji→type 映射 + 中文名 fallback
- 完全失败时返回 `null`，触发 prose fallback

### 卡片视觉主题
| 分类 | Emoji | 主题色 |
|------|-------|--------|
| 行业动态 | 💼 | blue |
| 社区热议 | 🗣 | amber |
| 论文速递 | 📄 | emerald |
| 项目亮点 | ⭐ | violet |

### 条目渲染
- 圈号数字 ①②③...⑳
- 链接 `target="_blank" rel="noopener noreferrer"`
- 摘要灰色文字

## 关键取舍与风险

| 风险 | 缓解 |
|------|------|
| LLM 输出 emoji 不匹配 | prompt 显式指定 + 解析器中文名 fallback |
| LLM 输出格式不稳定 | 解析器容错 + prose fallback |
| 旧数据兼容 | 解析器返回 null 时 prose 降级 |

## 测试策略

- 前端 vitest 测试解析器（合法输入、边界情况、空内容）
- 现有后端测试不动
- nuxi build + go build + go vet 构建验证

## Spec Patch

无。
