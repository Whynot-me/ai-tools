---
change: production-docker-deploy
design-doc: docs/superpowers/specs/2026-08-02-production-docker-deploy-design.md
base-ref: 0b55a9dff08954e85da178f8a89bae52f6484aa9
archived-with: 2026-08-02-production-docker-deploy
---

# Docker Compose 生产部署实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将全栈工程（Go 后端 + Nuxt3 前端 + PostgreSQL + nginx）容器化，用一条 `docker compose up -d --build` 命令在公网云服务器上一键部署完整应用。

**Architecture:** 四服务 compose 编排（backend/frontend/postgres/nginx），单 bridge 网络 + 命名卷持久化 + `depends_on: service_healthy` 健康检查链。nginx 作为对外唯一入口（`/` → frontend:3000，`/api/` → backend:8088，`/healthz` 直通）；前端 `NUXT_PUBLIC_API_BASE` 相对路径 + nitro `routeRules` 双层代理保证浏览器与 SSR 两条调用路径都能到达后端。

**Tech Stack:** Docker Compose v2、golang:1.25-alpine、node:22-alpine、nginx:alpine、postgres:15-alpine、Nuxt 3.15（nitro routeRules proxy）、envsubst 模板注入。

## Global Constraints

- 计划中文输出；每个 task 独立可验收并单独 git commit
- 镜像基础版本固定：`golang:1.25-alpine`（builder）/ `alpine:3.20`（runtime）/ `node:22-alpine` / `nginx:alpine` / `postgres:15-alpine`
- backend 运行时镜像必须装 `tzdata`（TIMEZONE=Asia/Shanghai 日期计算）与 `ca-certificates`（采集器/LLM HTTPS 访问）；`CGO_ENABLED=0` 静态编译
- frontend 的 `NUXT_PUBLIC_*` 属 `runtimeConfig.public`，**必须**作为 build-time ARG 固定（构建期内联进客户端 bundle）；compose 强制 `NUXT_PUBLIC_USE_MOCK=false`（mock 误开会空页面）
- postgres **不得**映射 5432 端口到宿主机（仅内部网络）；backend 同理不映射 8088
- `.env`（已 gitignore）→ compose 自动读取 → `environment` 注入容器；后端零代码改造（全走 `os.Getenv`），唯一源码修改是 `frontend/nuxt.config.ts`
- TLS：证书缺失时 nginx 降级仅 80 服务，不影响启动；证书就绪时 80 → 443 301 重定向
- 范围外（Non-Goals）：CI/CD、K8s/Swarm、日志采集栈、certbot 自动签发、修改 `start.sh`、更新 README/CLAUDE.md 文档
- 冒烟种子数据标题 `Docker 冒烟测试种子文章` 只存在于 DB 中（不在 mock 数据里），用于同时证明 nitro 代理连通且 mock 已关闭

archived-with: 2026-08-02-production-docker-deploy
---

## File Structure

| 文件 | 操作 | 职责 |
|---|---|---|
| `backend/Dockerfile` | 新建 | 多阶段构建：golang:1.25-alpine 编译静态二进制 → alpine:3.20 运行时（tzdata + ca-certificates），监听 8088 |
| `backend/.dockerignore` | 新建 | 排除 .env、测试、日志、构建产物，最小化构建上下文 |
| `frontend/Dockerfile` | 新建 | 多阶段构建：node:22-alpine `npm ci` + build ARG 注入 + `nuxt build` → 运行时 `node .output/server/index.mjs`，监听 3000 |
| `frontend/.dockerignore` | 新建 | 排除 node_modules、.output、.nuxt、测试、.env 等 |
| `frontend/nuxt.config.ts` | 修改 | ① `runtimeConfig.public.apiBase` 改 `??`（使空串相对路径生效）；② 新增 `routeRules` 将 `/api/**` 代理到 backend:8088 |
| `docker-compose.yml` | 新建 | 编排四服务 + 健康检查链 + 命名卷 pgdata + `.env` 注入 + nginx 挂载 |
| `nginx/entrypoint.sh` | 新建 | 证书存在性判断 → 选择模板 → `envsubst` 注入变量 → 启动 nginx；删除镜像自带 default.conf |
| `nginx/nginx-http.conf.template` | 新建 | 仅 80（证书缺失时启用）：`/api/` → backend:8088，其余 → frontend:3000 |
| `nginx/nginx-https.conf.template` | 新建 | 80 → 443 301 + 443 ssl（证书就绪时启用），location 与 http 模板一致 |
| `nginx/certs/.gitkeep` | 新建 | 证书挂载目录占位（部署时放入 fullchain.pem / privkey.pem） |
| `.env.example` | 新建 | 根目录配置模板：DOMAIN、DSN、LISTEN_ADDR、ADMIN_TOKEN、NEWSAPI_KEY、LLM_*、RATE_LIMIT_*、TIMEZONE、证书路径 |
| `scripts/migrate-pgdata.sh` | 新建 | `pg_dump` 导出旧 `ainews-postgres` 容器 → 落盘备份 → 交互确认 → `pg_restore` 导入 compose postgres → 行数验证 |

## 设计偏差说明（相对 design.md）

以下为计划编写时对照真实代码发现的设计文档偏差，实施时以本计划为准：

