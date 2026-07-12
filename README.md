# AI News + GitHub Trending Daily

AI 新闻与 GitHub 热门项目日报网站。定时采集 AI 相关新闻和 GitHub 每日热门项目，提供分类浏览和搜索功能。

## 技术栈

| 层 | 技术 |
|---|------|
| 后端 | Go 1.22+, Gin, GORM, PostgreSQL, robfig/cron |
| 前端 | Nuxt 3, Vue 3, TypeScript, TailwindCSS, NaiveUI |

## 项目结构

```
├── backend/
│   ├── cmd/server/main.go            # 入口
│   ├── internal/
│   │   ├── application/              # 应用层（用例编排）
│   │   │   ├── collection/           #   采集用例
│   │   │   └── content/              #   内容查询用例
│   │   ├── bootstrap/app.go          #   DI 组装
│   │   ├── domain/                   #   领域层（零外部依赖）
│   │   │   ├── chat/                 #   聊天上下文（v1 未实现）
│   │   │   ├── collection/           #   采集上下文
│   │   │   ├── content/              #   内容上下文
│   │   │   └── knowledge/            #   知识库上下文（v1 未实现）
│   │   ├── infrastructure/           #   基础设施层
│   │   │   ├── collector/            #   外部数据采集器
│   │   │   │   ├── arxiv/
│   │   │   │   ├── githubtrending/
│   │   │   │   ├── hackernews/
│   │   │   │   └── newsapi/
│   │   │   ├── cron/                 #   定时任务调度
│   │   │   └── persistence/          #   数据库持久化
│   │   ├── interfaces/http/          #   HTTP 层
│   │   │   ├── handler/              #   处理器
│   │   │   ├── middleware/           #   中间件
│   │   │   └── router.go            #   路由定义
│   │   └── shared/                   #   共享通用类型
│   ├── go.mod
│   └── go.sum
└── frontend/
    ├── pages/                        # 页面组件
    │   ├── index.vue                 #   首页
    │   ├── news.vue                  #   新闻列表
    │   ├── news/[id].vue             #   新闻详情
    │   └── projects.vue              #   项目列表
    ├── composables/                  # 组合式函数
    │   ├── useApi.ts                 #   API 客户端（mock/real 双模）
    │   └── useMockData.ts            #   Mock 数据
    ├── nuxt.config.ts
    └── package.json
```

## 前置要求

- Go 1.22+
- Node.js 18+
- PostgreSQL 15+
- pnpm（推荐）或 npm

## 快速开始

### 1. 数据库

```bash
# 创建数据库
createdb ainews

# 或通过 psql
psql -U postgres -c "CREATE DATABASE ainews;"
```

### 2. 后端

```bash
cd backend

# 复制环境变量
cp .env.example .env
# 编辑 .env，按需修改数据库 DSN、AdminToken、NewsAPI Key 等

# 启动（自动建表）
go run ./cmd/server/
```

后端默认监听 `:8080`。

### 3. 前端

```bash
cd frontend

# 安装依赖
pnpm install

# 开发模式启动（默认 mock 模式，无需后端）
pnpm dev

# 切换到真实 API 模式
NUXT_PUBLIC_USE_MOCK=false pnpm dev
```

前端默认监听 `:3000`。

## 环境变量

### 后端（backend/.env）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DSN` | `host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable` | PostgreSQL 连接 |
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `CRON_SPEC` | `0 9 * * *` | 定时采集 cron 表达式（5 字段，UTC） |
| `ADMIN_TOKEN` | 无 | 管理员 Bearer Token（留空则不校验） |
| `NEWSAPI_KEY` | 无 | NewsAPI 密钥（不配置则禁用 NewsAPI 源） |

### 前端（frontend/.env）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `NUXT_PUBLIC_USE_MOCK` | `true` | 是否使用 mock 数据（`true`/`false`） |
| `NUXT_PUBLIC_API_BASE` | `http://localhost:8080` | 后端 API 地址 |

## 采集源

| 源 | 类型 | 需配置 Key | 说明 |
|----|------|-----------|------|
| ArXiv | 文章 | 否 | AI 相关论文摘要 |
| Hacker News | 文章 | 否 | AI 相关热门讨论 |
| NewsAPI | 文章 | 是 | 新闻聚合（`NEWSAPI_KEY`） |
| GitHub Trending | 项目 | 否 | 每日热门开源项目 |

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/healthz` | 健康检查 |
| GET | `/ready` | 就绪检查 |
| GET | `/api/v1/news` | 新闻列表（`?page=1&page_size=20&source=arxiv`） |
| GET | `/api/v1/news/:id` | 新闻详情 |
| GET | `/api/v1/projects` | 项目列表（`?page=1&page_size=20&language=go`） |
| GET | `/api/v1/projects/:id` | 项目详情 |
| GET | `/api/v1/languages` | 项目语言列表 |
| GET | `/api/v1/stats` | 采集统计 |
| GET | `/api/v1/collect/status?run_id=` | 采集运行状态 |
| POST | `/api/v1/collect` | 手动触发采集（需 Admin Token） |

## Mock 模式

前端默认使用 mock 模式（无需后端即可开发和预览），内置 30 条模拟新闻和 20 个模拟项目。

切换到真实 API 只需设置环境变量 `NUXT_PUBLIC_USE_MOCK=false` 并确保后端运行。

## 采集运行说明

- 定时任务默认每天 UTC 9:00 执行
- 支持手动触发：`curl -X POST http://localhost:8080/api/v1/collect -H "Authorization: Bearer <ADMIN_TOKEN>"`
- 同一次只能有一个采集在运行，重复触发返回 `2001` 错误码
- 采集结果按 URL 去重（UPSERT），不会重复插入
