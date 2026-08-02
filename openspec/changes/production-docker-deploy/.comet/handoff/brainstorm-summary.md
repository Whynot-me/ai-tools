# Brainstorm Summary

- Change: production-docker-deploy
- Date: 2026-08-02

## 确认的技术方案（用户已确认，2026-08-02）

- **部署形态**：docker compose 编排 4 服务（backend / frontend / postgres / nginx），单 bridge 网络，`depends_on` + `service_healthy` 约束启动顺序，一键 `docker compose up -d --build` 部署到公网云服务器
- **前后端连通**：nginx 统一入口（`/` → frontend:3000，`/api/` → backend:8088，`/healthz` 直通），前端 `NUXT_PUBLIC_API_BASE=` 相对路径，nuxt.config.ts 增加 nitro `routeRules: {'/api/**': {proxy: 'http://backend:8088/api/**'}}` 让 SSR 容器内预取走代理；浏览器端请求走 nginx 同源代理（双层代理）
- **多阶段镜像**：backend golang:1.25-alpine 编译（CGO_ENABLED=0 静态）+ runtime alpine 安装 tzdata + ca-certificates，暴露 8088；frontend node:22-alpine 安装依赖 → `nuxt build`（NUXT_PUBLIC_* 作为 build-time ARG 固定）→ node 运行 `.output` SSR 暴露 3000
- **数据库**：postgres:15 + 命名卷 `pgdata` 持久化 + `pg_isready` 健康检查，不暴露 5432 到宿主机，DSN 指向服务名 `postgres`
- **nginx TLS**：entrypoint 按证书文件是否存在选择 纯80 / 80+443 配置模板，官方 envsubst 注入 `DOMAIN`；证书缺失 → 仅 80 服务不崩溃；证书就绪 → 80 → 443 301
- **配置注入**：根目录 .env（gitignore）→ compose environment → 容器环境变量，后端零改动（os.Getenv）；提供 .env.example 模板
- **数据迁移**：scripts/migrate-pgdata.sh，`docker exec <旧容器> pg_dump -Fc` 导出（先落盘 .dump.gz 备份）→ 目标库非空则警告并要求确认（--force 跳过）→ 清空相关表 → `pg_restore` 导入 → 验证行数
- **范围边界**：不含 CI/CD、K8s、日志栈、certbot 自动签发、修改 start.sh、README/CLAUDE.md

## 关键取舍与风险

- SSR 代理在 Nuxt 版本间行为差异 → 构建后 curl 页面确认 HTML 含预取数据（验收强制检查）
- 前端 mock 误开导致空页面 → compose 构建期强制 `NUXT_PUBLIC_USE_MOCK=false`（runtimeConfig.public 构建期内联客户端 bundle）
- TLS 证书未就绪导致 443 起不来 → entrypoint 模板选择降级仅 80
- 数据迁移失败导致历史数据丢失 → 先 pg_dump 落盘备份再导入；迁移前提示确认
- postgres 端口暴露公网 → 仅内部网络，不映射 5432
- 后端 LISTEN_ADDR 默认 8088 与 CLAUDE.md 记录的 8080 不一致 → 容器内 .env 显式 `LISTEN_ADDR=:8088`，nginx 代理目标对齐

## 测试策略

- `docker compose config` 校验编排合法性
- `docker compose build` 全镜像构建通过
- 冒烟：up -d 后 curl 首页 HTML 含 SSR 预取数据、`/api/v1/news`、`/healthz`、`/ready` 正常
- 重启持久化验证：down/up 后数据仍在
- 边界：LLM_API_KEY 缺失时 brief.enabled=false、NEWSAPI_KEY 缺失静默跳过、证书缺失仅 80 服务

## Spec Patch

- **TLS requirement 补充验收场景**：WHEN 证书文件不存在 THEN nginx 容器正常启动且 80 端口正常服务（降级仅 80）
- **proposal.md Impact 补记**：新增文件清单补充 nginx 配置模板 + entrypoint 脚本（约 2-3 个文件）
- 其余 7 个 requirement 的验收场景已覆盖核心成功路径与关键边界，无需补充
