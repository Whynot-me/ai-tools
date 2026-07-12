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
   - 支持按语言筛选（v1 版本暂不支持分类筛选，仅支持 language 参数过滤）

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
- 用户自定义数据源（不在第一阶段范围内）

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
| `backend/internal/config` | 配置管理（统一加载各采集器参数） |
| `frontend/` | Nuxt 3 前端应用 |

---

## 四、模块设计

### 4.1 `backend/cmd/server` — 后端入口

- **职责**: 配置加载、DB 连接初始化、启动 HTTP 服务和定时任务
- **输入**: 命令行参数、环境变量、配置文件
- **输出**: 无（持续运行的后台进程）
- **关键逻辑**:
  1. 读取配置（DB 连接串、采集器 API Key、端口、ADMIN_TOKEN 等）
  2. 初始化数据库连接，自动建表（AutoMigrate）
  3. 启动 Gin HTTP 服务，注册路由
  4. 注册定时任务（每日 9:00 采集）
  5. **启动空数据检查**: 若数据库中无数据，触发首次采集或提示用户手动触发
  6. 优雅关闭（信号处理）
- **Wiring（模块组装）伪代码**:

```go
func main() {
    cfg := config.Load()                // 加载配置
    db := model.InitDB(cfg.DSN)         // 初始化 DB
    articleCollectors := collector.NewArticleCollectors(cfg)  // 初始化新闻采集器
    projectCollectors := collector.NewProjectCollectors(cfg)  // 初始化项目采集器
    scheduler := scheduler.New(articleCollectors, projectCollectors, db)
    router := api.SetupRouter(db, scheduler)

    // 空数据检查：检测到空库则触发首次采集
    if model.IsEmpty(db) {
        log.Warn("数据库为空，请手动触发采集或等待定时任务")
    }

    go scheduler.Start(cfg.CronSpec)    // 启动定时任务
    router.Run(cfg.ListenAddr)          // 启动 HTTP（含 /healthz, /ready）
}
```

### 4.2 `backend/internal/collector` — 数据采集器

按接口 `ArticleCollector` / `ProjectCollector` 实现多个采集源，便于扩展：

```go
// ArticleCollector 采集新闻类数据（NewsAPI / HN / ArXiv）
type ArticleCollector interface {
    FetchArticles(ctx context.Context) ([]*Article, error)
    Name() string
}

// ProjectCollector 采集项目类数据（GitHub Trending）
type ProjectCollector interface {
    FetchProjects(ctx context.Context) ([]*Project, error)
    Name() string
}

// CollectionResult 携带采集元数据，供调用方判断健康度
type CollectionResult struct {
    Source     string
    RawBytes   int       // 原始响应字节数
    ItemCount  int       // 解析后条目数
    Duration   time.Duration
    Err        error
}
```

| 采集器 | 目标源 | 接口 | 说明 |
|--------|--------|------|------|
| `newsapi` | newsapi.org | ArticleCollector | 使用 API Key，查询 "AI" 关键词 |
| `hackernews` | Hacker News API | ArticleCollector | 获取热门帖子，筛选 AI 相关（关键词匹配标题） |
| `arxiv` | ArXiv API | ArticleCollector | 查询 AI (cs.AI, cs.LG, cs.CL) 分类新论文 |
| `github` | GitHub Trending | ProjectCollector | 爬取 Trending 页面 AI 相关项目 |

**配置管理**（统一通过配置结构体管理）:

```go
type Config struct {
    NewsAPIKey     string        `mapstructure:"NEWSAPI_KEY"`
    NewsAPITimeout time.Duration `mapstructure:"NEWSAPI_TIMEOUT"`
    HNTimeout       time.Duration `mapstructure:"HN_TIMEOUT"`
    ArXivTimeout   time.Duration `mapstructure:"ARXIV_TIMEOUT"`
    // GitHub 采集器配置
    GitHubTimeout    time.Duration `mapstructure:"GITHUB_TIMEOUT"`
    GitHubUserAgent  string        `mapstructure:"GITHUB_USER_AGENT"`
}
```

**异常处理**:
- 每个采集器独立运行，单个源失败不影响其他源
- 网络超时默认 30s（ArXiv 可放宽到 60s）
- 采集结果去重（按外部 ID）
- 采集错误记录日志但不中断流程

