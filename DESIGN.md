# AI 新闻 + GitHub 项目日报网站 — 技术设计文档

## 一、背景与目标

### 业务背景
AI 行业发展迅速，每天有大量 AI 相关新闻和开源项目涌现。用户需要一个自动聚合 AI 新闻和 GitHub 热门 AI 项目的日报站点，一站获取每日 AI 领域动态。

### 目标
构建一个可本地运行的 AI 新闻 + GitHub 热门项目日报网站，具备以下核心能力：
- 每日自动采集 AI 相关新闻（NewsAPI / Hacker News / ArXiv）
- 每日自动采集 GitHub Trending 上 AI 相关项目
- 前端展示新闻列表和项目卡片，支持详情查看
- 每日 9:00 定时采集

### 成功标准
1. 每日 9:00 定时任务自动完成数据采集
2. 前端页面正确展示采集到的新闻和项目数据
3. 数据库持久化存储，页面打开无需等待采集
4. 本地运行可完整工作

---

## 二、需求理解

### 核心用户
- 开发者 / AI 从业者：关注 AI 行业动态和热门开源项目
- 用户本人（本地运行，单用户场景）

### 核心业务流程
```
定时触发 → 采集数据 → 存储到 DB → 前端展示
```

### 功能范围
1. **AI 新闻聚合**
   - 从 NewsAPI / Hacker News / ArXiv 抓取 AI 相关新闻
   - 按时间倒序展示
   - 新闻字段：标题、摘要、来源、链接、发布时间

2. **GitHub AI 项目**
   - 从 GitHub Trending 抓取 AI 相关项目
   - 卡片展示：名称、描述、Star 数、语言、今日 Star 增长
   - 支持按语言/分类筛选

3. **前端页面**
   - 首页：AI 新闻列表
   - 项目页：GitHub 项目卡片展示
   - 详情页：查看原文链接
   - 响应式设计，移动端可用

4. **定时任务**
   - 每天 9:00 自动采集
   - 采集完成后数据立即可查

### 不在范围内
- 用户登录/注册系统
- 评论/点赞/收藏等社交功能
- 腾讯云部署（由 owner 后续自行处理）
- RSS 订阅推送
- 历史数据归档

---

## 三、总体方案

### 系统架构

```
┌─────────────────────────────────────────────────┐
│                  定时触发                         │
│              (系统 cron / 内建 ticker)             │
└──────────────┬──────────────────────────────────┘
               │
┌──────────────▼──────────────────────────────────┐
│                 后端 (Go)                         │
│  ┌──────────┐  ┌──────────┐  ┌───────────────┐  │
│  │ Collector  │  │ API      │  │ Scheduler     │  │
│  │ - NewsAPI  │  │ Handler  │  │ (每日 9:00)   │  │
│  │ - HN       │  │ (Gin)    │  │               │  │
│  │ - ArXiv    │  │          │  │               │  │
│  │ - GitHub   │  │          │  │               │  │
│  └──────┬─────┘  └────┬─────┘  └───────────────┘  │
│         │             │                            │
│         └──────┬──────┘                            │
│                ▼                                   │
│          ┌──────────┐                              │
│          │   Model   │                              │
│          │    (DB)   │                              │
│          └────┬─────┘                              │
└───────────────┼────────────────────────────────────┘
                │
                ▼
         ┌──────────┐
         │PostgreSQL │
         └──────────┘
                ▲
                │ (API 请求)
         ┌──────┴──────┐
         │  前端 Nuxt 3 │
         │  Vue 3 + TS │
         │ TailwindCSS │
         │  NaiveUI    │
         └─────────────┘
```

### 上下游依赖

| 依赖 | 用途 | 数据流向 |
|------|------|----------|
| NewsAPI (newsapi.org) | 获取 AI 新闻 | 外部 → Collector |
| Hacker News API | 获取 AI 相关讨论 | 外部 → Collector |
| ArXiv API | 获取 AI 论文 | 外部 → Collector |
| GitHub Trending | 获取 AI 热门项目 | 外部 → Collector |
| PostgreSQL | 数据持久化 | Collector → DB → API |
| Nuxt 3 前端 | 展示数据 | API → 浏览器 |

### 核心模块划分

| 模块 | 职责 |
|------|------|
| `backend/cmd/server` | 后端入口，启动 HTTP 服务和定时任务 |
| `backend/internal/api` | Gin HTTP handler，提供 RESTful API |
| `backend/internal/collector` | 多源数据采集器 |
| `backend/internal/model` | 数据模型和数据库操作 |
| `backend/internal/scheduler` | 定时任务管理 |
| `frontend/` | Nuxt 3 前端应用 |