1. **`nuxt.config.ts` 需两处修改（design.md 声称仅 5 行 routeRules）**：现有 `process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080'` 中 `||` 会把空字符串当 falsy 回退到 `http://localhost:8080`，设计文档断言 `apiBase=''` 生效的前提不成立。必须同时把 `||` 改为 `??`（nullish coalescing），否则相对路径方案失效、浏览器端请求全部打到 localhost:8080。
2. **DOMAIN 为空时 `server_name ;` 非法**：design.md 声称"空值配置合法可启动"，实际 envsubst 注入空值会产生 nginx 语法错误。compose 中 `DOMAIN: "${DOMAIN:-_}"` 默认 `_`（nginx 合法 catch-all）。
3. **SSL_CERT_PATH/SSL_KEY_PATH 为容器内路径**：design.md 语义含糊。entrypoint 在容器内运行且 `-f` 检查文件存在，故路径是容器内路径 `/etc/nginx/ssl/fullchain.pem`；宿主机证书放入 `./nginx/certs/` 挂载到 `/etc/nginx/ssl:ro`。
4. **nginx 镜像自带 default.conf 冲突**：`nginx:alpine` 自带监听 80 的 default.conf，entrypoint 必须先 `rm -f /etc/nginx/conf.d/default.conf` 再写入渲染配置，否则 80 端口重复监听启动失败。
5. **frontend 运行时必须绑定 0.0.0.0**：nitro node server 默认只绑 127.0.0.1，nginx 经 `frontend:3000` 无法访问。运行时阶段显式 `HOST=0.0.0.0 PORT=3000 NITRO_HOST=0.0.0.0 NITRO_PORT=3000`。
6. **健康检查用精确匹配**：`/healthz` 返回纯文本 "OK"，nginx 用 `location = /healthz`、`location = /ready` 精确匹配（前缀匹配会误截获 `/healthzfoo` 类路径）。
7. **迁移脚本表名用真实 GORM 表**：design.md 对比表写 `source_results`，实际表名是 `collection_source_results`。脚本 TABLES 数组与 TRUNCATE/行数对比全部用 `articles projects collection_runs collection_source_results briefs`。
8. **迁移脚本需确保 backend AutoMigrate 已建表**：`docker compose up -d --build` 启动全栈后目标库才有表结构；迁移前用 `to_regclass('public.articles')` 前置校验。

archived-with: 2026-08-02-production-docker-deploy
---

### Task 1: backend 镜像（Dockerfile + .dockerignore）

**对应 tasks.md：** 1.1、1.2

**Files:**
- Create: `backend/Dockerfile`
- Create: `backend/.dockerignore`

**Interfaces:**
- Produces: 镜像监听 `:8088`，静态二进制 `/app/server`；backend 镜像被 Task 5 `docker-compose.yml` 的 `build: ./backend` 引用。

**关键实现要点：**
- 多阶段构建：`golang:1.25-alpine` builder 先 `COPY go.mod go.sum` 再 `go mod download`（分层缓存），随后 `COPY . .` 编译
- `CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w"` 静态编译，运行时零依赖
- runtime `alpine:3.20` 装 `tzdata ca-certificates`，设 `TZ=Asia/Shanghai`，`ENTRYPOINT ["/app/server"]`
- `.dockerignore` 排除 `.env`（含 `.env.example` 之外所有 env）、`**/*_test.go`、`*.log`、`bin/`、`dist/` 等

- [x] **Step 1: 创建 `backend/Dockerfile`**

```dockerfile
# syntax=docker/dockerfile:1

# ===== 构建阶段 =====
FROM golang:1.25-alpine AS builder

WORKDIR /app

# 先复制依赖清单，利用 Docker 分层缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制全部源码并编译（.dockerignore 已排除 .env/测试/日志）
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server

# ===== 运行阶段 =====
FROM alpine:3.20

# tzdata：TIMEZONE(Asia/Shanghai) 时区计算；ca-certificates：采集器/LLM HTTPS 访问
RUN apk add --no-cache tzdata ca-certificates

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/server /app/server

EXPOSE 8088

ENTRYPOINT ["/app/server"]
```

- [x] **Step 2: 创建 `backend/.dockerignore`**

```
.git
.gitignore
.idea
.vscode
*.log
*.out
*.test
coverage.*
.env
.env.*
bin/
dist/
tmp/
.runtime/
**/*_test.go
```

- [x] **Step 3: 本地编译冒烟（不经 Docker 先验证源码可编译）**

Run: `cd backend && go build ./...`
Expected: 无输出，exit 0

- [x] **Step 4: 构建镜像验证**

Run: `docker build -t ainews-backend:test ./backend`
Expected: 构建成功，最后一步 `ENTRYPOINT ["/app/server"]` 执行。确认 `.env` 未进入镜像：
`docker run --rm --entrypoint sh ainews-backend:test -c "ls -a /app | grep -c '^\.env$'; /app/server --help 2>&1 | head -1"`
Expected: 第一个输出 `0`（.env 未复制进构建上下文）；第二个输出为 config 相关错误或帮助信息（说明二进制可执行；`--help` 未定义 flag 属预期，只需确认不是 "exec format error"）

- [x] **Step 5: Commit**

