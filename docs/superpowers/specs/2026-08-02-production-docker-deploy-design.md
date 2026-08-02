---
comet_change: production-docker-deploy
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-02-production-docker-deploy
status: final
---

# Docker Compose 生产部署设计

## 背景与目标

工程当前仅支持本地开发形态：`start.sh` 用 `go run` + `nuxt dev` 启动前后端，数据库依赖手动 `docker run` 的 `ainews-postgres` 容器。目标环境为公网云服务器，需要生产级容器化部署——一条 `docker compose up -d --build` 命令启动完整应用。

**目标：**
- 后端、前端、PostgreSQL、nginx 四服务由 Compose 一键编排
- 多阶段构建生产级镜像，SSR 正常工作，数据持久化
- nginx 统一入口 + HTTPS（域名经 `.env` 配置，占位可替换）
- 现有 `ainews-postgres` 容器数据可迁移到 compose 托管数据库
- 配置/密钥经 `.env` 注入，不进仓库

**非目标：**
- CI/CD 流水线、K8s/Swarm 编排、日志采集栈（ELK 等）
- HTTPS 证书自动签发/续期（certbot）——本期仅挂载证书，部署时提供
- 修改 `start.sh`、更新 README/CLAUDE.md 文档
- 应用层代码改造（除 `nuxt.config.ts` 一处 routeRules 代理配置外）

## 架构

```
浏览器 ──▶ nginx(:80/:443) ──┬── /        ──▶ frontend(Nuxt SSR :3000)
                             ├── /api/*   ──▶ backend(Go :8088)
                             └── /healthz ──▶ backend /healthz
frontend SSR 预取: nitro routeRules /api/** → backend:8088（容器内代理）
backend ──▶ postgres:5432（仅内部网络，不暴露公网）
```

**健康检查链（`depends_on: service_healthy` 约束启动顺序）：**

```
postgres (pg_isready -U postgres)
   └─▶ backend (/healthz 存活检查)
        └─▶ frontend (wget http://127.0.0.1:3000/ 返回 200)
             └─▶ nginx（不设健康检查，依赖 frontend 健康后启动）
```

**请求双路径：**
1. **浏览器**：同源请求 `/api/v1/...` → nginx → backend
2. **SSR 预取**：容器内 nitro 代理 `/api/**` → backend:8088（不经 nginx）

## 详细设计

### 1. backend 镜像（`backend/Dockerfile`）

**多阶段构建：**

| 阶段 | 基础镜像 | 操作 |
|---|---|---|
| builder | `golang:1.25-alpine` | `COPY go.mod go.sum` → `go mod download`（分层缓存）→ `COPY . .` → `CGO_ENABLED=0 go build -o /app/server ./cmd/server` |
| runtime | `alpine:3.20` | 安装 `tzdata ca-certificates` → 复制二进制 → 设 `TZ=Asia/Shanghai` → `EXPOSE 8088` → `ENTRYPOINT ["/app/server"]` |

**关键点：**
- `CGO_ENABLED=0` 静态编译，运行时零依赖（无需 libc、glibc）
- `tzdata`：后端按 `TIMEZONE`（默认 Asia/Shanghai）计算日报日期，alpine 精简镜像不带时区数据
- `ca-certificates`：采集器需访问 GitHub/HN/ArXiv/NewsAPI/LLM 等 HTTPS 源
- **不需要 `.env` 加载逻辑**：`main.go` loadConfig 全走 `os.Getenv`（`main.go:68` DSN、`main.go:72` LISTEN_ADDR），compose `environment` 注入即零改造通路

**`backend/.dockerignore`**：`.env`、`*.log`、`bin/`、`dist/`、测试文件等。

### 2. frontend 镜像（`frontend/Dockerfile`）

**多阶段构建：**

| 阶段 | 基础镜像 | 操作 |
|---|---|---|
| builder | `node:22-alpine` | `COPY package.json package-lock.json` → `npm ci`（分层缓存）→ `COPY . .` → 注入 build ARG → `npm run build`（`nuxt build`） |
| runtime | `node:22-alpine` | `COPY --from=builder /app/.output ./.output` → `EXPOSE 3000` → `CMD ["node", ".output/server/index.mjs"]` |

