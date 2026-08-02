## 1. 后端镜像

- [x] 1.1 编写 `backend/Dockerfile`（golang:1.25-alpine 多阶段构建，CGO_ENABLED=0 静态编译，alpine 运行时，暴露 8088）
- [x] 1.2 编写 `backend/.dockerignore`（排除 .env、测试、日志等）

## 2. 前端镜像与 SSR 连通

- [x] 2.1 编写 `frontend/Dockerfile`（node:22-alpine 安装依赖 → nuxt build → node 运行 .output SSR）
- [x] 2.2 编写 `frontend/.dockerignore`（排除 node_modules、.output、测试等）
- [x] 2.3 修改 `frontend/nuxt.config.ts`：新增 `routeRules` 将 `/api/**` 代理到 `http://backend:8088/api/**`

## 3. Compose 编排

- [ ] 3.1 编写根目录 `docker-compose.yml`：backend、frontend、postgres、nginx 四服务，单 bridge 网络
- [ ] 3.2 postgres 服务：postgres:15 + 命名卷 `pgdata` 持久化 + `pg_isready` 健康检查，不暴露 5432 到宿主机
- [ ] 3.3 backend 服务：`depends_on` postgres（service_healthy），`/healthz` 健康检查，`LISTEN_ADDR=:8088`，环境变量经 `.env` 注入
- [ ] 3.4 frontend 服务：`NUXT_PUBLIC_USE_MOCK=false`、相对路径 `NUXT_PUBLIC_API_BASE`、`depends_on` backend（service_healthy）

## 4. nginx 统一入口与 TLS

- [x] 4.1 编写 nginx 配置（或模板）：`/api/` → backend:8088，其余 → frontend:3000，`/healthz` 直通
- [ ] 4.2 nginx 服务：80/443 端口映射，server_name 与证书路径经 `.env`（`DOMAIN`、`SSL_CERT_PATH`、`SSL_KEY_PATH`）注入
- [x] 4.3 HTTP 80 → HTTPS 443 301 重定向（证书缺失时降级为仅 80，不影响启动）

## 5. 配置与数据迁移

- [ ] 5.1 编写根目录 `.env.example`（DOMAIN、DSN、LISTEN_ADDR、ADMIN_TOKEN、NEWSAPI_KEY、LLM_*、RATE_LIMIT_*、TIMEZONE、证书路径）
- [ ] 5.2 编写 `scripts/migrate-pgdata.sh`：pg_dump 导出旧容器 → 导入 compose postgres，迁移前落盘备份，含幂等提示

## 6. 验证

- [ ] 6.1 `docker compose build` 全镜像构建通过
- [ ] 6.2 本地冒烟：`docker compose up -d` 后 `curl http://localhost` 返回页面且 HTML 含 SSR 预取数据，`/api/v1/news`、`/healthz`、`/ready` 正常
- [ ] 6.3 重启持久化验证：`docker compose restart` 或 down/up 后数据仍在
