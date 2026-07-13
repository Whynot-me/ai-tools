## Context

代码评审发现 3 个 Bug，均为单文件/单函数级别缺陷，不涉及架构变更、数据库变更或新增依赖。每个 Bug 的修复方案独立且直球。

## Goals / Non-Goals

**Goals:**
- 修复 Mock 模式在前端默认配置下无法激活的问题
- 消除 GitHub Trending HTML 解析过程中因空字符串导致 panic 的风险
- 让 Hacker News 采集失败日志携带真实 story ID

**Non-Goals:**
- 不修 #4~#8 的次要问题（BatchUpsert 语义、CORS 硬编码等）
- 不改数据库 schema 或新增依赖
- 不改架构分层或接口定义

## Decisions

| 决策 | 方案 | 理由 |
|------|------|------|
| Mock 模式比较方式 | `String(config.public.useMock) !== 'false'` | 兼容环境变量字符串和 nuxt.config 布尔值两种来源 |
| parseNumber guard | 在 `len(fields)==0` 时返回 0 | 与现有 `n, _ := strconv.Atoi("")` 返回 0 的行为一致 |
| HN storyResult 结构 | 加 `id int` 字段，goroutine 写入 | 最小侵入改动，不改变外部接口 |
| 所有修复一次性提交 | 一个 commit | 同一来源（评审报告）、互不依赖 |

## Risks / Trade-offs

- **parseNumber 返回 0 是合理 fallback**：之前空字符串会 panic，现在返回 0，采集流程继续。极端情况下该条项目的 stars/stars_today 为 0，但项目记录会被正确保留
- **HN struct 改动最小化**：没有改 `storyResult` 之外的公共接口，不会影响其他采集器
