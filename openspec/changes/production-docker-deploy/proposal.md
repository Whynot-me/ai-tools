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