---

## 四、模块设计

### 4.1 `backend/cmd/server` — 后端入口

- **职责**: 配置加载、DB 连接初始化、启动 HTTP 服务和定时任务
- **输入**: 命令行参数、环境变量、配置文件
- **输出**: 无（持续运行的后台进程）
- **关键逻辑**:
  1. 读取配置（DB 连接串、采集器 API Key、端口等）
  2. 初始化数据库连接，自动建表（AutoMigrate）
  3. 启动 Gin HTTP 服务
  4. 注册定时任务（每日 9:00 采集）
  5. 优雅关闭（信号处理）

### 4.2 `backend/internal/collector` — 数据采集器

按接口 `Collector` 实现多个采集源，便于扩展：

```go
type Collector interface {
    Fetch(ctx context.Context) ([]*Article, error)
    Name() string
}
```

| 采集器 | 目标源 | 说明 |
|--------|--------|------|
| `newsapi` | newsapi.org | 使用 API Key，查询 "AI" 关键词 |
| `hackernews` | Hacker News API | 获取热门帖子，筛选 AI 相关（关键词匹配标题） |
| `arxiv` | ArXiv API | 查询 AI (cs.AI, cs.LG, cs.CL) 分类新论文 |
| `github` | GitHub Trending | 爬取 Trending 页面 AI 相关项目 |

**异常处理**:
- 每个采集器独立运行，单个源失败不影响其他源
- 网络超时设为 30s
- 采集结果去重（按外部 ID）
- 采集错误记录日志但不中断流程

### 4.3 `backend/internal/model` — 数据模型

**输入**: 采集器解析后的结构化数据  
**输出**: GORM 模型定义，供 API 和采集器使用

关键设计：
- 使用 GORM AutoMigrate 自动建表
- 所有表含 `created_at` 和 `updated_at`

### 4.4 `backend/internal/api` — API Handler

**职责**: 提供 RESTful API  
**框架**: Gin

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/news | 获取新闻列表（分页） |
| GET | /api/v1/news/:id | 获取新闻详情 |
| GET | /api/v1/projects | 获取项目列表（分页+筛选） |
| GET | /api/v1/projects/:id | 获取项目详情 |
| GET | /api/v1/languages | 获取项目语言列表（筛选用） |
| GET | /api/v1/stats | 获取概览统计数据 |

### 4.5 `backend/internal/scheduler` — 定时任务

**输入**: 定时触发信号  
**输出**: 调用 Collector 采集并存储数据到 DB

- 使用 `robfig/cron` 库管理定时任务
- 默认每天 9:00 执行
- 支持手动触发采集（API: POST /api/v1/collect）
- 采集期间避免重复执行（加锁）

### 4.6 `frontend/` — Nuxt 3 前端

**页面结构**:

```
/              → 首页（新闻列表 + 热门项目概览）
/projects      → 项目页（GitHub 项目卡片 + 筛选）
/news          → 新闻列表页
/news/:id      → 新闻详情（外部链接跳转）
```

**数据获取**:
- 使用 Nuxt 3 `useFetch` / `useAsyncData` 在服务端渲染时请求后端 API
- 前端开发时可配置 `apiBase` 指向 `http://localhost:8080`
- 页面内容由后端 API 返回，前端负责展示

**UI 组件规划**:
- `AppHeader` — 顶部导航
- `NewsCard` — 新闻卡片
- `ProjectCard` — 项目卡片
- `LanguageFilter` — 语言筛选器
- `Pagination` — 分页组件
- `StatCard` — 统计卡片

---

## 五、数据设计

### 5.1 表结构

#### `articles` — AI 新闻表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 自增主键 |
| title | VARCHAR(500) NOT NULL | 新闻标题 |
| summary | TEXT | 摘要 |
| source | VARCHAR(100) NOT NULL | 来源 (newsapi/hackernews/arxiv) |
| source_name | VARCHAR(200) | 来源显示名称 |
| url | VARCHAR(1000) NOT NULL UNIQUE | 原文链接 |
| external_id | VARCHAR(500) | 外部 ID（用于去重） |
| published_at | TIMESTAMPTZ | 发布时间 |
| created_at | TIMESTAMPTZ | 创建时间 |
| updated_at | TIMESTAMPTZ | 更新时间 |