**关键点（runtimeConfig.public 构建期内联）：**
- `apiBase`、`useMock` 属于 `runtimeConfig.public`，`nuxt build` 时**内联进客户端 bundle**，运行期 `process.env` 只影响 SSR 侧
- 因此必须以 build-time ARG 固定（否则浏览器端与 SSR 端配置不一致导致 hydration 错位或空页面）：

```dockerfile
ARG NUXT_PUBLIC_API_BASE=
ARG NUXT_PUBLIC_USE_MOCK=false
ENV NUXT_PUBLIC_API_BASE=$NUXT_PUBLIC_API_BASE \
    NUXT_PUBLIC_USE_MOCK=$NUXT_PUBLIC_USE_MOCK
```

- `compose` 构建时通过 `build.args` 注入：`NUXT_PUBLIC_API_BASE=`（相对路径）、`NUXT_PUBLIC_USE_MOCK=false`
- `apiBase=''` 时 `useApi.ts:33` 的 `${apiBase}/api/v1/...` 拼接为 `/api/v1/...` 相对路径，浏览器同源直达 nginx，SSR 走 nitro 代理

**`frontend/.dockerignore`**：`node_modules`、`.output`、`.nuxt`、`__tests__`、`.env`、`*.log` 等。

### 3. `frontend/nuxt.config.ts` 修改（约 5 行）

```ts
routeRules: {
  '/api/**': { proxy: 'http://backend:8088/api/**' },
},
```

SSR 容器内预取 `/api/v1/news` 时 nitro 将请求转发到 backend 服务；浏览器端请求不受影响（走 nginx 同源代理）。

### 4. `docker-compose.yml`

| 服务 | 镜像 | 关键配置 |
|---|---|---|
| postgres | `postgres:15-alpine` | 命名卷 `pgdata:/var/lib/postgresql/data`；健康检查 `pg_isready -U postgres`；**不映射 5432 端口** |
| backend | `build: ./backend` | `depends_on: postgres: {condition: service_healthy}`；健康检查 `wget -qO- http://127.0.0.1:8088/healthz`；`LISTEN_ADDR=:8088`；`environment` 注入 DSN/LLM_*/ADMIN_TOKEN/限流/TIMEZONE |
| frontend | `build: {context: ./frontend, args: {NUXT_PUBLIC_API_BASE: '', NUXT_PUBLIC_USE_MOCK: 'false'}}` | `depends_on: backend: {condition: service_healthy}`；健康检查 `wget -qO- http://127.0.0.1:3000/` |
| nginx | `nginx:alpine` | 端口 `80:80`、`443:443`；挂载证书目录；模板 + entrypoint 注入 |

**通用配置：**
- 单 bridge 网络（默认网络即可），不暴露 postgres/backend 端口到宿主机
- 全部服务 `restart: unless-stopped`
- `.env`（gitignored）位于根目录，compose 自动读取注入 `environment`

### 5. nginx 配置与 TLS（`nginx/` 目录，新文件）

**目录结构：**
```
nginx/
├── entrypoint.sh           # 证书存在性判断 → 选择模板 → envsubst → exec nginx
├── nginx-http.conf.template   # 仅 80（证书缺失时启用）
└── nginx-https.conf.template  # 80 + 443（证书就绪时启用）
```

**entrypoint 逻辑：**
1. 检查 `$SSL_CERT_PATH` / `$SSL_KEY_PATH` 指向的文件是否存在
2. 存在 → 用 https 模板；缺失 → 用 http 模板（**降级仅 80，不影响启动**）
3. `envsubst '${DOMAIN}'` 注入 server_name
4. `exec nginx -g 'daemon off;'`

**HTTPS 模板要点：**
- `server_name $DOMAIN;`（来自 `.env`）
- 80 → 443 301 重定向
- 443：`ssl_certificate $SSL_CERT_PATH; ssl_certificate_key $SSL_KEY_PATH;` + 代理到 frontend/backend
- `location /api/` → `proxy_pass http://backend:8088/api/;`
- `location /healthz` → `proxy_pass http://backend:8088/healthz;`（直通健康检查）
- 其余 → `proxy_pass http://frontend:3000;`

**`.env` 新增变量：** `DOMAIN`、`SSL_CERT_PATH`、`SSL_KEY_PATH`（宿主机路径，挂载进容器）。

### 6. 根目录 `.env.example`