**GitHub Trending 爬取稳定性措施**（M2）:
- 设置完整的 HTTP Headers（User-Agent、Accept: text/html, */*、Accept-Language: zh-CN,en-US）
- **解析结果合理性校验**: 若解析结果为 0 条或显著低于历史均值（如 < 5 条），记录 WARNING 级日志并标记该采集器为"部分失败"
- 每次采集记录原始响应字节数和解析条目数到日志，方便排障
- 采集连续失败时自动降级，不影响其他数据源
- 采集日志格式: `collection_result source=github status=ok count=15 raw_bytes=45000 duration=8s`

### 4.3 `backend/internal/model` — 数据模型

**输入**: 采集器解析后的结构化数据  
**输出**: GORM 模型定义，供 API 和采集器使用

关键设计：
- 使用 GORM AutoMigrate 自动建表
- 所有表含 `created_at` 和 `updated_at`
- **幂等写入**: 使用 `INSERT ... ON CONFLICT DO NOTHING`（`Clauses(clause.OnConflict{DoNothing: true})`），避免先查后插的竞态条件
- **事务保证**: 每个采集源的数据写入使用独立数据库事务包裹，一个源内的写入要么全部成功，要么全部回滚（不同源之间不需要跨源事务）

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
| POST | /api/v1/collect | 手动触发采集（Token 鉴权，异步返回 run_id） |
| GET | /api/v1/collect/status | 查询采集状态（?run_id=123） |
| GET | /healthz | 存活检查 |
| GET | /ready | 就绪检查（含 DB 连接检查） |

### 4.5 `backend/internal/scheduler` — 定时任务与并发保护

**输入**: 定时触发信号  
**输出**: 调用 Collector 采集并存储数据到 DB

**定时调度**:
- 使用 `robfig/cron` 库管理定时任务
- 默认每天 9:00 执行
- 支持手动触发采集（API: POST /api/v1/collect）

**并发保护（M1）**:
```go
type Scheduler struct {
    collecting   int32  // atomic 状态标记: 0=空闲, 1=采集中
    mu           sync.Mutex
    collectedAt  time.Time
}

func (s *Scheduler) Collect(ctx context.Context) error {
    if !atomic.CompareAndSwapInt32(&s.collecting, 0, 1) {
        return ErrCollectionInProgress  // 调用方返回 409
    }

    // 使用 context.WithTimeout 保证超时取消
    // goroutine 与锁生命周期严格绑定，不存在锁释放后后台仍在运行的窗口
    ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
    defer cancel()

    err := s.runCollection(ctx)
    atomic.StoreInt32(&s.collecting, 0)
    return err
}

func (s *Scheduler) runCollection(ctx context.Context) error {
    // 所有采集器和 DB 写入都接收 ctx
    // 超时/取消时通过 ctx.Done() 传递取消信号
    // 采集器实现应监听 ctx.Done() 及时返回
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }
    // 执行采集逻辑...
    return nil
}
```

- 使用 `sync.Mutex` + `sync/atomic` 状态标记（单进程场景，无需分布式锁）
- 正在采集时调用方收到 `409 Conflict`
- 锁超时保护：15 分钟超时通过 context.WithTimeout 传递取消信号，不再依赖 goroutine + time.After 模式，消除锁释放后残留 goroutine 继续执行的风险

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
- **空数据提示**: 后端返回各数据源状态信息，前端在对应模块展示提示（如"NewsAPI 未配置，该源暂不可用"）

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
| source_id | VARCHAR(500) | 来源端原始 ID，方便与数据源对齐排查 |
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

#### `collection_runs` — 采集运行记录

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 自增主键 |
| trigger_type | VARCHAR(20) NOT NULL | 触发方式: `scheduled` / `manual` |
| status | VARCHAR(20) NOT NULL | 状态: `running` / `completed` / `failed` / `partial` |
| started_at | TIMESTAMPTZ NOT NULL | 采集开始时间 |
| finished_at | TIMESTAMPTZ | 采集结束时间 |
| duration_ms | INTEGER | 总耗时（毫秒） |
| created_at | TIMESTAMPTZ | 创建时间 |

#### `collection_source_results` — 各源采集结果明细

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 自增主键 |
| run_id | BIGINT NOT NULL | 关联 `collection_runs.id` |
| source | VARCHAR(100) NOT NULL | 采集器名称（如 `newsapi` / `hackernews` / `arxiv` / `github`） |
| status | VARCHAR(20) NOT NULL | 状态: `ok` / `failed` / `skipped` |
| item_count | INTEGER DEFAULT 0 | 采集条目数 |
| raw_bytes | INTEGER DEFAULT 0 | 原始响应字节数 |
| error_message | TEXT | 错误信息（仅 failed 时填写） |
| created_at | TIMESTAMPTZ | 创建时间 |

**说明**:
- 每次采集（定时或手动）先创建一条 `collection_runs` 记录（status = running），所有源采集完成后更新 status 和 duration
- 每个源采集完成后写入一条 `collection_source_results` 记录
- 通过 `collection_runs` 表可以查询最近 N 次采集的历史状态，包括"部分失败"和"连续失败"的检测
- 即使进程重启，采集历史不丢失

### 5.2 索引建议

```sql
-- articles
CREATE INDEX idx_articles_published_at ON articles(published_at DESC);
CREATE INDEX idx_articles_source ON articles(source);
CREATE UNIQUE INDEX idx_articles_url ON articles(url);
CREATE UNIQUE INDEX uniq_articles_source_external_id ON articles(source, external_id);

-- projects
CREATE INDEX idx_projects_collected_at ON projects(collected_at DESC);
CREATE INDEX idx_projects_language ON projects(language);
CREATE INDEX idx_projects_stars ON projects(stars DESC);
CREATE INDEX idx_projects_topics ON projects USING GIN(topics);  -- 支持 topics 数组查询
CREATE UNIQUE INDEX uniq_projects_name_collected_at ON projects(name, collected_at);
```

### 5.3 数据一致性

- **去重**: articles 表通过 `(source, external_id)` 唯一约束 + `url` 唯一约束 + `INSERT ... ON CONFLICT DO NOTHING` 幂等写入；projects 通过 `(name, collected_at)` 唯一约束 + `INSERT ... ON CONFLICT DO NOTHING` 幂等写入
- **事务保证**: 每个采集源（source）的写入操作包裹在独立数据库事务中，一个源内部的写入要么全部成功，要么全部回滚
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

### 6.2 获取新闻详情

```
GET /api/v1/news/:id
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "title": "xxx",
    "summary": "xxx",
    "source": "newsapi",
    "source_name": "NewsAPI",
    "url": "https://...",
    "published_at": "2026-07-12T08:00:00Z"
  }
}
```

### 6.3 获取项目列表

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
        "topics": ["ai", "ml"],
        "collected_at": "2026-07-12"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 20
  }
}
```

### 6.4 获取语言列表

```
GET /api/v1/languages
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": ["Go", "Python", "TypeScript", "Rust"]
}
```

### 6.5 获取概览统计

```
GET /api/v1/stats
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "today_news_count": 42,
    "today_projects_count": 15,
    "total_news_count": 500,
    "last_collect_time": "2026-07-12T09:00:00Z",
    "last_collect_status": "completed",
    "last_collect_run_id": 123,
    "failed_sources": [],
    "disabled_sources": ["newsapi"]
  }
}
```

**字段说明**:
| 字段 | 说明 |
|------|------|
| last_collect_status | 最近一次采集的总体状态: `completed` / `failed` / `partial` / `running` / `null`（从未采集） |
| last_collect_run_id | 最近一次采集的 `collection_runs.id` |
| failed_sources | 最近一次采集中失败的数据源列表 |
| disabled_sources | 因配置缺失（如 API Key 未设置）而跳过的数据源列表 |

### 6.6 手动触发采集（异步）

**设计说明**: 采集任务可能耗时数十秒到数分钟，采用异步模式——请求立即返回 `202 Accepted`，调用方通过返回的 `run_id` 轮询采集状态。

```
POST /api/v1/collect
Authorization: Bearer <admin-token>
```

**成功响应**（202 Accepted）:
```json
{
  "code": 0,
  "message": "collection started",
  "data": {
    "run_id": 123
  }
}
```

**冲突响应**（采集中）:
```json
{
  "code": 2001,
  "message": "采集正在进行中，请稍后重试"
}
```

### 6.7 查询采集状态

```
GET /api/v1/collect/status?run_id=123
```

**响应**:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "run_id": 123,
    "status": "running",
    "trigger_type": "manual",
    "started_at": "2026-07-12T09:00:00Z",
    "duration_ms": null,
    "sources": [
      {"source": "newsapi", "status": "ok", "item_count": 20},
      {"source": "hackernews", "status": "ok", "item_count": 15},
      {"source": "arxiv", "status": "failed", "error_message": "timeout"},
      {"source": "github", "status": "ok", "item_count": 10}
    ]
  }
}
```

**status 枚举**: `running` / `completed` / `failed` / `partial`

### 6.8 健康检查端点

#### 存活检查

```
GET /healthz
```

**响应** (200):
```
OK
```

#### 就绪检查

```
GET /ready
```

**正常响应** (200):
```json
{
  "status": "ok",
  "database": "connected"
}
```

**异常响应** (503):
```json
{
  "status": "error",
  "database": "disconnected",
  "error": "connection refused"
}
```

### 6.9 统一错误格式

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
| 1001 | 通用参数错误 |
| 1002 | 资源不存在 |
| 2001 | 采集正在执行中 |
| 2002 | 采集器 Key 未配置 |
| 2003 | 采集记录不存在 |
| 5001 | 数据库错误 |
| 5002 | 外部 API 调用错误 |
| 5000 | 通用服务器内部错误 |

### 6.10 跨域配置

后端启用 CORS，允许前端 `http://localhost:3000` 访问。

---

## 七、核心流程

### 7.1 正常流程

**每日采集流程**:
```
09:00 定时触发
  → 检查 atomic 状态（是否已在采集中）
  → 设置采集中状态
  → 创建 collection_runs 记录（status=running）
  → 并行调用所有采集器（每个采集器独立超时控制，通过 ctx 传递取消信号）
    → newsapi: GET https://newsapi.org/v2/everything?q=AI
    → hackernews: GET https://hacker-news.firebaseio.com/v0/topstories.json
    → arxiv: GET http://export.arxiv.org/api/query?search_query=cat:cs.AI
    → github: GET https://github.com/trending（含完整 HTTP Headers）
  → 各采集器解析响应，转换为统一结构
  → 每个采集源独立事务写入 DB（INSERT ... ON CONFLICT DO NOTHING）
  → 每个源完成后写入 collection_source_results（记录状态、条目数、耗时、错误信息）
  → 更新 collection_runs 状态（completed/partial/failed）、duration、finished_at
  → 日志记录采集结果（格式: collection_result source=xxx status=ok/fail count=N raw_bytes=N duration=N）
  → 清除采集中状态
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
| 手动触发时正在采集中 | 返回 409 Conflict（错误码 2001） |
| 某个采集源超时/不可用 | 跳过该源，不影响其他源采集 |
| GitHub 采集器解析结果为 0 条 | 记录 WARNING 日志，标记为"部分失败"，不影响其他源 |
| 单个采集源写入 DB 失败 | 该源事务回滚，不影响其他源已写入数据 |
| 全部采集源失败 | 记录错误日志，保留已有数据，下次定时重试 |
| 数据库连接失败 | 启动失败，/ready 返回 503，输出明确错误信息 |
| API Key 未配置 | 跳过对应采集器，日志警告，/ready 响应中包含源状态信息 |
| 前端请求后端超时 | 前端显示友好错误提示 |
| 首次启动数据库为空 | 日志提示用户手动触发采集，或等待次日 9:00 定时任务 |

### 7.3 重试和补偿

- 每个采集器最多重试 2 次（指数退避：5s, 15s）
- 定时任务失败后等待下一次触发，不自动补跑
- 支持 API 手动触发补偿采集
- 锁超时保护：采集卡死超过 15 分钟通过 context.WithTimeout 取消，锁与 goroutine 生命周期严格绑定

---

## 八、权限与安全

### 8.1 权限设计

本项目为单用户本地运行，简化权限设计：
- **公开接口**: GET 类接口无需鉴权
- **管理接口**: POST /api/v1/collect 通过 Bearer Token 鉴权（从环境变量 `ADMIN_TOKEN` 读取）
- **安全失败**: `ADMIN_TOKEN` 缺失时，拒绝所有管理请求（返回 403），并在启动日志中明确提示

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

### 9.3 监控与可观测性

| 指标 | 说明 |
|------|------|
| 采集成功/失败计数 | 每次采集记录 |
| 各源采集耗时和原始字节数 | 用于定位慢源和排障 |
| 数据库连接状态 | 通过 /ready 端点暴露 |
| 结构化采集摘要日志 | `collection_result source=xxx status=ok count=N duration=N` 格式，支持 grep 快速定位 |

### 9.4 健康检查

| 端点 | 用途 | 预期行为 |
|------|------|----------|
| GET /healthz | 进程存活检查 | 始终返回 200 |
| GET /ready | 就绪检查（含 DB 连接验证） | DB 正常返回 200，异常返回 503 |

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
2. 实现配置管理模块
3. 实现数据模型和数据库初始化（含 AutoMigrate）
4. 实现采集器（newsapi → hackernews → arxiv → github），含并发保护和结果校验
5. 实现 API Handler（含统一响应格式、健康检查、错误码）
6. 实现定时任务调度器（含 atomic 锁保护）
7. 实现手动触发 API（Token 鉴权 + 并发冲突检测）

### Phase 3：前端实现
1. 初始化 Nuxt 3 项目
2. 配置 TailwindCSS + NaiveUI
3. 实现页面布局和导航
4. 实现首页（新闻列表 + 概览）
5. 实现项目页（卡片 + 筛选）
6. 对接后端 API

### Phase 4：测试策略
- **采集器单元测试**: 使用 Mock 数据测试各采集器解析逻辑、超时处理、空结果处理
- **API Handler 测试**: 使用 Gin `httptest` 测试各端点（含错误码、分页、鉴权）
- **集成测试**: 使用 testcontainers-go 启动 PostgreSQL 进行 DB 操作测试（可选，本地开发可简化）
- 测试优先级：API Handler > Collector（mock） > DB 操作

### Phase 5：集成与本地运行
1. 前后端联调
2. 编写 README.md（含依赖安装、数据库初始化、本地启动步骤）
3. 本地完整运行验证

---

## 十二、风险与应对

| 风险 | 影响 | 概率 | 应对 |
|------|------|------|------|
| NewsAPI 无有效 API Key | 该源无数据 | 中 | 仅依赖 HN + ArXiv + GitHub Trend，运行时检查并警告，/ready 暴露源状态 |
| GitHub Trending 反爬或 HTML 结构变更 | 项目数据缺失或静默失败 | 中 | 完整 HTTP Headers、结果合理性校验（< 5 条报警）、记录原始字节数、降级跳过 |
| ArXiv API 响应慢 | 采集耗时增加 | 中 | 设置 60s 超时（较其他源更宽松），不影响其他源 |
| PostgreSQL 未安装 | 无法启动 | 中 | README 中提供安装指引，/ready 快速反馈 DB 状态 |
| 前端开发时后端未就绪 | 前端阻塞 | 低 | 前端先用 Mock 数据开发，等后端接口就绪后切换 |
| 采集进程卡死 | 锁无法释放 | 低 | 15 分钟超时通过 context.WithTimeout 取消，不存在残留 goroutine 风险 |

---

## 十三、未来扩展预留

> 本章节记录已明确不进入 v1、但架构上需预先留出扩展方向的内容，避免后续大规模重构。

### 13.1 本期范围声明

v1 聚焦于"AI 新闻 + GitHub 项目日报"的采集、存储和展示，**不实现**以下能力：

- Chat / 对话式交互
- RAG（检索增强生成）
- 知识库索引和向量检索
- 多用户 / 权限体系
- 模型 API 管理

### 13.2 架构扩展方向

如果后续需要增加 Chat / RAG，建议的架构演进路径如下：

#### 13.2.1 增加 Service 层

当前分层为 `api → model/collector/scheduler`，建议演进为：

```
internal/
├── api/          # HTTP handler（只处理参数解析、鉴权、响应格式化）
├── service/      # 业务逻辑层（NewsService, ProjectService, CollectService, ChatService, RAGService）
├── repository/   # 数据访问层（替代 model 中直接调用 GORM）
├── collector/    # 采集器（保持不变）
├── scheduler/    # 调度器（保持不变）
├── llm/          # LLM provider 抽象（OpenAI / 本地模型 / 其他供应商）
├── rag/          # 文档切片、embedding、向量检索、引用组装
└── model/        # 数据模型定义
```

**v1 推荐做法**：本期不强制重构为 service 层，但新增 handler 时应避免直接在 handler 中写入复杂业务逻辑，保持 handler 薄、为后续抽取 service 层留出空间。

#### 13.2.2 内容模型与知识模型分离

当前 `articles` / `projects` 是展示模型，不等于 RAG 知识模型。后续建议补充：

| 表名 | 用途 | 说明 |
|------|------|------|
| `documents` | 统一承载可检索内容 | 文章、项目 README、论文摘要等的统一视图 |
| `document_chunks` | 切片后的文本块 | 按段落或固定窗口切片，每块关联 source document |
| `embeddings` | 向量数据 | 使用 PostgreSQL + pgvector 扩展，避免引入独立向量库 |
| `conversations` | 会话 | chat 会话元数据 |
| `messages` | 消息记录 | 用户消息、助手回复、引用来源、token 用量、错误状态 |

数据流：`collector → articles/projects → index_jobs → document_chunks → embeddings → retrieval → chat`

**关键约束**：采集结果写入 `articles`/`projects` 后，由异步索引任务写入 `documents`/`chunks`/`embeddings`，**不在采集事务中同步做 embedding**，避免 embedding 调用的慢、失败、限流影响日报核心采集稳定性。

#### 13.2.3 Chat API 的流式响应预留

如果后续做聊天，API 设计建议：

- `POST /api/v1/chat/conversations` — 创建会话
- `GET /api/v1/chat/conversations` — 会话列表
- `POST /api/v1/chat/conversations/:id/messages` — 发送消息（流式返回使用 SSE）
- 响应中支持 `citations` 字段，用于 RAG 引用新闻、项目、论文来源

本地项目使用 SSE 比 WebSocket 实现成本更低，且与 Nuxt 3 的 `useFetch` / `EventSource` 集成良好。

#### 13.2.4 权限扩展

当前 `ADMIN_TOKEN` 仅覆盖手动触发采集等管理操作。后续如果增加 chat 功能：

- 管理接口与普通页面接口保持分离
- 模型 API Key 只走环境变量，不入库、不回传前端
- chat 请求添加并发限制和超时控制，避免模型调用失控

### 13.3 技术选型建议（未来）

| 能力 | 推荐方案 | 备选 |
|------|----------|------|
| 向量存储 | PostgreSQL + pgvector | Redis Stack, Milvus |
| LLM Provider 抽象 | 自定义 `internal/llm` 接口 | LangChain Go（如成熟度足够） |
| 流式响应 | SSE (Server-Sent Events) | WebSocket |
| 文档切片 | 自定义 chunker（按段落/窗口） | — |

### 13.4 对当前实现的约束

- 本期采集、存储、展示的代码应保持独立，不依赖任何 LLM / RAG 组件
- 不引入 `pgvector` 或任何向量数据库依赖
- 数据库 schema 中不与未来表名冲突（避免使用 `documents`、`conversations` 等表名）

---

## 十四、待确认问题

1. **NewsAPI Key**: 是否需要配置 NewsAPI Key？如无可用 Key，是否直接跳过该源？
2. **采集范围**: ArXiv 采集哪些分类为主？cs.AI / cs.LG / cs.CL 全部采集还是默认 cs.AI？
3. **GitHub Trending**: 是否需要按语言筛选 AI 相关项目，还是显示全部 Trending 项目？
4. **数据留存**: 数据库保留多久的数据？建议 30 天，是否需要调整？
5. **前端 Mock**: 前端开发阶段是否先用 Mock 数据开发，等后端接口就绪后切换？
6. **Go 版本**: Go 1.22+ 是否 OK？（建议使用最新稳定版）
7. **ADMIN_TOKEN 策略**: 手动触发 API 的 Token 由启动时随机生成并在日志输出，还是由用户在 `.env` 中预设？
8. **前端 Mock 工具**: 如前端使用 Mock，是否使用 MSW 或 Nuxt mock 插件，还是简单手写假数据？
9. **需求变更流程**: 开发过程中 owner 提出新需求（如增加 RSS 订阅），变更流程如何？（建议：新需求开新 issue 单独处理，不影响当前 scope）
10. **采集失败告警**: 当前仅记录日志。连续 N 天采集失败时，是否需要某种通知机制？