#### `projects` — GitHub 项目表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 自增主键 |
| name | VARCHAR(500) NOT NULL | 项目全名 (owner/repo) |
| description | TEXT | 项目描述 |
| url | VARCHAR(1000) NOT NULL | GitHub 链接 |
| language | VARCHAR(100) | 主要语言 |
| stars | INTEGER DEFAULT 0 | 总 Star 数 |
| stars_today | INTEGER DEFAULT 0 | 今日 Star 增长 |
| forks | INTEGER DEFAULT 0 | Fork 数 |
| topics | TEXT[] | 项目标签 |
| collected_at | DATE NOT NULL | 采集日期 |
| created_at | TIMESTAMPTZ | 创建时间 |
| updated_at | TIMESTAMPTZ | 更新时间 |

### 5.2 索引建议

```sql
CREATE INDEX idx_articles_published_at ON articles(published_at DESC);
CREATE INDEX idx_articles_source ON articles(source);
CREATE UNIQUE INDEX idx_articles_url ON articles(url);
CREATE INDEX idx_projects_collected_at ON projects(collected_at DESC);
CREATE INDEX idx_projects_language ON projects(language);
CREATE INDEX idx_projects_stars ON projects(stars DESC);
```

### 5.3 数据一致性

- **去重**: articles 表通过 `url` 唯一约束去重；projects 通过 `(name, collected_at)` 组合去重
- **增量采集**: 每天采集的数据追加到当天分区，不覆盖历史
- **数据冗余**: 保留最近 30 天数据，更早数据由 owner 自行决定是否清理

### 5.4 数据生命周期

- 采集数据实时写入数据库
- 前端只读查询，不涉及写操作
- 暂不设置自动清理，后续可根据磁盘情况添加

---

## 六、接口设计

### 6.1 获取新闻列表

```
GET /api/v1/news?page=1&page_size=20&source=newsapi
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [
      {
        "id": 1,
        "title": "xxx",
        "summary": "xxx",
        "source": "newsapi",
        "source_name": "NewsAPI",
        "url": "https://...",
        "published_at": "2026-07-12T08:00:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### 6.2 获取项目列表

```
GET /api/v1/projects?page=1&page_size=20&language=Go&date=2026-07-12
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "owner/repo",
        "description": "xxx",
        "url": "https://github.com/...",
        "language": "Go",
        "stars": 1000,
        "stars_today": 50,
        "forks": 100,
        "topics": ["ai", "ml"]
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 20
  }
}
```

### 6.3 获取语言列表

```
GET /api/v1/languages
```

**响应**:
```json
{
  "code": 0,
  "data": ["Go", "Python", "TypeScript", "Rust"]
}
```

### 6.4 获取概览统计

```
GET /api/v1/stats
```

**响应**:
```json
{
  "code": 0,
  "data": {
    "today_news_count": 42,
    "today_projects_count": 15,
    "total_news_count": 500,
    "last_collect_time": "2026-07-12T09:00:00Z"
  }
}
```

### 6.5 手动触发采集

```
POST /api/v1/collect
Authorization: Bearer <admin-token>
```

**响应**:
```json
{
  "code": 0,
  "message": "collection started"
}
```

### 6.6 统一错误格式

```json
{
  "code": 1001,
  "message": "参数错误: xxx"
}
```

**错误码定义**:

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 资源不存在 |
| 5000 | 服务器内部错误 |

### 6.7 跨域配置

后端启用 CORS，允许前端 `http://localhost:3000` 访问。

---

## 七、核心流程

### 7.1 正常流程

**每日采集流程**:
```
09:00 定时触发
  → 并行调用所有采集器
    → newsapi: GET https://newsapi.org/v2/everything?q=AI
    → hackernews: GET https://hacker-news.firebaseio.com/v0/topstories.json
    → arxiv: GET http://export.arxiv.org/api/query?search_query=cat:cs.AI
    → github: GET https://github.com/trending
  → 各采集器解析响应，转换为统一结构
  → 批量写入数据库（去重）
  → 日志记录采集结果（成功/失败/去重数）
```

**前端展示流程**:
```
用户访问首页
  → Nuxt 3 SSR 渲染时调用后端 API
  → 后端从 DB 查询最新数据
  → 返回 JSON
  → Nuxt 渲染 HTML 返回浏览器
```

### 7.2 异常流程

| 场景 | 处理 |
|------|------|
| 某个采集源超时/不可用 | 跳过该源，不影响其他源采集 |
| 全部采集源失败 | 记录错误日志，保留已有数据，下次定时重试 |
| 数据库连接失败 | 启动失败，输出明确错误信息 |
| API Key 未配置 | 跳过对应采集器，日志警告 |
| 前端请求后端超时 | 前端显示友好错误提示 |

### 7.3 重试和补偿

- 每个采集器最多重试 2 次（指数退避：5s, 15s）
- 定时任务失败后等待下一次触发，不自动补跑
- 支持 API 手动触发补偿采集

