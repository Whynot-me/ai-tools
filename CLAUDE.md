# CLAUDE.md

此文件为 Claude Code（claude.ai/code）在本仓库中工作时提供指引。

## 常用命令

```bash
# 后端
cd backend && go run ./cmd/server/      # 启动后端服务（端口 8088）
cd backend && go build ./...            # 编译后端
cd backend && go vet ./...              # 后端静态检查

# 前端
cd frontend && pnpm dev                 # 启动前端 dev（端口 3000，默认 mock 模式）
cd frontend && NUXT_PUBLIC_USE_MOCK=false pnpm dev  # 前端 + 真实 API
cd frontend && npx nuxi build           # 构建前端
cd frontend && npx vitest run           # 运行前端测试

# 数据库
docker start ainews-postgres            # 启动 PostgreSQL
docker exec -it ainews-postgres psql -U postgres -d ainews  # 查询数据库

# 手动触发采集
curl -X POST http://localhost:8088/api/v1/collect -H "Authorization: Bearer dev-token"

# 查看采集状态
curl -s "http://localhost:8088/api/v1/collect/status?run_id=<id>" | jq .
curl -s http://localhost:8088/api/v1/stats | jq .

# 简报相关
curl -s http://localhost:8088/api/v1/briefs/today | jq .           # 查当天简报
curl -s "http://localhost:8088/api/v1/briefs?date=2026-07-26" | jq . # 指定日期
curl -s "http://localhost:8088/api/v1/briefs?page=1&page_size=5" | jq . # 历史列表
curl -s -X POST "http://localhost:8088/api/v1/briefs/regenerate?date=2026-07-26" \
  -H "Authorization: Bearer dev-token"                              # 手动重生成

# 一键启动
./start.sh

# 配置检查
curl -s http://localhost:8088/ready | jq .   # 查看完整健康状态（含 brief 启用状态）
```

## Docker Compose 部署（推荐）

生产部署推荐使用 Docker Compose 一键编排（PostgreSQL + 后端 + 前端 + nginx 四服务）。所有配置在仓库根目录 `.env`（模板 `.env.example`）：

```bash
cp .env.example .env        # 编辑密码、域名、ADMIN_TOKEN、API Key 等
docker compose up -d --build   # 一键构建并启动（健康链 postgres → backend → frontend）

curl -s http://localhost/healthz     # 期望 OK
curl -s http://localhost/ready       # 数据库连通、brief 启用状态
docker compose logs -f backend       # 跟踪后端日志
docker compose down                  # 停止（保留 pgdata 数据卷）
docker compose down -v               # 停止并删除数据卷（慎用）
```

- 对外访问统一走 nginx：`/api/*` 转发到后端，其余路径转发到前端（SSR）
- 数据保存在 `pgdata` 命名卷，down/up 后数据仍在
- TLS：根目录 `nginx/certs/` 放入 `fullchain.pem` 与 `privkey.pem`、`.env` 设置 `DOMAIN` 后启用 443；证书缺失自动降级仅 80

## 架构总览

**AI 新闻 + GitHub 项目日报网站** — Go + Nuxt/Vue 全栈应用，每日自动聚合 AI 新闻和 GitHub 热门项目。

### 后端 DDD 分层

```
interfaces/http (Gin) → application → domain ← infrastructure (GORM, 采集器, LLM)
                              ↕
                         shared (配置、错误码、响应类型)
```

