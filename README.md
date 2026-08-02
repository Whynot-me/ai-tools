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

本地启动方式：

- Go 1.22+
- Node.js 18+
- PostgreSQL 15+
- pnpm（推荐）或 npm

Docker Compose 方式：

- Docker 24+（含 Compose v2）

## 快速开始

提供两种启动方式：

- **方式一：Docker Compose 部署（推荐）** — 一条命令构建并启动 PostgreSQL + 后端 + 前端 + nginx 四服务，适合生产部署与本机快速体验
- **方式二：本地启动（开发）** — 分别启动数据库、后端、前端，适合日常开发调试（前端可 mock 模式运行）

### 方式一：Docker Compose 部署（推荐）

需要 Docker 24+（含 Compose v2）。所有配置在仓库根目录的 `.env`（模板 `.env.example`）。

```bash
# 1. 复制并编辑环境变量（密码、域名、API Key 等，见下方配置说明）
cp .env.example .env

# 2. 一键构建并启动（按健康链 postgres → backend → frontend → nginx 自动等待依赖）
docker compose up -d --build

# 3. 验证（nginx 统一入口，默认 80 端口）
curl -s http://localhost/healthz              # 期望 OK
curl -s http://localhost/ready                # 数据库连通、brief 启用状态
curl -s http://localhost/api/v1/news | jq .   # 新闻列表
```

- 对外访问统一走 nginx：`/api/*` 转发到后端，其余路径转发到前端（SSR）
- 数据保存在 `pgdata` 命名卷，`docker compose down` 后重启数据仍在；`docker compose down -v` 才会删除数据
- 管理接口需要 `ADMIN_TOKEN`（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`），留空则返回 401
- 采集数据默认保留 30 天（`DATA_RETENTION_DAYS`）

**常用命令**：

```bash
docker compose ps                             # 查看服务状态与健康检查
docker compose logs -f backend                # 跟踪后端日志
docker compose down                           # 停止服务（保留数据卷）
docker compose down -v                        # 停止并删除数据卷（慎用）
docker compose up -d --build backend          # 仅重新构建并启动后端（改 .env 后生效）
```

**HTTPS/TLS（可选）**：在根目录创建 `nginx/certs/`，放入 `fullchain.pem` 与 `privkey.pem`，在 `.env` 设置 `DOMAIN=your-domain.com`，然后 `docker compose up -d nginx`。配置后 nginx 启用 443 端口并 80→443 跳转；证书缺失时自动降级为仅 80 服务。

**数据迁移**：已有本地开发库时，可用 `scripts/migrate-pgdata.sh` 将数据迁移到 compose 的 PostgreSQL（先备份、后导入、行数对比校验，`--force` 可幂等重跑）。

### 方式二：本地启动（开发）

#### 一键启动

```bash
./start.sh
```

一键脚本会自动按依赖顺序启动 PostgreSQL → 后端 → 前端，并加载 `.env` 配置。

#### 或手动逐一起动

##### 1. 数据库

```bash
# 创建数据库
createdb ainews

# 或通过 psql
psql -U postgres -c "CREATE DATABASE ainews;"
```

##### 2. 后端

配置统一放在仓库根目录 `.env`（模板 `.env.example`），后端从环境变量读取。推荐 `./start.sh` 一键启动；手动启动时先加载配置：

```bash
cd backend

# 加载根目录 .env（start.sh 使用相同方式）
set -a && source <(sed 's/=\(.*\)/="\1"/' ../.env | grep -v '^#') && set +a