模板覆盖：`DOMAIN`、`DSN`（`host=postgres ...`）、`LISTEN_ADDR=:8088`、`ADMIN_TOKEN`、`NEWSAPI_KEY`、`LLM_API_KEY/BASE_URL/MODEL`、`RATE_LIMIT_RATE/BURST`、`TIMEZONE`、`SSL_CERT_PATH`、`SSL_KEY_PATH`。真实 `.env` 已被 `.gitignore` 覆盖。

### 7. 数据迁移（`scripts/migrate-pgdata.sh`）

```bash
./scripts/migrate-pgdata.sh <源容器名> <目标compose服务名> [--force]
```

**流程：**
1. 校验源容器运行中、目标 compose postgres 健康
2. `docker exec <源> pg_dump -U postgres -Fc <db>` 落盘备份 `migration-backup-<timestamp>.dump.gz`（**先备份再动目标库**）
3. 若目标库已有数据（非空表）且未传 `--force` → 警告并交互确认；`--force` 跳过确认（幂等提示，不静默覆盖）
4. 目标库清空相关表（TRUNCATE）→ `pg_restore -U postgres -d ainews --no-owner --no-privileges` 导入
5. 验证：对比源/目标关键表行数（articles、projects、collection_runs、briefs），输出迁移报告

**失败回滚**：迁移失败时用步骤 2 的备份文件可恢复；compose 环境 `docker compose down`（保留卷）后旧容器 `docker start` 即可恢复旧环境。

## 边界条件

| 场景 | 行为 |
|---|---|
| `LLM_API_KEY` 未设置 | 后端照常启动，简报功能自动关闭（`/ready` 返回 `brief.enabled=false`） |
| `NEWSAPI_KEY` 未设置 | 采集器静默跳过该源 |
| TLS 证书文件不存在 | nginx 降级仅 80 服务，不影响启动 |
| `DOMAIN` 为空 | envsubst 注入空值，server_name 空但配置合法可启动 |
| 前端 mock 误开 | 构建期强制 `NUXT_PUBLIC_USE_MOCK=false`，杜绝空页面 |
| postgres 容器重建 | 命名卷数据保留 |
| 迁移目标库已有数据 | 非 `--force` 时交互警告，不静默覆盖 |
| backend 健康检查失败 | compose 标记 unhealthy，nginx 依赖不满足不启动（`depends_on` 链） |

## 测试策略

### 构建期验证
- `docker compose config`：校验编排合法性（依赖链、端口、卷挂载、env 注入）
- `docker compose build`：backend/frontend 镜像构建通过

### 冒烟测试（任务 6.2，必须通过）
- `docker compose up -d` 后 `curl http://localhost/` 返回页面，且 HTML 含 SSR 预取数据（`__NUXT_DATA__` 含文章条目，验证双层代理连通）
- `curl http://localhost/api/v1/news` 返回 JSON（nginx → backend）
- `curl http://localhost/healthz`、`curl http://localhost/ready` 返回健康状态
- 边界：`.env` 去掉 `LLM_API_KEY` 时 `/ready` 显示 `brief.enabled=false`；去掉证书路径时 nginx 仅 80 正常服务

### 持久化验证（任务 6.3）
- `docker compose down` 后 `docker compose up -d`，数据仍在（命名卷）

### 数据迁移验证（任务 5.2 配套）
- 迁移后 `/api/v1/news`、`/api/v1/projects` 返回历史数据；`/api/v1/briefs/today` 正常

## 实施顺序

1. 1.x backend 镜像 + .dockerignore
2. 2.x frontend 镜像 + .dockerignore + nuxt.config.ts routeRules
3. 3.x docker-compose.yml（含健康检查链）
4. 4.x nginx 目录（模板 + entrypoint）
5. 5.x .env.example + 迁移脚本
6. 6.x 构建 + 冒烟 + 持久化验证

## 需求/范围缺口（Spec Patch）

| 文件 | 变更 |
|---|---|
| `specs/docker-deployment/spec.md` | TLS requirement 增加 Scenario：**WHEN 证书文件不存在 THEN nginx 容器正常启动且 80 端口正常服务** |
| `proposal.md` | Impact 新增文件清单补充 `nginx/entrypoint.sh`、`nginx/nginx-http.conf.template`、`nginx/nginx-https.conf.template` |

其余 7 个 requirement 的验收场景已覆盖核心成功路径与关键边界，无需补充。
