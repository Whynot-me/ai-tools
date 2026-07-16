# CLAUDE.md

此文件为 Claude Code（claude.ai/code）在本仓库中工作时提供指引。

## 常用命令

```bash
# 后端
cd backend && go run ./cmd/server/      # 启动后端服务（端口 8080）
cd backend && go build ./...            # 编译后端
cd backend && go vet ./...              # 后端静态检查

# 前端
cd frontend && pnpm dev                 # 启动前端 dev（端口 3000，默认 mock 模式）
cd frontend && NUXT_PUBLIC_USE_MOCK=false pnpm dev  # 前端 + 真实 API
cd frontend && npx nuxi build           # 构建前端

# 数据库
docker start ainews-postgres            # 启动 PostgreSQL
docker exec -it ainews-postgres psql -U postgres -d ainews  # 查询数据库

# 手动触发采集
curl -X POST http://localhost:8080/api/v1/collect -H "Authorization: Bearer dev-token"

# 查看采集状态
curl -s "http://localhost:8080/api/v1/collect/status?run_id=<id>" | jq .
curl -s http://localhost:8080/api/v1/stats | jq .
```

## 架构总览

**AI 新闻 + GitHub 项目日报网站** — Go + Nuxt/Vue 全栈应用，每日自动聚合 AI 新闻和 GitHub 热门项目。

### 后端 DDD 分层

```
interfaces/http (Gin) → application → domain ← infrastructure (GORM, 采集器)
                              ↕
                         shared (配置、错误码、响应类型)
```

- **domain/**: 实体、值对象、仓储接口。零外部依赖。
  - `content/` — Article、Project 实体 + 仓储接口
  - `collection/` — CollectionRun、SourceResult、采集器接口
  - `knowledge/`、`chat/` — 预留上下文（v1 未实现）
- **application/**: Use case 编排（触发采集、内容查询、事务边界）
- **infrastructure/**: 具体实现
  - `collector/{arxiv,hackernews,newsapi,githubtrending}/` — 各数据源适配器
  - `persistence/postgres/` — GORM 仓储实现 + 事务管理器
  - `cron/` — robfig/cron 定时调度（默认 UTC 时间 09:00）
- **interfaces/http/**: Gin 处理器、中间件（CORS、Bearer Token 鉴权）
- **bootstrap/**: `app.go` 手工 DI 组装

### 前端（Nuxt 3）

```
frontend/
├── pages/         — 页面：index(首页)、news(列表)、news/[id](详情)、projects
├── components/    — NewsCard、ProjectCard、StatCard、UiPagination 等
├── composables/   — useApi（Mock/Real 双模）、useMockData（30 条新闻 + 20 个项目）
└── types/         — Article、Project、Stats、ApiResponse 类型定义
```

前端默认 Mock 模式运行，无需后端。切换真实 API：`NUXT_PUBLIC_USE_MOCK=false`。

### 数据源

| 来源 | 类型 | 需配 Key | 说明 |
|------|------|----------|------|
| ArXiv | 论文 | 否 | AI/ML/NLP 相关论文 |
| Hacker News | 讨论 | 否 | AI 关键词过滤 Top Stories |
| NewsAPI | 新闻 | `NEWSAPI_KEY` | 可选，无 Key 则静默跳过 |
| GitHub Trending | 项目 | 否 | 爬取 HTML 页面 |

### 关键设计

- 采集器通过 goroutine 并行执行；`sync/atomic` 互斥锁防止重复采集
- 文章按 URL 去重（ON CONFLICT DO NOTHING），项目按 (name, collected_at) 去重
- `CollectionRun` + `SourceResult` 表记录每次运行和每个源的状态
- 管理接口通过 Bearer Token 保护（`ADMIN_TOKEN` 环境变量）
- 只读接口（新闻、项目、统计）无需鉴权