# 启动（自动建表）
go run ./cmd/server/
```

后端默认监听 `:8088`。

##### 3. 前端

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

配置统一放在仓库根目录 `.env`（模板 `.env.example`）：

- **Docker Compose 方式**：由 docker-compose.yml 自动插值注入各容器
- **本地启动方式**：由 `./start.sh` 自动加载（手动 `go run` 时需自行加载）

### Docker Compose 配置（根目录 .env）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DOMAIN` | 空（`_` catch-all） | 公网访问域名；留空仅支持本地/IP 访问，设置后 nginx 启用 HTTPS |
| `SSL_CERT_PATH` | `/etc/nginx/ssl/fullchain.pem` | 证书容器内挂载路径（宿主机放 `nginx/certs/fullchain.pem`） |
| `SSL_KEY_PATH` | `/etc/nginx/ssl/privkey.pem` | 私钥容器内挂载路径（宿主机放 `nginx/certs/privkey.pem`） |
| `POSTGRES_PASSWORD` | `postgres` | PostgreSQL 密码，**修改时必须与根 `.env` 中 DSN 的 password 同步**（compose 后端 DSN 通过插值跟随） |
| `DSN` | `host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable` | 本地开发数据库连接；compose 内部后端 DSN 由 docker-compose.yml 固定为 `host=postgres`（网络内服务名），不读此变量 |
| `ADMIN_TOKEN` | 无 | 管理接口 Bearer Token（留空则管理接口返回 401） |
| `NEWSAPI_KEY` | 无 | NewsAPI 密钥（不配置则禁用 NewsAPI 源） |
| `LLM_API_KEY` | 无 | LLM API Key，为空时简报功能禁用 |
| `LLM_BASE_URL` | `https://api.deepseek.com` | LLM 端点（OpenAI-compatible） |
| `LLM_MODEL` | `deepseek-v4-pro` | LLM 模型名 |
| `LLM_TIMEOUT` | `60s` | LLM 请求超时时间 |
| `TIMEZONE` | `Asia/Shanghai` | 应用时区 |
| `DATA_RETENTION_DAYS` | `30` | 采集数据保留天数（`0` 为永久保留） |
| `COLLECT_CRON_SPEC` | `0 9 * * *` | 定时采集 cron 表达式 |
| `BRIEF_CRON_SPEC` | `30 9 * * *` | 简报生成 cron 表达式 |
| `RATE_LIMIT_RATE` | 无（关闭） | 公开 API 限流令牌补充速率（请求/秒）；为空 / ≤0 / 非数字时限流关闭 |
| `RATE_LIMIT_BURST` | 无（取 RATE 四舍五入，最小 1） | 令牌桶容量（瞬时突发请求数） |

前端无需单独配置：镜像构建时由 compose 注入 `NUXT_PUBLIC_USE_MOCK=false` 与 `NUXT_PUBLIC_API_BASE=""`（相对路径，走 nginx 同源）。

### 本地启动：后端（根目录 .env）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DSN` | `host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable` | PostgreSQL 连接 |
| `LISTEN_ADDR` | `:8088` | 监听地址 |
| `COLLECT_CRON_SPEC` | `0 9 * * *` | 定时采集 cron 表达式（5 字段，旧名 `CRON_SPEC` 仍受支持） |
| `BRIEF_CRON_SPEC` | `30 9 * * *` | 简报生成 cron 表达式 |
| `TIMEZONE` | `Asia/Shanghai` | 应用时区（IANA 时区名） |
| `ADMIN_TOKEN` | 无 | 管理员 Bearer Token（留空则不校验） |
| `NEWSAPI_KEY` | 无 | NewsAPI 密钥（不配置则禁用 NewsAPI 源） |
| `DATA_RETENTION_DAYS` | `30` | 采集数据保留天数（`0` 为永久保留） |
| `LLM_API_KEY` | 无 | LLM API Key，为空时简报功能禁用 |
| `LLM_BASE_URL` | `https://api.openai.com` | LLM 端点（OpenAI-compatible） |
| `LLM_MODEL` | `gpt-4o-mini` | LLM 模型名 |
| `LLM_PROVIDER` | `openai` | LLM 提供方标识（仅用于记录，如 `deepseek`） |
| `LLM_TIMEOUT` | `60s` | LLM 请求超时时间 |
| `RATE_LIMIT_RATE` | 无（关闭） | 公开 API 限流的令牌补充速率（请求/秒）。为空 / ≤0 / 非数字时限流关闭；设置后才启用全局限流 |
| `RATE_LIMIT_BURST` | 无（取 RATE 四舍五入，最小 1） | 令牌桶容量（瞬时突发请求数）。为空 / ≤0 / 非数字时回退默认 |