---

## 八、权限与安全

### 8.1 权限设计

本项目为单用户本地运行，简化权限设计：
- **公开接口**: GET 类接口无需鉴权
- **管理接口**: POST /api/v1/collect 通过简单 Token 鉴权（从环境变量读取）

### 8.2 敏感数据处理

- API Key（NewsAPI）仅存储在环境变量或 `.env` 文件中
- `.env` 已加入 `.gitignore`，不会被提交
- 数据库连接串通过环境变量配置

### 8.3 数据安全

- 所有数据为公开数据（新闻和 GitHub 公开项目）
- 无用户隐私数据

---

## 九、性能与稳定性

### 9.1 性能风险

| 场景 | 风险等级 | 应对策略 |
|------|---------|----------|
| 新闻列表查询量大 | 低（单用户） | 无需特殊优化 |
| 采集器网络请求慢 | 低 | 异步并行采集，设置超时 |
| 数据库数据增长 | 低 | 按需清理旧数据 |

### 9.2 缓存策略

- 前端 Nuxt 3 启用 `useAsyncData` 的缓存能力
- 后端暂不引入额外缓存层（单用户场景无必要）
- 如需优化可后续添加 response cache

### 9.3 监控指标

| 指标 | 说明 |
|------|------|
| 采集成功/失败计数 | 每次采集记录 |
| 各源采集耗时 | 用于定位慢源 |
| 数据库连接状态 | 启动时检查 |

---

## 十、方案取舍

### 可选方案比较

| 方案 | 优点 | 缺点 |
|------|------|------|
| **方案 A: 后端 Go + 前端 Nuxt 3（选定）** | 技术栈统一，前后端分离，Nuxt 3 SSR 利于 SEO | 需要维护两个项目 |
| 方案 B: 全栈 Go (Templ + HTMX) | 单项目，部署简单 | SSR 能力弱，前端灵活性差 |
| 方案 C: 全栈 Python (FastAPI + Jinja2) | 采集器开发更简单 | 前端灵活性差，与用户技术栈不符 |

### 推荐方案

**方案 A（Go + Nuxt 3）**，理由：
1. 用户指定技术栈（Go 后端 + Nuxt 3 前端）
2. 前后端分离便于后续独立演进
3. Nuxt 3 SSR 提供良好的首屏加载体验

---

## 十一、实施计划

### Phase 1：设计（当前）
- 输出本设计文档
- 方案评审和人类确认

### Phase 2：后端实现
1. 初始化 Go module，引入依赖（Gin, GORM, robfig/cron, colly）
2. 实现数据模型和数据库初始化
3. 实现采集器（newsapi → hackernews → arxiv → github）
4. 实现 API Handler
5. 实现定时任务调度器
6. 实现手动触发 API

### Phase 3：前端实现
1. 初始化 Nuxt 3 项目
2. 配置 TailwindCSS + NaiveUI
3. 实现页面布局和导航
4. 实现首页（新闻列表 + 概览）
5. 实现项目页（卡片 + 筛选）
6. 对接后端 API

### Phase 4：集成与本地运行
1. 前后端联调
2. 编写 README.md
3. 本地完整运行验证

---

## 十二、风险与应对

| 风险 | 影响 | 概率 | 应对 |
|------|------|------|------|
| NewsAPI 无有效 API Key | 该源无数据 | 中 | 仅依赖 HN + ArXiv + GitHub Trend，运行时检查并警告 |
| GitHub Trending 反爬 | 项目数据缺失 | 低 | 设置合理 User-Agent，降低请求频率 |
| ArXiv API 响应慢 | 采集耗时增加 | 中 | 设置 30s 超时，不影响其他源 |
| PostgreSQL 未安装 | 无法启动 | 中 | README 中提供安装指引 |
| 前端开发时后端未就绪 | 前端阻塞 | 低 | 前端先用 Mock 数据开发，等后端接口就绪后切换 |

---

## 十三、待确认问题

1. **NewsAPI Key**: 是否需要配置 NewsAPI Key？如无可用 Key，是否直接跳过该源？
2. **采集范围**: ArXiv 采集哪些分类为主？cs.AI / cs.LG / cs.CL 全部采集还是默认 cs.AI？
3. **GitHub Trending**: 是否需要按语言筛选 AI 相关项目，还是显示全部 Trending 项目？
4. **数据留存**: 数据库保留多久的数据？建议 30 天，是否需要调整？
5. **前端 Mock**: 前端开发阶段是否先用 Mock 数据开发，等后端接口就绪后切换？
6. **Go 版本**: Go 1.22+ 是否 OK？（建议使用最新稳定版）