```bash
git add backend/Dockerfile backend/.dockerignore
git commit -m "build: add multi-stage Dockerfile for Go backend"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 2: 前端 SSR 连通（nuxt.config.ts 两处修改）

**对应 tasks.md：** 2.3

**Files:**
- Modify: `frontend/nuxt.config.ts`

**Interfaces:**
- Consumes: 无（不依赖其他 task）
- Produces: `routeRules` 代理使 SSR 容器内预取 `/api/**` → backend:8088；`apiBase` 空串相对路径生效（浏览器端 → nginx 同源代理）

**关键实现要点：**
- 两处修改（设计偏差 #1）：
  1. `runtimeConfig.public.apiBase` 的 `||` 改为 `??`，使 `NUXT_PUBLIC_API_BASE=`（空串）真正生效
  2. 新增顶层 `routeRules: { '/api/**': { proxy: 'http://backend:8088/api/**' } }`
- 此 task 与 Dockerfile 无依赖，可先做（Task 3 的 frontend Dockerfile 构建验证会用到它）

- [x] **Step 1: 读取 `frontend/nuxt.config.ts` 当前内容**

```bash
sed -n '1,80p' frontend/nuxt.config.ts
```

- [x] **Step 2: 修改 `runtimeConfig.public.apiBase` 为 `??`**

将 `apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080'` 改为：

```ts
apiBase: process.env.NUXT_PUBLIC_API_BASE ?? 'http://localhost:8080',
```

- [x] **Step 3: 新增 `routeRules` 代理**

在 `export default defineNuxtConfig({...})` 内增加顶层字段（与 `runtimeConfig`、`css` 同级）：

```ts
routeRules: {
  '/api/**': { proxy: 'http://backend:8088/api/**' },
},
```

- [x] **Step 4: 修改后检查 `frontend/nuxt.config.ts` 完整配置块**

```bash
sed -n '1,90p' frontend/nuxt.config.ts
```
Expected: `routeRules` 存在且 `apiBase` 为 `??` 写法

- [x] **Step 5: 类型/语法校验**

Run: `cd frontend && npx nuxt typecheck 2>&1 | tail -5`（若 typecheck 命令不在 scripts 中，则执行 `npx nuxi build` 太长，改用 `node -e "require('./nuxt.config.ts')"` 不适用——直接以 `npx nuxi build` 作为 Task 3 的完整验证）
Run: `cd frontend && npx vitest run 2>&1 | tail -5`
Expected: 现有测试全绿（本修改不影响 useApi mock/real 逻辑；若失败需确认是预存在失败）

- [x] **Step 6: Commit**

```bash
git add frontend/nuxt.config.ts
git commit -m "feat: add nitro routeRules api proxy and fix apiBase empty-string fallback"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 3: frontend 镜像（Dockerfile + .dockerignore）

**对应 tasks.md：** 2.1、2.2

**Files:**
- Create: `frontend/Dockerfile`
- Create: `frontend/.dockerignore`
- Modify（已由 Task 2 完成，此处仅消费）: `frontend/nuxt.config.ts`

**Interfaces:**
- Produces: frontend 镜像运行时 `node .output/server/index.mjs` 监听 3000；compose 构建时经 `build.args` 注入 `NUXT_PUBLIC_API_BASE=`、`NUXT_PUBLIC_USE_MOCK=false`

**关键实现要点：**
- builder `node:22-alpine`：`COPY package.json package-lock.json` → `npm ci`（分层缓存）→ `COPY . .` → **注入 build ARG 后** `npm run build`（`nuxt build`）
- `runtimeConfig.public` 构建期内联进客户端 bundle，`NUXT_PUBLIC_*` 必须以 build-time ARG 固定（Global Constraints）
- runtime 阶段必须绑定 `HOST=0.0.0.0`（设计偏差 #5），nginx 才能经 `frontend:3000` 访问
- `.dockerignore` 排除 `node_modules`、`.output`、`.nuxt`、`__tests__`、`.env` 等

- [x] **Step 1: 创建 `frontend/Dockerfile`**

```dockerfile
# syntax=docker/dockerfile:1

# ===== 构建阶段 =====
FROM node:22-alpine AS builder

WORKDIR /app

# 依赖分层缓存
COPY package.json package-lock.json ./
RUN npm ci

# 复制源码并构建（.dockerignore 已排除 node_modules/.output/.nuxt 等）
COPY . .

# runtimeConfig.public 在构建期内联进客户端 bundle：NUXT_PUBLIC_* 必须以 build-time ARG 固定
ARG NUXT_PUBLIC_API_BASE=
ARG NUXT_PUBLIC_USE_MOCK=false
ENV NUXT_PUBLIC_API_BASE=$NUXT_PUBLIC_API_BASE \
    NUXT_PUBLIC_USE_MOCK=$NUXT_PUBLIC_USE_MOCK

RUN npm run build

# ===== 运行阶段 =====
FROM node:22-alpine

WORKDIR /app

ENV NODE_ENV=production \
    HOST=0.0.0.0 \
    PORT=3000 \
    NITRO_HOST=0.0.0.0 \
    NITRO_PORT=3000

COPY --from=builder /app/.output ./.output

EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
```

- [x] **Step 2: 创建 `frontend/.dockerignore`**

```
.git
.gitignore
.idea
.vscode
node_modules
.nuxt
.nitro
.cache
dist
.output
.data
__tests__
*.log
.env
.env.*
openspec
```

- [x] **Step 3: 构建镜像验证**

Run: `docker build -t ainews-frontend:test ./frontend`
Expected: 构建成功（`npm run build` 即 `nuxt build` 通过，含 Task 2 的 routeRules）。确认产物与配置内联：
`docker run --rm --entrypoint sh ainews-frontend:test -c "ls .output/server/index.mjs && grep -rl 'http://localhost:8080' .output/public/_nuxt 2>/dev/null | head -1 || echo 'NO-FALLBACK-STRING'"`
Expected: `index.mjs` 存在；客户端 bundle 中**无** `http://localhost:8080` 回退串（`||` 已改 `??` 且 ARG 传入空串，输出 `NO-FALLBACK-STRING`）——若仍含该串说明 ARG/ENV 未生效，必须排查

- [x] **Step 4: Commit**

```bash
git add frontend/Dockerfile frontend/.dockerignore
git commit -m "build: add multi-stage Dockerfile for Nuxt frontend"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 4: nginx 配置模板与 entrypoint（含 TLS 降级）

**对应 tasks.md：** 4.1、4.3

**Files:**
- Create: `nginx/entrypoint.sh`
- Create: `nginx/nginx-http.conf.template`
- Create: `nginx/nginx-https.conf.template`
- Create: `nginx/certs/.gitkeep`

**Interfaces:**
- Produces: `/etc/nginx/conf.d/default.conf`（entrypoint 渲染产物，最终配置）；`${DOMAIN}`、`${SSL_CERT_PATH}`、`${SSL_KEY_PATH}` 三个 envsubst 变量由 Task 5 compose 传入
- Consumes: `DOMAIN`、`SSL_CERT_PATH`、`SSL_KEY_PATH` 环境变量（Task 5 compose `environment`）

**关键实现要点：**
- entrypoint：证书存在性判断（`-n` + `-f`）→ 选择 http/https 模板 → **先 `rm -f /etc/nginx/conf.d/default.conf`**（设计偏差 #4，nginx:alpine 自带监听 80 的 default.conf）→ `envsubst` 渲染 → `exec nginx -g 'daemon off;'`
- `envsubst` **只替换** `'${DOMAIN} ${SSL_CERT_PATH} ${SSL_KEY_PATH}'`，nginx 运行时变量（`$host`、`$request_uri` 等）原样保留
- `location = /healthz` / `location = /ready` 精确匹配直通 backend（设计偏差 #6，`/healthz` 返回纯文本 "OK"）
- https 模板：`listen 443 ssl; http2 on;` + 80 → 443 301 重定向
- 证书路径为**容器内路径**（设计偏差 #3），宿主机证书目录 `./nginx/certs` 挂载到 `/etc/nginx/ssl:ro`（Task 5 定义挂载）

- [x] **Step 1: 创建 `nginx/entrypoint.sh`**

```bash
#!/bin/sh
set -e

echo "[entrypoint] DOMAIN=${DOMAIN:-<empty>} SSL_CERT_PATH=${SSL_CERT_PATH}"

TEMPLATE=/etc/nginx/conf.d/nginx-http.conf.template

if [ -n "${SSL_CERT_PATH}" ] && [ -n "${SSL_KEY_PATH}" ] && \
   [ -f "${SSL_CERT_PATH}" ] && [ -f "${SSL_KEY_PATH}" ]; then
  echo "[entrypoint] TLS 证书就绪，启用 HTTPS（80 + 443）"
  TEMPLATE=/etc/nginx/conf.d/nginx-https.conf.template
else
  echo "[entrypoint] TLS 证书缺失，降级为仅 80 服务"
fi

# 移除镜像自带的 default.conf，避免 80 端口重复监听
rm -f /etc/nginx/conf.d/default.conf

# envsubst 仅替换模板变量，nginx 运行时变量($host/$request_uri 等)原样保留
envsubst '${DOMAIN} ${SSL_CERT_PATH} ${SSL_KEY_PATH}' < "${TEMPLATE}" > /etc/nginx/conf.d/default.conf

exec nginx -g 'daemon off;'
```

- [x] **Step 2: 创建 `nginx/nginx-http.conf.template`（仅 80）**

```nginx
server {
    listen 80;
    server_name ${DOMAIN};

    location = /healthz {
        proxy_pass http://backend:8088/healthz;
        proxy_set_header Host $host;
    }
    location = /ready {
        proxy_pass http://backend:8088/ready;
        proxy_set_header Host $host;
    }

    location /api/ {
        proxy_pass http://backend:8088/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://frontend:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

- [x] **Step 3: 创建 `nginx/nginx-https.conf.template`（80 → 443 + 443 ssl）**

```nginx
server {
    listen 80;
    server_name ${DOMAIN};
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    http2 on;
    server_name ${DOMAIN};

    ssl_certificate ${SSL_CERT_PATH};
    ssl_certificate_key ${SSL_KEY_PATH};

    location = /healthz {
        proxy_pass http://backend:8088/healthz;
        proxy_set_header Host $host;
    }
    location = /ready {
        proxy_pass http://backend:8088/ready;
        proxy_set_header Host $host;
    }

    location /api/ {
        proxy_pass http://backend:8088/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://frontend:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

- [x] **Step 4: 创建 `nginx/certs/.gitkeep`**

```bash
mkdir -p nginx/certs && touch nginx/certs/.gitkeep
```

- [x] **Step 5: 语法验证（shellcheck + envsubst 渲染冒烟）**

Run: `sh -n nginx/entrypoint.sh && echo "SYNTAX-OK"`
Expected: `SYNTAX-OK`

Run:
```bash
TMP=$(mktemp -d)
DOMAIN=example.com SSL_CERT_PATH=/certs/fullchain.pem SSL_KEY_PATH=/certs/privkey.pem \
  sh -c 'envsubst '\''${DOMAIN} ${SSL_CERT_PATH} ${SSL_KEY_PATH}'\'' < nginx/nginx-https.conf.template > '"$TMP"'/out.conf'
grep -E 'server_name|ssl_certificate|ssl_certificate_key' "$TMP/out.conf"
rm -rf "$TMP"
```
Expected: `server_name example.com;`、`ssl_certificate /certs/fullchain.pem;`、`ssl_certificate_key /certs/privkey.pem;` 均被正确替换（`$host`、`$request_uri` 未被误替换）

- [x] **Step 6: Commit**

```bash
git add nginx/entrypoint.sh nginx/nginx-http.conf.template nginx/nginx-https.conf.template nginx/certs/.gitkeep
git commit -m "feat: add nginx entrypoint with TLS template selection and proxy configs"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 5: docker-compose.yml 四服务编排

**对应 tasks.md：** 3.1、3.2、3.3、3.4、4.2

**Files:**
- Create: `docker-compose.yml`（根目录）

**Interfaces:**
- Consumes: Task 1/3 镜像（`build: ./backend`、`build: {context: ./frontend, args}`）、Task 4 nginx 挂载文件与模板、根 `.env`（Task 6 创建模板，未建 .env 前用默认值兜底）
- Produces: 服务名 `postgres`/`backend`/`frontend`/`nginx`（Task 4 模板中的代理目标、Task 7 迁移脚本目标依赖这些服务名）；`pgdata` 命名卷；`build.args` 传递 `NUXT_PUBLIC_*`

**关键实现要点：**
- 健康检查链：postgres `pg_isready -U postgres -d ainews` → backend `wget -qO- http://127.0.0.1:8088/healthz` → frontend `wget -qO- http://127.0.0.1:3000/` → nginx 依赖 frontend healthy（`depends_on: {condition: service_healthy}`）
- postgres 不映射 5432；backend 不映射 8088（Global Constraints）
- 全部服务 `restart: unless-stopped`
- `DOMAIN: "${DOMAIN:-_}"`（设计偏差 #2，空值默认 `_` catch-all）
- nginx `entrypoint: ["/entrypoint.sh"]` 覆盖镜像默认 entrypoint，挂载三个配置文件 + `./nginx/certs:/etc/nginx/ssl:ro`
- frontend `build.args` 显式传 `NUXT_PUBLIC_API_BASE: ""`、`NUXT_PUBLIC_USE_MOCK: "false"`

- [x] **Step 1: 创建根目录 `docker-compose.yml`**

```yaml
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: ainews
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d ainews"]
      interval: 5s
      timeout: 3s
      retries: 10
      start_period: 10s
    restart: unless-stopped
    # 不映射 5432 端口：仅内部网络访问

  backend:
    build: ./backend
    environment:
      DSN: "${DSN:-host=postgres user=postgres password=postgres dbname=ainews port=5432 sslmode=disable}"
      LISTEN_ADDR: "${LISTEN_ADDR:-:8088}"
      COLLECT_CRON_SPEC: "${COLLECT_CRON_SPEC:-}"
      BRIEF_CRON_SPEC: "${BRIEF_CRON_SPEC:-}"
      TIMEZONE: "${TIMEZONE:-Asia/Shanghai}"
      ADMIN_TOKEN: "${ADMIN_TOKEN:-}"
      NEWSAPI_KEY: "${NEWSAPI_KEY:-}"
      DATA_RETENTION_DAYS: "${DATA_RETENTION_DAYS:-30}"
      LLM_API_KEY: "${LLM_API_KEY:-}"
      LLM_BASE_URL: "${LLM_BASE_URL:-}"
      LLM_MODEL: "${LLM_MODEL:-}"
      LLM_TIMEOUT: "${LLM_TIMEOUT:-}"
      RATE_LIMIT_RATE: "${RATE_LIMIT_RATE:-}"
      RATE_LIMIT_BURST: "${RATE_LIMIT_BURST:-}"
    depends_on:
      postgres:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "wget -qO- http://127.0.0.1:8088/healthz || exit 1"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 15s
    restart: unless-stopped

  frontend:
    build:
      context: ./frontend
      args:
        NUXT_PUBLIC_API_BASE: ""
        NUXT_PUBLIC_USE_MOCK: "false"
    depends_on:
      backend:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "wget -qO- http://127.0.0.1:3000/ || exit 1"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 20s
    restart: unless-stopped

  nginx:
    image: nginx:alpine
    depends_on:
      frontend:
        condition: service_healthy
    ports:
      - "80:80"
      - "443:443"
    environment:
      DOMAIN: "${DOMAIN:-_}"
      SSL_CERT_PATH: "${SSL_CERT_PATH:-/etc/nginx/ssl/fullchain.pem}"
      SSL_KEY_PATH: "${SSL_KEY_PATH:-/etc/nginx/ssl/privkey.pem}"
    volumes:
      - ./nginx/entrypoint.sh:/entrypoint.sh:ro
      - ./nginx/nginx-http.conf.template:/etc/nginx/conf.d/nginx-http.conf.template:ro
      - ./nginx/nginx-https.conf.template:/etc/nginx/conf.d/nginx-https.conf.template:ro
      - ./nginx/certs:/etc/nginx/ssl:ro
    entrypoint: ["/entrypoint.sh"]
    restart: unless-stopped

volumes:
  pgdata:
```

- [x] **Step 2: 编排合法性校验**

Run: `docker compose config --quiet`
Expected: exit 0 无输出（校验 YAML、依赖链、卷挂载、env 引用合法）

Run: `docker compose config --services`
Expected: 输出 `backend`、`frontend`、`nginx`、`postgres` 四行

Run: `docker compose config | grep -E 'condition:|pgdata|LISTEN_ADDR|NUXT_PUBLIC'`
Expected: `condition: service_healthy` 出现 3 次（postgres→backend、backend→frontend、frontend→nginx）；`pgdata`、`LISTEN_ADDR: ':8088'`、`NUXT_PUBLIC_API_BASE` 均存在

- [x] **Step 3: Commit**

```bash
git add docker-compose.yml
git commit -m "feat: add docker compose orchestration for 4 services"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 6: 根目录 .env.example 配置模板

**对应 tasks.md：** 5.1

**Files:**
- Create: `.env.example`（根目录）

**Interfaces:**
- Produces: 配置模板。部署时 `cp .env.example .env` 后按需填写；compose 自动读取根 `.env`（根 `.gitignore` 第 28 行已忽略 `.env`，无需修改）
- Consumes: Task 5 compose `environment` 中的 `${VAR:-default}` 引用

**关键实现要点：**
- 覆盖 compose 引用全部变量：DOMAIN、DSN、LISTEN_ADDR、TIMEZONE、ADMIN_TOKEN、NEWSAPI_KEY、DATA_RETENTION_DAYS、LLM_*、RATE_LIMIT_*、COLLECT_CRON_SPEC、BRIEF_CRON_SPEC、SSL_CERT_PATH、SSL_KEY_PATH
- `SSL_CERT_PATH`/`SSL_KEY_PATH` 为**容器内路径**（设计偏差 #3），默认指向 `/etc/nginx/ssl/` 挂载点，证书放 `./nginx/certs/`
- 敏感变量（ADMIN_TOKEN/NEWSAPI_KEY/LLM_API_KEY）留空 + 注释说明；RATE_LIMIT_* 与 CRON 注释掉（空则后端默认关闭/默认值，compose `:-` 兜底）

- [x] **Step 1: 创建根目录 `.env.example`**

```bash
# ===== 域名与 TLS =====
# 公网访问域名（留空时 nginx 用 _ catch-all，仅本地/IP 访问）
DOMAIN=your-domain.example.com
# 证书在宿主机 nginx/certs/ 目录下，此处为容器内挂载路径
SSL_CERT_PATH=/etc/nginx/ssl/fullchain.pem
SSL_KEY_PATH=/etc/nginx/ssl/privkey.pem

# ===== 数据库 =====
# compose 网络内使用服务名 postgres
DSN=host=postgres user=postgres password=postgres dbname=ainews port=5432 sslmode=disable

# ===== 后端 =====
LISTEN_ADDR=:8088
TIMEZONE=Asia/Shanghai
DATA_RETENTION_DAYS=30
# 管理接口 Bearer Token（必填，否则管理接口不可用）
ADMIN_TOKEN=

# ===== 数据源 =====
# 可选，为空则采集器静默跳过 NewsAPI 源
NEWSAPI_KEY=

# ===== LLM（简报）=====
# 为空时简报功能自动关闭（/ready 返回 brief.enabled=false）
LLM_API_KEY=
LLM_BASE_URL=https://api.deepseek.com
LLM_MODEL=deepseek-v4-pro
LLM_TIMEOUT=60s

# ===== 定时任务（可选，默认 0 9 * * * / 30 9 * * *）=====
# COLLECT_CRON_SPEC=0 9 * * *
# BRIEF_CRON_SPEC=30 9 * * *

# ===== 公开 API 限流（可选，默认关闭）=====
# RATE_LIMIT_RATE=1
# RATE_LIMIT_BURST=1
```

- [x] **Step 2: 验证 compose 变量引用闭环**

Run:
```bash
cp .env.example .env
docker compose config --quiet
echo "exit=$?"
```
Expected: `exit=0`（.env 全部变量可被 compose 解析）。随后移除临时 .env 或填真实值前确认未提交：
`rm -f .env && git status --short`
Expected: `.env` 未被 git 跟踪（gitignore 生效），工作区仅显示 `.env.example` 新增

- [x] **Step 3: Commit**

```bash
git add .env.example
git commit -m "chore: add root .env.example config template"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 7: 数据迁移脚本 migrate-pgdata.sh

**对应 tasks.md：** 5.2

**Files:**
- Create: `scripts/migrate-pgdata.sh`

**Interfaces:**
- Consumes: 旧 `ainews-postgres` 容器（运行中）、compose 服务名 `postgres`、`public.articles` 表结构（backend AutoMigrate 产物）
- Produces: 落盘备份 `migration-backup-<timestamp>.dump.gz`（`.runtime/migration-backups/`）、目标库数据、行数对比报告

**关键实现要点：**
- 用法：`./scripts/migrate-pgdata.sh <源容器名> [目标compose服务名] [--force]`，例：`./scripts/migrate-pgdata.sh ainews-postgres postgres`
- 步骤：① 校验源容器运行中 → ② `docker compose up -d --build` 并轮询目标 postgres 健康（表结构由 backend AutoMigrate 建立，60×2s 超时）→ ③ `to_regclass('public.articles')` 前置校验表存在 → ④ `pg_dump -Fc` 导出 + `gzip` **先落盘备份** → ⑤ 目标 articles 非空且非 `--force` 时交互确认 → ⑥ `TRUNCATE TABLE <表> RESTART IDENTITY CASCADE` + `pg_restore --no-owner --no-privileges` 导入 → ⑦ 五表行数对比报告
- 表名用真实 GORM 表（设计偏差 #7）：`articles projects collection_runs collection_source_results briefs`（**不是** source_results）
- 幂等提示：非 `--force` 目标库已有数据时**不静默覆盖**，交互 `[y/N]` 确认

- [x] **Step 1: 创建 `scripts/migrate-pgdata.sh`**

```bash
#!/usr/bin/env bash
set -euo pipefail

# 迁移 compose 托管 postgres：pg_dump 导出旧容器 → 备份 → 导入新库
# 用法: ./scripts/migrate-pgdata.sh <源容器名> [目标compose服务名] [--force]
# 示例: ./scripts/migrate-pgdata.sh ainews-postgres postgres

SRC_CONTAINER="${1:?用法: $0 <源容器名> [目标compose服务名] [--force]}"
COMPOSE_SERVICE="${2:-postgres}"
FORCE="${3:-}"

DB_NAME=ainews
BACKUP_DIR=.runtime/migration-backups
TIMESTAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP_FILE="${BACKUP_DIR}/migration-backup-${TIMESTAMP}.dump.gz"

# GORM 实际表名（非 source_results）
TABLES=(articles projects collection_runs collection_source_results briefs)

log() { echo "[migrate] $*"; }

# 1. 校验源容器运行中
if ! docker ps --format '{{.Names}}' | grep -qx "${SRC_CONTAINER}"; then
  echo "错误: 源容器 ${SRC_CONTAINER} 未运行。请先 docker start ${SRC_CONTAINER}" >&2
  exit 1
fi
log "源容器 ${SRC_CONTAINER} 运行中"

# 2. 启动 compose（backend AutoMigrate 建表）并等待 postgres 健康
log "启动 compose 服务并等待 postgres 健康..."
docker compose up -d --build >/dev/null
for i in $(seq 1 60); do
  if docker compose exec -T "${COMPOSE_SERVICE}" pg_isready -U postgres -d "${DB_NAME}" >/dev/null 2>&1; then
    log "postgres 就绪"
    break
  fi
  [ "$i" -eq 60 ] && { echo "错误: postgres 60 秒内未就绪" >&2; exit 1; }
  sleep 2
done

# 3. 前置校验：backend AutoMigrate 已建表
if ! docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
     -tAc "SELECT to_regclass('public.articles') IS NOT NULL" | grep -q t; then
  echo "错误: 目标库表结构不存在（articles）。请确认 backend 启动成功并完成 AutoMigrate" >&2
  exit 1
fi
log "目标库表结构已就绪"

# 4. 先落盘备份再动目标库
mkdir -p "${BACKUP_DIR}"
log "导出并备份源库到 ${BACKUP_FILE} ..."
docker exec "${SRC_CONTAINER}" pg_dump -U postgres -Fc "${DB_NAME}" | gzip > "${BACKUP_FILE}"
log "备份完成: $(du -h "${BACKUP_FILE}" | cut -f1)"

# 5. 目标库非空时交互确认（幂等提示，不静默覆盖）
if [ "${FORCE}" != "--force" ]; then
  EXISTING=$(docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
    -tAc "SELECT count(*) FROM articles")
  if [ "${EXISTING}" != "0" ]; then
    echo "警告: 目标库已有 ${EXISTING} 条文章数据。将清空 ${TABLES[*]} 后导入备份。" >&2
    read -r -p "是否继续？[y/N] " ANSWER
    [ "${ANSWER}" = "y" ] || [ "${ANSWER}" = "Y" ] || { echo "已取消"; exit 1; }
  fi
fi

# 6. 清空相关表并导入
log "清空目标表并导入备份..."
docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" \
  -c "TRUNCATE TABLE ${TABLES[*]// /,} RESTART IDENTITY CASCADE;"
gunzip -c "${BACKUP_FILE}" | docker compose exec -T "${COMPOSE_SERVICE}" \
  pg_restore -U postgres -d "${DB_NAME}" --no-owner --no-privileges

# 7. 行数对比验证
log "===== 迁移结果（源 → 目标）====="
for T in "${TABLES[@]}"; do
  SRC_N=$(docker exec "${SRC_CONTAINER}" psql -U postgres -d "${DB_NAME}" -tAc "SELECT count(*) FROM ${T}")
  DST_N=$(docker compose exec -T "${COMPOSE_SERVICE}" psql -U postgres -d "${DB_NAME}" -tAc "SELECT count(*) FROM ${T}")
  printf "%-24s %-10s %-10s\n" "${T}" "${SRC_N}" "${DST_N}"
done
log "迁移完成。备份文件: ${BACKUP_FILE}"
```

- [x] **Step 2: 语法与幂等逻辑校验**

Run: `bash -n scripts/migrate-pgdata.sh && echo "SYNTAX-OK"`
Expected: `SYNTAX-OK`

Run: `chmod +x scripts/migrate-pgdata.sh`
Run: `./scripts/migrate-pgdata.sh 2>&1 | head -1`
Expected: 输出用法错误（`源容器名` 必填），脚本正确退出非 0——确认参数校验生效

- [x] **Step 3: Commit**

```bash
git add scripts/migrate-pgdata.sh
git commit -m "feat: add pg_dump to pg_restore data migration script"
```

archived-with: 2026-08-02-production-docker-deploy
---

### Task 8: 全镜像构建验证（docker compose build）

**对应 tasks.md：** 6.1

**Files:**
- 无新增（验证 Task 1-6 全部产物）

**关键实现要点：**
- 前置：本机已装 Docker v29.6.1 + Compose v5.3.0（已验证可用）；Task 5 的 compose 依赖 `build.args` 与 nginx 挂载路径全部就绪
- 若构建拉取 golang:1.25-alpine 等基础镜像耗时较长，属正常

- [x] **Step 1: 准备 .env 并构建全部镜像**

Run:
```bash
cp .env.example .env
docker compose build 2>&1 | tail -20
```
Expected: 无 ERROR；`backend`、`frontend` 两个镜像构建成功（postgres/nginx 为 pull 镜像）

- [x] **Step 2: 确认镜像产物**

Run: `docker compose images`
Expected: backend/frontend 为新构建镜像（IMAGE 列非占位）；nginx/postgres 为官方镜像

- [x] **Step 3: Commit（若本 task 无新文件则跳过）**

若 Task 1-7 已各自 commit 且无未提交改动，本任务无需 commit（验证任务不产生文件）。
Run: `git status --short`
Expected: 无未提交文件（`.env` 已被 gitignore 忽略）

archived-with: 2026-08-02-production-docker-deploy
---

### Task 9: 本地冒烟测试（SSR 预取 + nginx 代理 + 边界）

**对应 tasks.md：** 6.2

**Files:**
- 无新增（运行时验证）

**关键实现要点：**
- 全新空库时 `/api/v1/news` 的 items 为空、SSR 无文章条目，无法证明 nitro 代理与 mock 关闭 → 先插入**种子数据**，标题 `Docker 冒烟测试种子文章` 只存在于 DB（不在 mock 数据中），从而同时证明：SSR HTML 含种子标题 = nitro 代理连通 AND mock 已关闭
- 边界验证：LLM_API_KEY 留空 → `/ready` 的 `brief.enabled==false`；无证书 → nginx 日志含"降级为仅 80"；客户端 bundle 无 `http://localhost:8080` 回退串（相对路径生效）
- 冒烟后保留 `.env`（无真实密钥），`docker compose down` 留给 Task 10 持久化验证

- [x] **Step 1: 启动全栈**

Run: `docker compose up -d 2>&1 | tail -5`
Expected: 四服务创建；随后 `docker compose ps` 中 postgres/backend/frontend/nginx 均为 healthy（`docker compose ps --format 'table {{.Name}}\t{{.Status}}'`）

- [x] **Step 2: 插入冒烟种子数据**

Run:
```bash
docker compose exec -T postgres psql -U postgres -d ainews <<'SQL'
INSERT INTO articles (title, summary, source, source_name, source_id, url, external_id, published_at, created_at, updated_at)
VALUES ('Docker 冒烟测试种子文章', '用于验证 compose 部署与 SSR 预取链路', 'hn', 'Hacker News', 'smoke-seed-1', 'https://example.com/smoke-seed-1', 'smoke-seed-1', NOW(), NOW(), NOW());
INSERT INTO projects (name, description, url, language, stars, stars_today, forks, topics, collected_at, created_at, updated_at)
VALUES ('smoke-seed-project', 'seed', 'https://example.com/smoke-seed-project', 'Go', 1, 0, 0, '[]', CURRENT_DATE, NOW(), NOW());
SQL
```
Expected: `INSERT 0 1` 两行

- [x] **Step 3: 冒烟断言（必须全部通过）**

Run:
```bash
set -e
# 3.1 首页 HTML 含 SSR 预取数据（nitro 代理连通 + mock 已关闭）
curl -sf http://localhost/ | grep -c "Docker 冒烟测试种子文章"
# 3.2 页面含 Nuxt 数据加载块（SSR 服务端渲染产物）
curl -sf http://localhost/ | grep -c "__NUXT_DATA__"
# 3.3 nginx → backend API 同源代理
curl -sf http://localhost/api/v1/news | python3 -c "import sys,json; d=json.load(sys.stdin); assert d['code']==0 and len(d['data']['items'])>=1, d; print('api-ok')"
# 3.4 健康检查直通
[ "$(curl -sf http://localhost/healthz)" = "OK" ] && echo "healthz-ok"
# 3.5 ready 显示 brief 关闭（LLM_API_KEY 留空边界）
curl -sf http://localhost/ready | python3 -c "import sys,json; d=json.load(sys.stdin); assert d['status']=='ok' and d['brief']['enabled'] is False, d; print('ready-ok')"
echo "SMOKE-ALL-PASS"
```
Expected: 输出 `SMOKE-ALL-PASS`（任一断言失败即 set -e 中断）

- [x] **Step 4: 边界验证——客户端 bundle 无回退串（相对路径生效）**

Run:
```bash
docker compose exec -T frontend sh -c "grep -rl 'http://localhost:8080' .output/public/_nuxt 2>/dev/null | head -1 || echo 'NO-FALLBACK-STRING'"
```
Expected: `NO-FALLBACK-STRING`

- [x] **Step 5: 边界验证——证书缺失 nginx 降级仅 80**

Run: `docker compose logs nginx 2>&1 | grep "TLS 证书缺失"`
Expected: 匹配到 `TLS 证书缺失，降级为仅 80 服务`（当前 nginx/certs 无证书）

- [x] **Step 6: 记录冒烟结果**

Run: `docker compose ps && curl -s http://localhost/ready | python3 -m json.tool`
Expected: 四服务 healthy；ready JSON 正常输出

- [x] **Step 7: Commit（冒烟验证通过后记录，无新文件则跳过）**

Run: `git status --short`
Expected: 无未提交文件；若本任务曾调试改动 compose/模板，需 commit 并注明

archived-with: 2026-08-02-production-docker-deploy
---

### Task 10: 重启持久化验证（down/up 数据保留）

**对应 tasks.md：** 6.3

**Files:**
- 无新增（运行时验证）

**关键实现要点：**
- 命名卷 `pgdata` 是数据保留的唯一依赖：`docker compose down` 默认**不删除卷**（仅 `-v` 才删），down/up 后数据必须仍在
- 用 Task 9 的种子文章行数作为判定标准

- [x] **Step 1: 记录当前数据基线**

Run: `docker compose exec -T postgres psql -U postgres -d ainews -tAc "SELECT count(*) FROM articles"`
Expected: `1`（种子文章）

- [x] **Step 2: 拆除并重启（保留卷）**

Run: `docker compose down && docker compose up -d 2>&1 | tail -3`
Expected: down 无报错；up 后四服务重新 healthy（等待：`docker compose ps --format 'table {{.Name}}\t{{.Status}}'`）

- [x] **Step 3: 数据仍在验证**

Run:
```bash
docker compose exec -T postgres psql -U postgres -d ainews -tAc "SELECT count(*) FROM articles"
curl -sf http://localhost/api/v1/news | python3 -c "import sys,json; d=json.load(sys.stdin); titles=[i['title'] for i in d['data']['items']]; assert 'Docker 冒烟测试种子文章' in titles, titles; print('persist-ok')"
```
Expected: articles 计数仍为 `1`；`persist-ok`（重启后种子数据可经 nginx → backend → postgres 完整链路读到）

- [x] **Step 4: 清理冒烟环境（可选）**

Run: `docker compose down`
Expected: 服务停止；`pgdata` 卷保留（`docker volume ls | grep pgdata`），部署到云服务器时无需清理

- [x] **Step 5: Commit（无新文件则跳过）**

Run: `git status --short`
Expected: 无未提交文件

archived-with: 2026-08-02-production-docker-deploy
---

## tasks.md 对照映射

| tasks.md | 计划任务 | 完成标志 |
|---|---|---|
| 1.1 backend/Dockerfile | Task 1 | Step 4 镜像构建成功 |
| 1.2 backend/.dockerignore | Task 1 | Step 4 `ls -a /app` 无 `.env` |
| 2.1 frontend/Dockerfile | Task 3 | Step 3 镜像构建成功 + bundle 无回退串 |
| 2.2 frontend/.dockerignore | Task 3 | Step 3 构建上下文正确 |
| 2.3 nuxt.config.ts routeRules | Task 2 | Step 5 typecheck/vitest 通过 |
| 3.1 docker-compose.yml | Task 5 | Step 2 `docker compose config --quiet` 通过 |
| 3.2 postgres 服务 | Task 5 | Step 2 config 校验 + Task 9 数据可写 |
| 3.3 backend 服务 | Task 5 | Step 2 config 校验 + Task 9 `/healthz` 直通 |
| 3.4 frontend 服务 | Task 5 | Step 2 config 校验 + Task 9 SSR 预取 |
| 4.1 nginx 配置 | Task 4 | Step 5 envsubst 渲染冒烟 |
| 4.2 nginx 服务 80/443 + env 注入 | Task 5 | Task 9 冒烟 `curl http://localhost/` |
| 4.3 80→443 301 + 降级仅 80 | Task 4 + Task 9 | Step 5 nginx 日志"TLS 证书缺失" |
| 5.1 .env.example | Task 6 | Step 2 compose 解析通过 + gitignore 生效 |
| 5.2 migrate-pgdata.sh | Task 7 | Step 2 语法/用法校验（实际迁移在云服务器执行） |
| 6.1 docker compose build | Task 8 | Step 1 构建无 ERROR |
| 6.2 冒烟测试 | Task 9 | Step 3 `SMOKE-ALL-PASS` |
| 6.3 重启持久化 | Task 10 | Step 3 `persist-ok` |

## 验收总览

**Task 1-7** 为构建/编写任务，每个均有独立验证命令 + commit。**Task 8-10** 为验证任务，必须在本机实际运行 Docker：
- Task 8: `docker compose build` 全镜像构建通过
- Task 9: 冒烟断言 `SMOKE-ALL-PASS`（首页 SSR 含种子文章、`__NUXT_DATA__`、`/api/v1/news` JSON、`/healthz`=OK、`/ready` brief.enabled=false、bundle 无回退串、nginx 日志含降级提示）
- Task 10: down/up 后 articles 计数不变 + `persist-ok`

**云服务器部署 checklist（不在代码仓库内，供部署时使用）：**
1. `git clone` 仓库到云服务器，`cd` 项目根目录
2. 按 `.env.example` 创建 `.env`：填 `DOMAIN`、`ADMIN_TOKEN`、`NEWSAPI_KEY`、`LLM_API_KEY` 等真实值
3. 域名 DNS A 记录指向服务器 IP；证书（fullchain.pem/privkey.pem）放入 `nginx/certs/`
4. `./scripts/migrate-pgdata.sh <旧容器名> postgres` 迁移历史数据（目标库非空时交互确认或 `--force`）
5. `docker compose up -d --build` 一键启动；`curl https://<DOMAIN>/ready` 验证
