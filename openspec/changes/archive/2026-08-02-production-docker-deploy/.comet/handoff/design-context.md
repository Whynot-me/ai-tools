# Comet Design Handoff

- Change: production-docker-deploy
- Phase: design
- Mode: compact
- Context hash: d23b92a794288f33748eadd54c5adf3420a69b9c4369573634edee63ced5e372

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/production-docker-deploy/proposal.md

- Source: openspec/changes/production-docker-deploy/proposal.md
- Lines: 1-32
- SHA256: c7a024e564c39d297a19e1b50fd7d002f283ee28aa966c1ce466bca4f9ce846c

```md
## Why

目前工程只能通过 `start.sh` 本地启动（`go run` + `nuxt dev` + 外部手动创建的 postgres 容器），无法直接部署到公网云服务器。需要将后端、前端、数据库、nginx 统一容器化并通过 Docker Compose 编排，实现生产级一键部署与对外访问。

## What Changes

- 新增 `backend/Dockerfile`：多阶段构建（golang:1.25 编译 → 精简运行时），暴露 8088
- 新增 `frontend/Dockerfile`：多阶段构建（node:22 安装依赖 → `nuxt build` → node 运行 `.output` SSR），暴露 3000
- 新增 `docker-compose.yml`：编排 4 个服务（backend、frontend、postgres、nginx），单网络 + 命名卷持久化 + 健康检查 + 依赖顺序
- 新增 nginx 统一入口：`/` → frontend:3000，`/api` → backend:8088，监听 80 + 443（TLS），域名通过 `.env` 占位配置
- 新增根目录 `.env.example`：域名、DSN、LLM、ADMIN_TOKEN、限流、时区等配置模板（`.env` 已被 gitignore 覆盖）
- 修改 `frontend/nuxt.config.ts`：新增 nitro `routeRules` 代理 `/api/**` → backend（SSR 内部预取连通，配合 nginx 外部代理）
- PostgreSQL 由 compose 托管（postgres:15 + 命名卷），替代现有手动容器
- 数据迁移：`pg_dump` 导出现有 `ainews-postgres` 数据 → 导入 compose 新卷（保留历史采集数据）
- TLS：nginx 挂载证书，443 对外；本期含证书挂载与配置，证书来源（真实/自签）部署时通过 `.env` 指定

## Capabilities

### New Capabilities

- `docker-deployment`: Docker Compose 生产部署能力，涵盖容器镜像构建、服务编排、网络与数据卷、健康检查、nginx 统一入口（含 TLS）、配置注入与数据迁移

### Modified Capabilities

<!-- 无：现有 spec（api-rate-limiting、daily-brief 等）均为功能级需求，本次部署变更不改变其行为要求 -->

## Impact

- 新增文件：`backend/Dockerfile`、`backend/.dockerignore`、`frontend/Dockerfile`、`frontend/.dockerignore`、`docker-compose.yml`、`.env.example`、`scripts/migrate-pgdata.sh`（数据迁移脚本）、`nginx/entrypoint.sh` 与 nginx 配置模板（`nginx-http.conf.template`、`nginx-https.conf.template`）
- 修改文件：`frontend/nuxt.config.ts`（routeRules 代理，约 5 行）
- 镜像依赖：`golang:1.25`、`node:22-alpine`、`nginx:alpine`、`postgres:15`
- 外部系统：公网云服务器、域名 DNS（部署期配置，不在代码仓库内）
```

## openspec/changes/production-docker-deploy/design.md

- Source: openspec/changes/production-docker-deploy/design.md
- Lines: 1-96
- SHA256: 6e4f0574600d4e26dfdaf617478e1b62a2cc5245679b10470d4f2db951a928cb

[TRUNCATED]

```md
## Context

工程现状为本地开发形态：`start.sh` 用 `go run` + `nuxt dev` 启动前后端，数据库依赖手动 `docker run` 的 `ainews-postgres` 容器。目标环境为**公网云服务器**，需要生产级容器化部署。

关键事实：
- 后端 Go 1.25 + Gin，入口 `cmd/server/main.go`，默认监听 `:8088`，配置全部经 `os.Getenv` 读取（无 .env 文件加载逻辑），GORM AutoMigrate 在启动时自动建表
- 前端 Nuxt 3.15 SSR，`nuxt build` 产出 `.output/`，`useFetch` 以 `${apiBase}/api/v1/...` 拼接地址，`NUXT_PUBLIC_API_BASE` 默认 `http://localhost:8080`、默认 mock 开启
- nginx 统一入口方案下，浏览器与 SSR 两个调用路径都必须能到达后端
- 现有 `ainews-postgres` 容器（postgres:15）存有历史采集数据，需迁移

```
浏览器 ──▶ nginx(:80/:443) ──┬── /       ──▶ frontend(Nuxt SSR :3000)
                              └── /api/*  ──▶ backend(Go :8088)
                                                  │
                                                  ▼
                                            postgres(:5432, 命名卷)
```

## Goals / Non-Goals

**Goals:**
- 一条 `docker compose up -d --build` 命令在云服务器上启动完整应用
- 生产级镜像（多阶段构建）、SSR 正常工作、数据持久化
- nginx 统一入口 + HTTPS（域名经 `.env` 配置，占位可替换）
- 现有数据迁移到 compose 托管数据库
- 配置/密钥经 `.env` 注入，不进仓库

**Non-Goals:**
- CI/CD 流水线、K8s/Swarm 编排、日志采集栈（ELK 等）
- HTTPS 证书自动签发/续期（certbot 等）— 本期仅挂载证书，部署时提供
- 修改 `start.sh`、更新 README/CLAUDE.md 文档
- 应用层代码改造（除 nuxt.config.ts 一处代理配置外）

## Decisions

### D1：Docker Compose 编排 4 服务
`docker-compose.yml` 定义 backend、frontend、postgres、nginx 四服务，单 bridge 网络，`depends_on` 用 `service_healthy` 约束启动顺序。
- **备选**：K8s/Swarm（对单机部署过重）；分散 docker run 脚本（回到手动编排，违背一键目标）
- **理由**：Compose 是单机多容器编排的标准方案，与现有 docker 工具链一致

### D2：nginx 统一入口 + 相对路径 apiBase + nitro routeRules 代理
- nginx：`location /api/` → `proxy_pass http://backend:8088/api/`；其余 → `frontend:3000`；80 → 443 301
- 前端：`NUXT_PUBLIC_API_BASE=`（相对路径，浏览器请求 `/api/v1/...` 同源直达 nginx）
- `nuxt.config.ts` 增加 `routeRules: { '/api/**': { proxy: 'http://backend:8088/api/**' } }`，让 SSR 容器内预取走 nitro 代理到 backend
- **备选 A**：`NUXT_PUBLIC_API_BASE=http://<公网IP/域名>` — 零代码改动，但 SSR 时容器需回环访问自身公网地址，NAT hairpin 场景会失败，且公网地址硬编码进构建
- **备选 B**：apiBase 指向容器 hostname `http://backend:8088` — SSR 正常但浏览器端无法解析 `backend`，客户端导航全部失败
- **理由**：相对路径 + 双层代理（nginx 管浏览器、nitro 管 SSR）对两种调用路径都健壮，且不暴露后端端口

### D3：多阶段镜像构建
- 后端：`golang:1.25-alpine` 构建 → `alpine` 运行时（含 `CGO_ENABLED=0` 静态编译），暴露 8088
- 前端：`node:22-alpine` 安装依赖 → `nuxt build` → 运行时 `node .output/server/index.mjs`（默认 3000）
- **备选**：distroless 运行时（更小更安全，但调试/时区配置不便，且需额外 tzdata 处理）
- **理由**：alpine 体积小且便于注入时区（Asia/Shanghai 需 tzdata 包）

### D4：compose 托管 PostgreSQL + 命名卷
postgres:15，`PGDATA` 挂载命名卷 `pgdata:/var/lib/postgresql/data`，健康检查 `pg_isready`，backend 的 DSN 指向服务名 `postgres`。
- **备选**：继续外部容器 — 违背"一键部署"目标
- **理由**：命名卷保证容器重建数据不丢

### D5：TLS 配置化（占位域名）
`.env` 定义 `DOMAIN`、`SSL_CERT_PATH`、`SSL_KEY_PATH`（宿主机路径挂载进 nginx）；nginx server_name 与证书路径从环境变量注入（compose 用 `environment`/`env_file` + nginx 模板或 `sub_filter`）。
- **备选**：硬编码域名/证书到仓库 — 泄露环境细节，换域名要改代码
- **理由**：部署时替换 `.env` 即可完成 TLS 切换

### D6：数据迁移脚本
`scripts/migrate-pgdata.sh`：`docker exec <旧容器> pg_dump` 导出 → 管道 `docker compose exec -T postgres psql` 导入新库；先清空目标库再导入（`ON CONFLICT` 不适用的表直接覆盖），保留历史数据。
- **理由**：一次性迁移操作，脚本化避免手工步骤遗漏

### D7：配置注入
根目录 `.env`（已 gitignore）→ compose 自动读取 → `environment` 传给各容器；提供 `.env.example` 模板。后端无需改动即读取容器环境变量。
- **理由**：后端走 `os.Getenv`，compose 环境注入是零改造通路

## Risks / Trade-offs

- [SSR 代理在 Nuxt 版本间行为差异] → 构建后本地 `curl` 页面确认 HTML 含预取数据（验收场景强制检查）
- [前端 mock 模式误开导致空页面] → compose 中强制 `NUXT_PUBLIC_USE_MOCK=false`
- [TLS 证书未就绪导致 443 起不来] → nginx 配置证书挂载可空（缺证书时仅 80 服务，README 提示）；或 443 配置就绪才启用
- [数据迁移失败导致历史数据丢失] → 迁移脚本先 `pg_dump` 落盘备份再导入；迁移前提示确认
- [公网服务器无法访问 GitHub/HN/ArXiv 采集源] → 属环境网络问题，不在代码范围；采集失败由现有 SourceResult 记录，不影响部署
- [postgres 端口暴露公网] → 仅暴露内部网络，不映射 `5432` 到宿主机
```

Full source: openspec/changes/production-docker-deploy/design.md

## openspec/changes/production-docker-deploy/tasks.md

- Source: openspec/changes/production-docker-deploy/tasks.md
- Lines: 1-34
- SHA256: 9c17cfcb1d5592eb9db0b53ef4c9d8235890c4fe154c6bad7c0f88c9fbbe5dfd

```md
## 1. 后端镜像

- [ ] 1.1 编写 `backend/Dockerfile`（golang:1.25-alpine 多阶段构建，CGO_ENABLED=0 静态编译，alpine 运行时，暴露 8088）
- [ ] 1.2 编写 `backend/.dockerignore`（排除 .env、测试、日志等）

## 2. 前端镜像与 SSR 连通

- [ ] 2.1 编写 `frontend/Dockerfile`（node:22-alpine 安装依赖 → nuxt build → node 运行 .output SSR）
- [ ] 2.2 编写 `frontend/.dockerignore`（排除 node_modules、.output、测试等）
- [ ] 2.3 修改 `frontend/nuxt.config.ts`：新增 `routeRules` 将 `/api/**` 代理到 `http://backend:8088/api/**`

## 3. Compose 编排

- [ ] 3.1 编写根目录 `docker-compose.yml`：backend、frontend、postgres、nginx 四服务，单 bridge 网络
- [ ] 3.2 postgres 服务：postgres:15 + 命名卷 `pgdata` 持久化 + `pg_isready` 健康检查，不暴露 5432 到宿主机
- [ ] 3.3 backend 服务：`depends_on` postgres（service_healthy），`/healthz` 健康检查，`LISTEN_ADDR=:8088`，环境变量经 `.env` 注入
- [ ] 3.4 frontend 服务：`NUXT_PUBLIC_USE_MOCK=false`、相对路径 `NUXT_PUBLIC_API_BASE`、`depends_on` backend（service_healthy）

## 4. nginx 统一入口与 TLS

- [ ] 4.1 编写 nginx 配置（或模板）：`/api/` → backend:8088，其余 → frontend:3000，`/healthz` 直通
- [ ] 4.2 nginx 服务：80/443 端口映射，server_name 与证书路径经 `.env`（`DOMAIN`、`SSL_CERT_PATH`、`SSL_KEY_PATH`）注入
- [ ] 4.3 HTTP 80 → HTTPS 443 301 重定向（证书缺失时降级为仅 80，不影响启动）

## 5. 配置与数据迁移

- [ ] 5.1 编写根目录 `.env.example`（DOMAIN、DSN、LISTEN_ADDR、ADMIN_TOKEN、NEWSAPI_KEY、LLM_*、RATE_LIMIT_*、TIMEZONE、证书路径）
- [ ] 5.2 编写 `scripts/migrate-pgdata.sh`：pg_dump 导出旧容器 → 导入 compose postgres，迁移前落盘备份，含幂等提示

## 6. 验证

- [ ] 6.1 `docker compose build` 全镜像构建通过
- [ ] 6.2 本地冒烟：`docker compose up -d` 后 `curl http://localhost` 返回页面且 HTML 含 SSR 预取数据，`/api/v1/news`、`/healthz`、`/ready` 正常
- [ ] 6.3 重启持久化验证：`docker compose restart` 或 down/up 后数据仍在
```

## openspec/changes/production-docker-deploy/specs/docker-deployment/spec.md

- Source: openspec/changes/production-docker-deploy/specs/docker-deployment/spec.md
- Lines: 1-121
- SHA256: e4ac7b8049f33e6c626068f662b1e3ef240dec0ae9594c228fd80e0697c3e47b

[TRUNCATED]

```md
## ADDED Requirements

### Requirement: 全栈服务可由 Docker Compose 一键编排

系统 SHALL 提供 `docker-compose.yml`，定义 backend、frontend、postgres、nginx 四个服务，单个 `docker compose up -d --build` 命令即可在公网云服务器上启动完整应用。

#### Scenario: 一键启动全部服务

- **WHEN** 在云服务器项目根目录执行 `docker compose up -d --build`
- **THEN** 四个服务全部创建并运行，postgres 数据库自动迁移表结构，nginx 统一入口监听 80/443 端口

#### Scenario: 服务依赖与启动顺序

- **WHEN** compose 启动时
- **THEN** postgres 先于 backend 启动，backend 健康检查通过后 frontend 与 nginx 才视为就绪

### Requirement: 后端与前端镜像多阶段构建

系统 SHALL 提供 `backend/Dockerfile` 与 `frontend/Dockerfile`，均使用多阶段构建：编译/构建阶段与运行阶段分离，运行镜像最小化。

#### Scenario: 后端镜像构建

- **WHEN** 使用 `backend/Dockerfile` 构建后端镜像
- **THEN** 在 golang 阶段编译出 Go 1.25 二进制，复制到精简运行时镜像，容器内监听 `:8088`

#### Scenario: 前端镜像构建

- **WHEN** 使用 `frontend/Dockerfile` 构建前端镜像
- **THEN** 在 node 阶段执行 `nuxt build`，运行阶段以 node 启动 `.output` SSR 服务，容器内监听 `:3000`

### Requirement: nginx 统一入口反向代理

系统 SHALL 提供 nginx 配置，作为对外唯一入口：`/` 请求代理到 frontend:3000，`/api/` 请求代理到 backend:8088，客户端与后端 API 同源访问。

#### Scenario: 页面与 API 分流

- **WHEN** 浏览器请求 `http://<host>/` 或任意非 `/api` 路径
- **THEN** nginx 将请求代理到 frontend 服务，返回渲染后的页面

- **WHEN** 浏览器请求 `http://<host>/api/v1/news`
- **THEN** nginx 将请求代理到 backend 服务，后端 `:8088` 响应并原样返回

#### Scenario: 后端直连健康检查

- **WHEN** 请求 `http://<host>/healthz`
- **THEN** nginx 代理到 backend 的 `/healthz` 并返回后端健康状态

### Requirement: 前端 SSR 与客户端 API 连通

系统 SHALL 保证前端在容器内 SSR 预取与浏览器端请求均能访问后端 API：前端 `NUXT_PUBLIC_API_BASE` 使用相对路径，并通过 nitro `routeRules` 将 `/api/**` 代理到 backend 服务。

#### Scenario: SSR 预取数据

- **WHEN** 前端容器在服务端渲染页面并预取 `/api/v1/news`
- **THEN** nitro 代理将请求转发到 backend 容器，SSR HTML 包含预取数据而非空壳

#### Scenario: 浏览器端导航请求

- **WHEN** 浏览器在已加载页面内导航触发客户端请求 `/api/v1/briefs/today`
- **THEN** 请求经 nginx 同源代理到 backend，正常返回数据

### Requirement: PostgreSQL 由 compose 托管并持久化

系统 SHALL 在 compose 中定义 postgres:15 服务，数据目录挂载命名卷，容器重建后数据不丢失。

#### Scenario: 数据持久化

- **WHEN** postgres 容器被删除并重新创建
- **THEN** 命名卷中的数据（文章、项目、采集运行记录、简报）完整保留

#### Scenario: 数据库健康检查

- **WHEN** postgres 容器启动
- **THEN** 通过 `pg_isready` 健康检查确认数据库可用后才允许 backend 依赖就绪

### Requirement: 配置经 .env 注入且不进入仓库

系统 SHALL 提供根目录 `.env.example` 模板，真实 `.env` 被 gitignore 忽略；DSN、LLM、ADMIN_TOKEN、限流、TLS 域名等配置均由环境变量注入容器。

#### Scenario: 敏感配置注入
```

Full source: openspec/changes/production-docker-deploy/specs/docker-deployment/spec.md

