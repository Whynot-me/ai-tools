# docker-deployment Specification

## Purpose
TBD - created by archiving change production-docker-deploy. Update Purpose after archive.
## Requirements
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

- **WHEN** 用户编辑根目录 `.env` 设置 `LLM_API_KEY`、`ADMIN_TOKEN` 后执行 `docker compose up`
- **THEN** backend 容器读取到对应环境变量，简报功能启用、管理接口鉴权生效

#### Scenario: 配置缺失时的安全默认

- **WHEN** `.env` 未设置 `LLM_API_KEY`
- **THEN** 后端照常启动，简报功能自动关闭（`/ready` 返回 `brief.enabled=false`），不因缺密钥崩溃

### Requirement: TLS 对外访问

系统 SHALL 使 nginx 监听 443 并提供 HTTPS 访问，证书文件路径与 server_name 域名通过 `.env` 配置（本期支持占位域名，部署时替换）。

#### Scenario: HTTPS 访问

- **WHEN** 浏览器访问 `https://<配置的域名>`
- **THEN** nginx 使用 `.env` 指定路径的证书完成 TLS 握手并正常代理请求

#### Scenario: HTTP 跳转

- **WHEN** 浏览器访问 `http://<配置的域名>`
- **THEN** nginx 将请求 301 重定向到 `https://<配置的域名>`

#### Scenario: 证书缺失降级

- **WHEN** `.env` 中 `SSL_CERT_PATH` 或 `SSL_KEY_PATH` 指向的证书文件不存在
- **THEN** nginx 容器仍正常启动，仅监听 80 端口提供 HTTP 服务，不因缺少证书崩溃

### Requirement: 现有数据可迁移到 compose 数据库

系统 SHALL 提供数据迁移脚本，将现有 `ainews-postgres` 容器中的数据导出并导入 compose 托管的 postgres 新卷，保留历史采集数据。

#### Scenario: 迁移现有数据

- **WHEN** 在迁移脚本参数中提供源容器名与目标 compose 服务名
- **THEN** 脚本执行 `pg_dump` 导出源库并导入目标库，完成后历史文章、项目、简报数据在 compose 部署中可查询

#### Scenario: 迁移幂等提示

- **WHEN** 目标库已存在同名数据
- **THEN** 脚本给出明确提示（如 `ON CONFLICT` 跳过或建议先清库），不静默覆盖

