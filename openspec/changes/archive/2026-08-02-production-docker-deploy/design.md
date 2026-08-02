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
- [后端 LISTEN_ADDR 默认 8088 与 CLAUDE.md 记录的 8080 不一致] → 容器内以 `.env` 显式设定 `LISTEN_ADDR=:8088`，nginx 代理目标与之对齐

## Migration Plan

1. 构建并验证镜像：`docker compose build`，本地（或服务器）`docker compose up -d` 冒烟
2. 确认 `.env` 配置（DSN 指向 `postgres` 服务、`LISTEN_ADDR=:8088`、`ADMIN_TOKEN`、`LLM_*`、`DOMAIN`、证书路径）
3. 停旧容器：`docker stop ainews-postgres`（保留数据）
4. 首次 `docker compose up -d`（postgres 新卷空库）
5. 运行 `scripts/migrate-pgdata.sh <旧容器> postgres` 迁移数据
6. 验证：`curl https://<域名>` HTML 含 SSR 数据、`/api/v1/news` 返回、`/ready` 健康
7. 回滚：`docker compose down` 保留卷，旧容器 `docker start` 即可恢复旧环境

## Open Questions

- 证书提供方式：用户自备证书文件，还是后续增加 certbot 自动签发？（本期挂载路径配置化，两者皆可接入）
- 是否需要为前端静态资源加 nginx 缓存层（`proxy_cache`）？当前 SSR 场景收益有限，列为可选项