### 本地启动：前端（frontend/.env）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `NUXT_PUBLIC_USE_MOCK` | `true` | 是否使用 mock 数据（`true`/`false`） |
| `NUXT_PUBLIC_API_BASE` | `http://localhost:8088` | 后端 API 地址 |

## 采集源

| 源 | 类型 | 需配置 Key | 说明 |
|----|------|-----------|------|
| ArXiv | 文章 | 否 | AI 相关论文摘要 |
| Hacker News | 文章 | 否 | AI 相关热门讨论 |
| NewsAPI | 文章 | 是 | 新闻聚合（`NEWSAPI_KEY`） |
| GitHub Trending | 项目 | 否 | 每日热门开源项目 |

## API

两种部署方式入口不同：

- **本地启动**：后端 `http://localhost:8088`，前端 `http://localhost:3000`
- **Docker Compose**：统一入口 `http://localhost`（nginx），`/api/*`、`/healthz`、`/ready` 由 nginx 代理到后端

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
| GET | `/api/v1/briefs/today` | 获取今日简报 |
| GET | `/api/v1/briefs` | 简报列表或指定日期（`?date=YYYY-MM-DD` 或 `?page=&page_size=`） |
| POST | `/api/v1/briefs/regenerate` | 手动重生成简报（需 Admin Token，`?date=YYYY-MM-DD`） |

## 每日简报

采集完成后，系统自动生成每日 AI 简报（默认 09:30，通过 `BRIEF_CRON_SPEC` 配置）：

- **4 类 top 10**：行业动态(NewsAPI) / 社区热议(HN) / 论文速递(ArXiv) / 项目亮点(GitHub)
- **LLM 生成**：中文 Markdown 分类简报（500-800 字），通过配置的 LLM 供应商生成
- **状态机**：generating → succeeded / failed；重试 3 次；超过 10 分钟的孤儿任务可覆盖
- **管理接口**：`POST /api/v1/briefs/regenerate?date=`（需 Admin Token，异步 202）
- **LLM 未配置**（`LLM_API_KEY` 为空）：简报功能自动关闭，`/ready` 接口 `brief.enabled=false`

## 公开 API 限流

公开只读接口（news、projects、languages、stats、collect/status、briefs 的 GET）默认不限流。设置 `RATE_LIMIT_RATE` 后启用基于令牌桶的全局限流：

- 所有公开请求共享同一个令牌桶，`RATE_LIMIT_RATE` 控制补充速率，`RATE_LIMIT_BURST` 控制瞬时突发容量
- 桶内令牌耗尽时返回 HTTP 429，响应体为 `{"code":1003,"message":"请求过于频繁，请稍后重试"}`，并附带 `Retry-After` 头（建议的等待秒数）
- 管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不受限流
- 全局单桶无法区分客户端：单个客户端打满会影响所有用户，可按需调大 rate/burst 缓解

## Mock 模式

前端默认使用 mock 模式（无需后端即可开发和预览），内置 30 条模拟新闻和 20 个模拟项目。

切换到真实 API 只需设置环境变量 `NUXT_PUBLIC_USE_MOCK=false` 并确保后端运行。

## 采集运行说明

- 定时任务默认每天 09:00 执行（应用时区，通过 `TIMEZONE` 配置）
- 支持手动触发（本地：`http://localhost:8088`；compose：`http://localhost`）：

  ```bash
  curl -X POST http://localhost/api/v1/collect -H "Authorization: Bearer <ADMIN_TOKEN>"
  ```

- 同一次只能有一个采集在运行，重复触发返回 `2001` 错误码
- 采集结果按 URL 去重（UPSERT），不会重复插入