- **domain/**: 实体、值对象、仓储接口。零外部依赖。
  - `content/` — Article、Project 实体 + 仓储接口
  - `collection/` — CollectionRun、SourceResult、采集器接口
  - `brief/` — Brief 实体（3 态：generating/succeeded/failed）、BriefRepository、BriefGenerator
  - `llm/` — LLMPort 通用端口（LLMRequest/LLMResponse/Message 值对象）
  - `knowledge/`、`chat/` — 预留上下文（v1 未实现）
- **application/**: Use case 编排（触发采集、内容查询、简报生成、事务边界、LLM 重试）
  - `brief/` — BriefService（atomic 并发锁 + 4 类 top 10 + LLM 重试 3 次 + 孤儿覆盖）
- **infrastructure/**: 具体实现
  - `collector/{arxiv,hackernews,newsapi,githubtrending}/` — 各数据源适配器
  - `persistence/postgres/` — GORM 仓储实现 + 事务管理器
  - `cron/` — robfig/cron 定时调度（双 job：采集 + 简报，均可配置 cron spec）
  - `llm/` — 通用 OpenAI-compatible HTTP 客户端（标准库实现，可切换供应商）
- **interfaces/http/**: Gin 处理器、中间件（CORS、Bearer Token 鉴权、RateLimit 令牌桶限流）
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

### 每日简报

采集完成后由独立定时任务（默认 09:30，`BRIEF_CRON_SPEC` 可配）触发简报生成：

- **4 类 top 10**：行业动态(NewsAPI) / 社区热议(HN) / 论文速递(ArXiv) / 项目亮点(GitHub)
- **LLM 生成**：中文 Markdown 分类简报（500-800 字），供应商可切换（已对接 DeepSeek）
- **状态机**：generating → succeeded / failed；重试 3 次；>10min 孤儿可覆盖
- **管理接口**：`POST /api/v1/briefs/regenerate?date=`（Bearer Token，异步 202）
- **LLM 未配置**：简报功能自动关闭，`/ready` 暴露 brief.enabled=false

### 公开 API 限流

公开只读接口默认不限流。设置 `RATE_LIMIT_RATE` 后启用基于令牌桶的全局限流：

- **全局单桶**：所有公开请求共享同一个令牌桶，`RATE_LIMIT_RATE` 控制补充速率，`RATE_LIMIT_BURST` 控制瞬时突发容量（缺省取 RATE 四舍五入，最小 1）
- **429 语义**：桶耗尽时返回 429，body 为 `{"code":1003,"message":"请求过于频繁，请稍后重试"}`，附带 `Retry-After` 头（`ceil(1/rate)`，下限 1）
- **豁免**：管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不受限流
- 限流中间件在 router 的 public 子组挂载（`rate_limit.go`，基于 `golang.org/x/time/rate`），仅作用于公开只读端点

### 关键设计

- 采集器通过 goroutine 并行执行；`sync/atomic` 互斥锁防止重复采集
- 简报生成同样用 `sync/atomic` 锁，与采集锁独立
- 文章按 URL 去重（ON CONFLICT DO NOTHING），项目按 (name, collected_at) 去重
- 简报按 date 去重（UNIQUE(date) + ON CONFLICT DO UPDATE）
- `CollectionRun` + `SourceResult` 表记录每次运行和每个源的状态
- 管理接口通过 Bearer Token 保护（`ADMIN_TOKEN` 环境变量）
- 只读接口（新闻、项目、统计、简报）无需鉴权
- 时区通过 `TIMEZONE` 配置统一（默认 Asia/Shanghai），仓储用范围查询替代 `::date = CURRENT_DATE`

### 配置（.env）

关键环境变量（详见 `backend/.env.example`）：

| 变量 | 说明 |
|------|------|
| `ADMIN_TOKEN` | 管理接口 Bearer Token（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`） |
| `NEWSAPI_KEY` | NewsAPI 密钥（为空则静默跳过 NewsAPI 源） |
| `DATA_RETENTION_DAYS` | 采集数据保留天数（默认 30，`0` 为永久保留） |
| `LLM_API_KEY` | LLM API Key，为空时简报禁用 |
| `LLM_BASE_URL` | LLM 端点（OpenAI-compatible） |
| `LLM_MODEL` | 模型名（如 deepseek-v4-pro / gpt-4o-mini） |
| `LLM_TIMEOUT` | LLM 请求超时（默认 60s） |
| `COLLECT_CRON_SPEC` | 采集 cron spec（默认 `0 9 * * *`） |
| `BRIEF_CRON_SPEC` | 简报 cron spec（默认 `30 9 * * *`） |
| `TIMEZONE` | 应用时区（默认 Asia/Shanghai） |
| `RATE_LIMIT_RATE` | 公开 API 限流令牌补充速率（请求/秒），为空 / ≤0 / 非数字时限流关闭 |
| `RATE_LIMIT_BURST` | 令牌桶容量（瞬时突发请求数），缺省取 RATE 四舍五入，最小 1 |
