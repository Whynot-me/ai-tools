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

### 架构原则

本方案采用 **领域驱动设计（DDD）** 分层架构，严格遵循单向依赖规则：

```
interfaces/http → application → domain ← infrastructure
                                   ↑
                              shared (被所有层引用)
```

- **domain**：零外部依赖。定义实体、值对象、领域服务、repository 接口。不依赖 GORM、Gin、HTTP client、cron、LLM SDK。
- **application**：依赖 domain。编排用例、管理事务边界，不包含基础设施细节。
- **interfaces**：依赖 application。只处理 HTTP 参数解析、鉴权、响应格式化。
- **infrastructure**：依赖 domain 的 repository 接口提供实现。包含 GORM 持久化、外部 API 适配器、cron 调度器、LLM provider。
- **bootstrap**：在 main 中组装所有依赖（DI / wire）。
- **shared**：被所有层引用的通用类型（分页、错误码、时间、配置）。

### Bounded Context 划分

| 上下文 | v1 实现 | 说明 |
|--------|---------|------|
| **content** | ✅ 完整实现 | 文章和项目的领域模型、展示、查询 |
| **collection** | ✅ 完整实现 | 采集任务编排、源级结果、重试、幂等 |
| **brief** | ✅ 完整实现 | 每日简报生成（LLM）、查询、重生成（状态机 generating→succeeded/failed） |
| **knowledge** | ❌ 不实现（预留边界） | 文档、切片、embedding、向量检索 |
| **chat** | ❌ 不实现（预留边界） | 会话、消息、模型调用 |
| **admin** | ✅ 部分实现 | 健康检查、手动触发、简报重生成、配置状态暴露 |

v1 只实现 `content` + `collection` + `brief` + `admin`（部分），但目录结构和依赖方向已按所有上下文建好。`knowledge` / `chat` 在 domain 层定义边界接口，不实现业务逻辑。

### 系统架构

```
┌─────────────────────────────────────────────────────────┐
│                    前端 (Nuxt 3)                         │
│              Vue 3 + TypeScript + TailwindCSS            │
└──────────────────────┬──────────────────────────────────┘
                       │ HTTP / JSON
┌──────────────────────▼──────────────────────────────────┐
│              interfaces/http (Gin)                       │
│  Handler / DTO / 鉴权 / 统一响应 / 健康检查                 │
├─────────────────────────────────────────────────────────┤
│              application                                 │
│  UseCase: ListArticles / ListProjects /                  │
│  TriggerCollection / GetCollectionStatus                 │
├─────────────────────────────────────────────────────────┤
│              domain                                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐  │
│  │ content  │  │collection│  │knowledge │  │  chat  │  │
│  │ Entity   │  │ Entity   │  │ (边界)   │  │ (边界) │  │
│  │ ValueObj │  │ ValueObj │  │          │  │        │  │
│  │ Repo Int │  │ Repo Int │  │          │  │        │  │
│  └──────────┘  └──────────┘  └──────────┘  └────────┘  │
├─────────────────────────────────────────────────────────┤
│              infrastructure                              │
│  ┌──────────────┐  ┌─────────────────┐  ┌───────────┐   │
│  │ persistence  │  │ collector        │  │   cron    │   │
│  │ /postgres    │  │ /newsapi         │  │ scheduler │   │
│  │ GORM 实现    │  │ /hackernews      │  │           │   │
│  │              │  │ /arxiv           │  │           │   │
│  │              │  │ /githubtrending  │  │           │   │
│  └──────────────┘  └─────────────────┘  └───────────┘   │
└─────────────────────────────────────────────────────────┘
                       │
                ┌──────▼──────┐
                │  PostgreSQL  │
                └─────────────┘
```

### 目录结构

```
backend/
├── cmd/server/main.go          # 入口：bootstrap 组装 + 启动
├── internal/
│   ├── interfaces/
│   │   └── http/               # Gin handler、DTO、统一响应格式
│   ├── application/            # 应用服务 / use case
│   │   ├── content/            # ListArticles, ListProjects, GetArticle, GetProject
│   │   └── collection/         # TriggerCollection, GetCollectionStatus
│   ├── domain/
│   │   ├── content/            # Article, Project, ArticleRepository, ProjectRepository
│   │   ├── collection/         # CollectionRun, SourceResult, RunRepository
│   │   ├── knowledge/          # Document, DocumentChunk, Embedding (边界接口，v1 不实现)
│   │   └── chat/              # Conversation, Message, Citation (边界接口，v1 不实现)
│   ├── infrastructure/
│   │   ├── persistence/
│   │   │   └── postgres/       # GORM 模型 + repository 实现
│   │   ├── collector/
│   │   │   ├── newsapi/        # NewsAPI 适配器 (ArticleCollector)
│   │   │   ├── hackernews/     # Hacker News 适配器 (ArticleCollector)
│   │   │   ├── arxiv/          # ArXiv 适配器 (ArticleCollector)
│   │   │   └── githubtrending/ # GitHub Trending 适配器 (ProjectCollector)
│   │   ├── cron/               # robfig/cron 定时任务适配器
│   │   └── llm/               # LLM provider 适配器 (v1 占位)
│   ├── shared/                 # 通用类型：分页、错误码、时间、配置
│   └── bootstrap/              # 依赖组装 / DI
├── go.mod / go.sum
```

### 上下游依赖

| 依赖 | 用途 | 适配位置 |
|------|------|----------|
| NewsAPI (newsapi.org) | 获取 AI 新闻 | infrastructure/collector/newsapi |
| Hacker News API | 获取 AI 相关讨论 | infrastructure/collector/hackernews |
| ArXiv API | 获取 AI 论文 | infrastructure/collector/arxiv |
| GitHub Trending | 获取 AI 热门项目 | infrastructure/collector/githubtrending |
| PostgreSQL | 数据持久化 | infrastructure/persistence/postgres |
| Nuxt 3 前端 | 展示数据 | frontend/ |

---

## 四、模块设计

### 4.1 `backend/cmd/server` — 后端入口

- **职责**: 配置加载、依赖组装（bootstrap DI）、启动 HTTP 服务和定时任务
- **输入**: 命令行参数、环境变量、配置文件
- **输出**: 无（持续运行的后台进程）
- **关键逻辑**:
  1. 读取配置（DB 连接串、采集器 API Key、端口、ADMIN_TOKEN 等）
  2. 初始化数据库连接，执行 AutoMigrate
  3. 通过 bootstrap 组装所有依赖（domain → infrastructure → application → interfaces）
  4. 启动 Gin HTTP 服务，注册路由
  5. 注册定时任务（每日 9:00 采集）
  6. **启动空数据检查**: 若数据库中无数据，触发首次采集或提示用户手动触发
  7. 优雅关闭（信号处理）
- **Wiring（依赖组装）伪代码**:

```go
func main() {
    cfg := config.Load()                       // shared.Config

    // === infrastructure ===
    db := postgres.NewDB(cfg.DSN)
    postgres.AutoMigrate(db)

    articleRepo := postgres.NewArticleRepo(db) // content.ArticleRepository
    projectRepo := postgres.NewProjectRepo(db) // content.ProjectRepository
    runRepo := postgres.NewRunRepo(db)         // collection.RunRepository
    txnMgr := postgres.NewTransactionManager(db) // collection.TransactionManager

    collectors := []collection.ArticleCollector{
        newsapi.New(cfg),
        hackernews.New(cfg),
        arxiv.New(cfg),
    }
    projectCollectors := []collection.ProjectCollector{
        githubtrending.New(cfg),
    }

    // === application ===
    articleSvc := content.NewArticleService(articleRepo)
    projectSvc := content.NewProjectService(projectRepo)
    collectSvc := collection.NewCollectService(
        txnMgr, collectors, projectCollectors, articleRepo, projectRepo, runRepo,
    )

    // === interfaces/http ===
    router := httpapi.SetupRouter(articleSvc, projectSvc, collectSvc, cfg)

    // === infrastructure/cron ===
    sched := cron.NewScheduler(collectSvc)
    sched.Start(cfg.CronSpec)

    // 空数据检查
    if articleRepo.IsEmpty(ctx) && projectRepo.IsEmpty(ctx) {
        log.Warn("数据库为空，请手动触发采集或等待定时任务")
    }

    router.Run(cfg.ListenAddr)
}
```

### 4.2 `backend/internal/domain` — 领域层

**约束**: 零外部依赖，不依赖 GORM、Gin、HTTP client、cron、LLM SDK。定义核心实体、值对象、repository 接口。

#### 4.2.1 domain/content — 内容上下文

```go
package content

// Article 新闻实体
type Article struct {
    ID          int64
    Title       string
    Summary     string
    Source      string    // newsapi / hackernews / arxiv
    SourceName  string
    SourceID    string    // 来源端原始 ID
    URL         string
    ExternalID  string    // 用于去重
    PublishedAt time.Time
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// Project GitHub 项目实体
type Project struct {
    ID           int64
    Name         string    // owner/repo
    Description  string
    URL          string
    Language     string
    Stars        int
    StarsToday   int
    Forks        int
    Topics       []string
    CollectedAt  time.Time
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

// ArticleRepository 仓储接口（实现放在 infrastructure/persistence）
type ArticleRepository interface {
    FindByID(ctx context.Context, id int64) (*Article, error)
    List(ctx context.Context, page, pageSize int, source string) ([]*Article, int64, error)
    BatchUpsert(ctx context.Context, articles []*Article) error
    IsEmpty(ctx context.Context) (bool, error)
}

// ProjectRepository 仓储接口
type ProjectRepository interface {
    FindByID(ctx context.Context, id int64) (*Project, error)
    List(ctx context.Context, page, pageSize int, language string, date string) ([]*Project, int64, error)
    ListLanguages(ctx context.Context) ([]string, error)
    BatchUpsert(ctx context.Context, projects []*Project) error
    IsEmpty(ctx context.Context) (bool, error)
}
```

#### 4.2.2 domain/collection — 采集上下文

```go
package collection

// CollectionRun 采集运行记录实体
type CollectionRun struct {
    ID          int64
    TriggerType string          // scheduled / manual
    Status      string          // running / completed / failed / partial
    StartedAt   time.Time
    FinishedAt  *time.Time
    DurationMs  *int
    CreatedAt   time.Time
}

// SourceResult 各源采集结果值对象
type SourceResult struct {
    RunID         int64
    Source        string
    Status        string        // ok / failed / skipped
    ItemCount     int
    RawBytes      int
    ErrorMessage  string
}

// CollectedArticle 采集器产出的原始文章数据（值对象）
// 由 application 层转换为 content.Article 实体后落库
type CollectedArticle struct {
    Title       string
    Summary     string
    Source      string
    SourceName  string
    SourceID    string
    URL         string
    ExternalID  string
    PublishedAt time.Time
}

// CollectedProject 采集器产出的原始项目数据（值对象）
// 由 application 层转换为 content.Project 实体后落库
type CollectedProject struct {
    Name        string
    Description string
    URL         string
    Language    string
    Stars       int
    StarsToday  int
    Forks       int
    Topics      []string
}

// ArticleCollector 采集器接口（由 infrastructure/collector 实现）
type ArticleCollector interface {
    FetchArticles(ctx context.Context) ([]CollectedArticle, error)
    Name() string
}

// ProjectCollector 采集器接口
type ProjectCollector interface {
    FetchProjects(ctx context.Context) ([]CollectedProject, error)
    Name() string
}

// RunRepository 采集运行仓储接口
type RunRepository interface {
    CreateRun(ctx context.Context, run *CollectionRun) error
    UpdateRun(ctx context.Context, run *CollectionRun) error
    AddSourceResult(ctx context.Context, result *SourceResult) error
    GetRun(ctx context.Context, runID int64) (*CollectionRun, error)
    GetLatestRun(ctx context.Context) (*CollectionRun, error)
    GetLatestSourceResults(ctx context.Context, runID int64) ([]*SourceResult, error)
}
```

#### 4.2.3 domain/knowledge — 知识库上下文（v1 边界接口）

```go
package knowledge

// Document 可检索文档
type Document struct {
    ID       int64
    Title    string
    Content  string
    Source   string      // article / project / manual
    SourceID int64
}

// DocumentRepository 文档仓储接口（由 infrastructure/persistence 实现）
type DocumentRepository interface {
    Save(ctx context.Context, doc *Document) error
    FindByID(ctx context.Context, id int64) (*Document, error)
    Search(ctx context.Context, query string, limit int) ([]*Document, error)
}

// Retriever 向量检索接口（由 infrastructure/llm 实现）
type Retriever interface {
    Retrieve(ctx context.Context, query string, topK int) ([]*Document, error)
}
```

> v1 仅定义实体和端口接口占位，不实现业务逻辑，不引入 pgvector / embedding 依赖。

#### 4.2.4 domain/chat — 对话上下文（v1 边界接口）

```go
package chat

type Conversation struct {
    ID        int64
    Title     string
    CreatedAt time.Time
}

type Message struct {
    ID             int64
    ConversationID int64
    Role           string       // user / assistant
    Content        string
    Citations      []Citation
}

type Citation struct {
    SourceType string    // article / project
    SourceID   int64
    Snippet    string
}

// ConversationRepository 会话仓储接口
type ConversationRepository interface {
    Create(ctx context.Context, conv *Conversation) error
    FindByID(ctx context.Context, id int64) (*Conversation, error)
    List(ctx context.Context, page, pageSize int) ([]*Conversation, int64, error)
}

// MessageRepository 消息仓储接口
type MessageRepository interface {
    Create(ctx context.Context, msg *Message) error
    ListByConversation(ctx context.Context, convID int64) ([]*Message, error)
}

// LLMPort LLM 调用端口（由 infrastructure/llm 实现）
type LLMPort interface {
    Chat(ctx context.Context, req LLMChatRequest) (*LLMChatResponse, error)
    ChatStream(ctx context.Context, req LLMChatRequest) (<-chan string, error)
}
```

> v1 仅定义实体和端口接口占位，不实现业务逻辑。

### 4.3 `backend/internal/application` — 应用层

**约束**: 仅依赖 domain 层接口，编排用例逻辑、管理事务边界，不包含基础设施细节。

#### 4.3.1 application/content — 内容用例

```go
package content

type ArticleService struct {
    repo content.ArticleRepository
}

func NewArticleService(repo content.ArticleRepository) *ArticleService

// ListArticles — 分页查询新闻列表，可选按 source 筛选
func (s *ArticleService) ListArticles(ctx context.Context, page, pageSize int, source string) ([]content.Article, int64, error)

// GetArticle — 查询单条新闻详情
func (s *ArticleService) GetArticle(ctx context.Context, id int64) (*content.Article, error)


type ProjectService struct {
    repo content.ProjectRepository
}

func NewProjectService(repo content.ProjectRepository) *ProjectService

// ListProjects — 分页查询项目列表，可选按 language / date 筛选
func (s *ProjectService) ListProjects(ctx context.Context, page, pageSize int, language, date string) ([]content.Project, int64, error)

// GetProject — 查询单个项目详情
func (s *ProjectService) GetProject(ctx context.Context, id int64) (*content.Project, error)

// ListLanguages — 获取所有已采集的项目语言列表
func (s *ProjectService) ListLanguages(ctx context.Context) ([]string, error)
```

#### 4.3.2 application/collection — 采集用例

```go
package collection

// TransactionManager 事务管理器端口（由 infrastructure/persistence 实现）
// 用于在 use case 中声明事务边界
type TransactionManager interface {
    Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type CollectService struct {
    // atomic 并发锁，覆盖 manual 和 scheduled 两种触发，覆盖整个后台采集生命周期
    collecting        int32
    txnMgr            TransactionManager
    articleCollectors []collection.ArticleCollector
    projectCollectors []collection.ProjectCollector
    articleRepo       content.ArticleRepository
    projectRepo       content.ProjectRepository
    runRepo           collection.RunRepository
}

// TriggerCollection — 触发一次全量采集，返回 run_id
// 原子锁在 CollectService 内部管理，cron 和 HTTP handler 只需直接调用
func (s *CollectService) TriggerCollection(ctx context.Context, triggerType string) (int64, error)

// GetCollectionStatus — 查询指定 run_id 的采集状态和各源明细
func (s *CollectService) GetCollectionStatus(ctx context.Context, runID int64) (*RunStatus, error)

// GetLatestStats — 获取概览统计（今日/总数、最近采集状态、失败/禁用源）
func (s *CollectService) GetLatestStats(ctx context.Context) (*Stats, error)
```

**TriggerCollection 伪代码**:

```go
func (s *CollectService) TriggerCollection(ctx context.Context, triggerType string) (int64, error) {
    if !atomic.CompareAndSwapInt32(&s.collecting, 0, 1) {
        return 0, ErrCollectionInProgress   // 409 Conflict
    }

    // 创建采集运行记录
    run := &collection.CollectionRun{
        TriggerType: triggerType,
        Status:      "running",
        StartedAt:   time.Now(),
    }
    if err := s.runRepo.CreateRun(ctx, run); err != nil {
        atomic.StoreInt32(&s.collecting, 0)
        return 0, err
    }

    // 后台异步执行采集
    go s.runCollection(context.Background(), run.ID)
    return run.ID, nil
}

func (s *CollectService) runCollection(ctx context.Context, runID int64) {
    ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
    defer cancel()
    defer atomic.StoreInt32(&s.collecting, 0)   // 采集结束时释放锁

    // 各采集器并行执行，逐一提交事务事务
    // 使用 txnMgr 声明事务边界：
    //   txnMgr.Execute(ctx, func(txCtx context.Context) error {
    //       s.runRepo.UpdateRun(txCtx, run)
    //       s.articleRepo.BatchUpsert(txCtx, articles)
    //       s.runRepo.AddSourceResult(txCtx, result)
    //       return nil
    //   })
}
```

### 4.4 `backend/internal/interfaces/http` — HTTP 接口层

**职责**: 参数解析、鉴权、统一响应格式化  
**框架**: Gin  
**依赖**: 仅依赖 application 层 service

**路由表**:

| 方法 | 路径 | Handler | 鉴权 |
|------|------|---------|------|
| GET | /api/v1/news | ListArticles | 无 |
| GET | /api/v1/news/:id | GetArticle | 无 |
| GET | /api/v1/projects | ListProjects | 无 |
| GET | /api/v1/projects/:id | GetProject | 无 |
| GET | /api/v1/languages | ListLanguages | 无 |
| GET | /api/v1/stats | GetStats | 无 |
| POST | /api/v1/collect | TriggerCollection | Bearer Token |
| GET | /api/v1/collect/status | GetCollectionStatus | 无 |
| GET | /healthz | HealthCheck | 无 |
| GET | /ready | ReadinessCheck | 无 |

**统一响应格式**:

```go
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

type PaginatedData struct {
    Items    interface{} `json:"items"`
    Total    int64       `json:"total"`
    Page     int         `json:"page"`
    PageSize int         `json:"page_size"`
}
```

**Handler 示例**:

```go
func (h *ArticleHandler) ListArticles(c *gin.Context) {
    var req ListArticlesRequest
    if err := c.ShouldBindQuery(&req); err != nil {
        c.JSON(400, Response{Code: 1001, Message: "参数错误: " + err.Error()})
        return
    }
    articles, total, err := h.svc.ListArticles(c.Request.Context(), req.Page, req.PageSize, req.Source)
    if err != nil {
        c.JSON(500, Response{Code: 5001, Message: "数据库错误"})
        return
    }
    c.JSON(200, Response{Code: 0, Message: "ok", Data: PaginatedData{
        Items:    articles,
        Total:    total,
        Page:     req.Page,
        PageSize: req.PageSize,
    }})
}
```

**鉴权中间件**:

```go
func AdminAuthMiddleware(token string) gin.HandlerFunc {
    return func(c *gin.Context) {
        if token == "" {
            c.AbortWithStatusJSON(403, Response{Code: 1001, Message: "管理员 Token 未配置"})
            return
        }
        if c.GetHeader("Authorization") != "Bearer "+token {
            c.AbortWithStatusJSON(403, Response{Code: 1001, Message: "无效 Token"})
            return
        }
        c.Next()
    }
}
```

### 4.5 `backend/internal/infrastructure` — 基础设施层

实现 domain 层定义的接口，不暴露具体实现细节到上层。

#### 4.5.1 persistence/postgres — GORM 持久化

**职责**: 实现 domain 层 repository 接口。

**GORM 模型**（包内私有，不暴露到 domain）:

```go
type articleModel struct {
    ID          int64     `gorm:"primaryKey;autoIncrement"`
    Title       string    `gorm:"type:varchar(500);not null"`
    Summary     string    `gorm:"type:text"`
    Source      string    `gorm:"type:varchar(100);not null;index"`
    SourceName  string    `gorm:"type:varchar(200)"`
    SourceID    string    `gorm:"type:varchar(500)"`
    URL         string    `gorm:"type:varchar(1000);not null;uniqueIndex"`
    ExternalID  string    `gorm:"type:varchar(500);index"`
    PublishedAt time.Time `gorm:"type:timestamptz;index"`
    CreatedAt   time.Time `gorm:"type:timestamptz;autoCreateTime"`
    UpdatedAt   time.Time `gorm:"type:timestamptz;autoUpdateTime"`
}

func (articleModel) TableName() string { return "articles" }
```

**Repository 实现示例**:

```go
type articleRepo struct {
    db *gorm.DB
}

func NewArticleRepo(db *gorm.DB) domain.ArticleRepository {
    return &articleRepo{db: db}
}

func (r *articleRepo) BatchUpsert(ctx context.Context, articles []*domain.Article) error {
    models := toModels(articles)
    return r.db.WithContext(ctx).
        Clauses(clause.OnConflict{DoNothing: true}).
        CreateInBatches(models, 100).Error
}
```

**幂等写入**: `INSERT ... ON CONFLICT DO NOTHING`，避免先查后插的竞态条件。  
**事务保证**: 每个采集源的写入使用独立事务包裹，一个源内全成功或全回滚。

#### 4.5.2 collector — 外部 API 适配器

实现 domain 层的 `ArticleCollector` / `ProjectCollector` 接口。

| 适配器 | 目标源 | 接口 | 说明 |
|--------|--------|------|------|
| `newsapi` | newsapi.org | ArticleCollector | API Key，查询 "AI" 关键词 |
| `hackernews` | Hacker News API | ArticleCollector | 热门帖子，关键词匹配标题 |
| `arxiv` | ArXiv API | ArticleCollector | cs.AI, cs.LG, cs.CL 分类 |
| `githubtrending` | GitHub Trending | ProjectCollector | 爬取 Trending 页面 |

**异常处理**:
- 每个采集器独立运行，单个源失败不影响其他源
- 网络超时默认 30s（ArXiv 放宽到 60s）
- 采集错误记录日志不中断流程

**GitHub Trending 爬取稳定性措施**:
- 完整 HTTP Headers（User-Agent、Accept、Accept-Language）
- **解析结果合理性校验**: 0 条或显著低于历史均值（< 5 条）→ WARNING 日志 + "部分失败"
- 采集日志格式: `collection_result source=github status=ok count=15 raw_bytes=45000 duration=8s`

#### 4.5.3 cron — 定时任务适配器

**职责**: 定时触发采集任务  
**框架**: `robfig/cron`

- 默认每天 9:00 执行
- 通过 application/collection CollectService 触发
- 并发锁统一在 CollectService 内部管理，cron 适配器无需独立维护锁

```go
type Scheduler struct {
    svc *collection.CollectService
}

func (s *Scheduler) Collect(ctx context.Context) error {
    _, err := s.svc.TriggerCollection(ctx, "scheduled")
    return err
}
```

### 4.6 `backend/internal/shared` — 共享层

被所有层引用，包含通用类型。

```go
package shared

type Pagination struct {
    Page     int `form:"page"`
    PageSize int `form:"page_size"`
}

type Config struct {
    DSN             string
    ListenAddr      string
    CronSpec        string
    AdminToken      string
    NewsAPIKey      string
    NewsAPITimeout  time.Duration
    HNTimeout       time.Duration
    ArXivTimeout    time.Duration
    GitHubTimeout   time.Duration
    GitHubUserAgent string
}
```

### 4.7 `frontend/` — Nuxt 3 前端

**页面结构**:

```
/              → 首页（新闻列表 + 热门项目概览）
/projects      → 项目页（GitHub 项目卡片 + 筛选）
/news          → 新闻列表页
/news/:id      → 新闻详情（外部链接跳转）
```

**数据获取**:
- 使用 Nuxt 3 `useFetch` / `useAsyncData` SSR 请求后端 API
- 前端开发时可配置 `apiBase` 指向 `http://localhost:8080`
- **空数据提示**: 后端返回各数据源状态信息，前端展示友好提示

**UI 组件规划**:
- `AppHeader` — 顶部导航
- `NewsCard` — 新闻卡片
- `ProjectCard` — 项目卡片
- `LanguageFilter` — 语言筛选器
- `Pagination` — 分页组件
- `StatCard` — 统计卡片

---

## 五、数据设计

> 以下表结构对应 `infrastructure/persistence/postgres` 层的 GORM 模型，是物理存储实现。domain 层不直接感知这些表结构，通过 repository 接口访问数据。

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

#### `briefs` — 每日简报表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 自增主键 |
| date | DATE NOT NULL UNIQUE | 简报日期（按应用时区） |
| content | TEXT NOT NULL | LLM 生成的中文 Markdown 简报内容 |
| status | VARCHAR(20) NOT NULL | 状态: `generating` / `succeeded` / `failed` |
| llm_provider | VARCHAR(100) | 生成简报的 LLM 提供方（如 `deepseek`），仅成功时填写 |
| error_message | TEXT | 失败原因（仅 failed 时填写） |
| generated_at | TIMESTAMPTZ | 生成完成时间 |
| created_at | TIMESTAMPTZ | 创建时间 |
| updated_at | TIMESTAMPTZ | 更新时间 |

**说明**:
- `date` 唯一，生成时通过 `ON CONFLICT (date) DO UPDATE` 幂等写入；同一天重复触发只会更新现有记录
- 生成过程中先写入 `status = generating` 记录，LLM 返回后更新为 `succeeded` / `failed`
- 状态机：generating → succeeded / failed；失败重试 3 次；超过 10 分钟的孤儿生成任务可被新任务覆盖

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
- 采集数据默认保留最近 30 天（`DATA_RETENTION_DAYS` 可配置，`0` 为永久保留），由定时任务在每日采集后自动清理过期数据（按 `created_at` 删除 articles / projects，并清理关联的运行记录）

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

### 6.8 每日简报

#### 获取今日简报

```
GET /api/v1/briefs/today
```

**正常响应** (200):
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "date": "2026-08-02",
    "content": "# 每日 AI 简报\n\n## 行业动态\n...",
    "status": "succeeded",
    "llm_provider": "deepseek",
    "generated_at": "2026-08-02T09:30:00+08:00"
  },
  "enabled": true
}
```

**简报未生成** (200，当日暂无简报):
```json
{
  "code": 0,
  "message": "ok",
  "data": null,
  "enabled": true
}
```

**简报功能未启用**（`LLM_API_KEY` 为空，200）:
```json
{
  "code": 0,
  "message": "ok",
  "data": null,
  "enabled": false
}
```

#### 查询简报列表 / 指定日期

```
GET /api/v1/briefs?date=YYYY-MM-DD
GET /api/v1/briefs?page=1&page_size=20
```

- `date` 提供时返回指定日期简报；否则返回分页列表（默认 `page=1&page_size=20`，`page_size` 最大 100）
- 指定日期无简报时 `data` 为 `null`

#### 手动重生成简报

```
POST /api/v1/briefs/regenerate?date=YYYY-MM-DD
Authorization: Bearer <ADMIN_TOKEN>
```

- `date` 省略时默认当天（应用时区）
- **异步执行**，成功返回 202：

```json
{
  "code": 0,
  "message": "ok",
  "data": {"date": "2026-08-02", "status": "generating"}
}
```

- 简报正在生成中 → 409，错误码 `2001`
- 指定日期无采集数据 → 400，错误码 `1001`
- 简报功能未启用 → 500，错误码 `5000`

### 6.9 健康检查端点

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
  "database": "connected",
  "brief": {"enabled": true}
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

- `brief.enabled`：简报功能启用状态，`LLM_API_KEY` 为空时为 `false`（该场景下数据库正常时仍返回 200）

### 6.10 统一错误格式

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
| 1003 | 请求过于频繁（HTTP 429，限流触发） |
| 2001 | 采集正在执行中 / 简报正在生成中 |
| 2002 | 采集器 Key 未配置 |
| 2003 | 采集记录不存在 |
| 5001 | 数据库错误 |
| 5002 | 外部 API 调用错误 |
| 5000 | 通用服务器内部错误 |

### 6.11 跨域配置

后端启用 CORS，允许前端 `http://localhost:3000` 访问。

---

## 七、核心流程

### 7.1 正常流程

**每日采集流程**:
```
09:00 定时触发 / POST /api/v1/collect 手动触发
  → CollectService.TriggerCollection 检查 atomic 锁
  → 锁空闲：获取锁，创建 collection_runs 记录（status=running）
  → 锁占用：返回 409 Conflict（错误码 2001）
  → 后台 goroutine 执行 runCollection（15 分钟超时）
    → 并行调用所有采集器（每个采集器独立超时控制）
      → newsapi: GET https://newsapi.org/v2/everything?q=AI
      → hackernews: GET https://hacker-news.firebaseio.com/v0/topstories.json
      → arxiv: GET http://export.arxiv.org/api/query?search_query=cat:cs.AI
      → github: GET https://github.com/trending（含完整 HTTP Headers）
    → 各采集器解析响应，转换为 CollectedArticle / CollectedProject
    → application 层将值对象转换为 content.Article / content.Project
    → 使用 TransactionManager 声明事务边界
    → 每个采集源在独立事务中写入 DB（INSERT ... ON CONFLICT DO NOTHING）
    → 每个源完成后写入 collection_source_results
    → 更新 collection_runs 状态、duration、finished_at
    → 日志记录采集结果
  → runCollection 结束时 defer 释放 atomic 锁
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
- 锁超时保护：采集卡死超过 15 分钟通过 context.WithTimeout 取消，锁在 CollectService 内与 goroutine 生命周期严格绑定

---

## 八、权限与安全

### 8.1 权限设计

本项目为单用户本地运行，简化权限设计：
- **公开接口**: GET 类接口无需鉴权（news、projects、languages、stats、collect/status、briefs 的 GET）
- **管理接口**: `POST /api/v1/collect`、`POST /api/v1/briefs/regenerate` 通过 Bearer Token 鉴权（从环境变量 `ADMIN_TOKEN` 读取）
- **安全失败**: `ADMIN_TOKEN` 缺失时，拒绝所有管理请求（返回 403），并在启动日志中明确提示

### 8.2 公开 API 限流

公开只读接口默认不限流。设置 `RATE_LIMIT_RATE` 后启用基于令牌桶的全局限流：

- 所有公开请求共享同一个令牌桶，`RATE_LIMIT_RATE` 控制令牌补充速率（请求/秒），`RATE_LIMIT_BURST` 控制桶容量（瞬时突发请求数，缺省取 RATE 四舍五入，最小 1）
- 桶内令牌耗尽时返回 HTTP 429，响应体 `{"code":1003,"message":"请求过于频繁，请稍后重试"}`，并附带 `Retry-After` 头（`ceil(1/rate)`，下限 1）
- 管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）与健康检查（`/healthz`、`/ready`）不受限流
- 实现位于 `middleware/rate_limit.go`，基于 `golang.org/x/time/rate`，在 router 的 public 子组挂载
- 全局单桶无法区分客户端：单个客户端打满会影响所有用户，可按需调大 rate/burst 缓解

### 8.3 敏感数据处理

- API Key（NewsAPI）仅存储在环境变量或 `.env` 文件中
- `.env` 已加入 `.gitignore`，不会被提交
- 数据库连接串通过环境变量配置

### 8.4 数据安全

- 所有数据为公开数据（新闻和 GitHub 公开项目）
- 无用户隐私数据

---

## 九、性能与稳定性

### 9.1 性能风险

| 场景 | 风险等级 | 应对策略 |
|------|---------|----------|
| 新闻列表查询量大 | 低（单用户） | 无需特殊优化 |
| 采集器网络请求慢 | 低 | 异步并行采集，设置超时 |
| 数据库数据增长 | 低 | 定时任务按 `DATA_RETENTION_DAYS`（默认 30 天，`0` 永久保留）在每日采集后自动清理过期数据 |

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
| GET /ready | 就绪检查（含 DB 连接验证） | DB 正常返回 200，异常返回 503；响应含 `brief.enabled` 字段（`LLM_API_KEY` 为空时为 `false`，此时 DB 正常仍返回 200） |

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

### Phase 2：DDD 骨架搭建
1. 初始化 Go module，引入依赖（Gin, GORM, robfig/cron）
2. 搭建 DDD 目录结构（domain / application / interfaces / infrastructure / shared / bootstrap）
3. 定义 domain 层实体、值对象、repository 接口（content + collection 上下文）
4. 定义 domain 层 knowledge / chat 边界接口（仅占位，不实现业务逻辑）
5. 实现 shared 层通用类型（Config、分页、错误码、时间工具）

### Phase 3：基础设施实现
1. 实现 persistence/postgres 层：GORM 模型、AutoMigrate、repository 接口实现、TransactionManager 实现
2. 实现 collector 适配器（newsapi → hackernews → arxiv → githubtrending），含超时和重试
3. 实现 cron 定时任务适配器（通过 CollectService 触发，无需独立维护锁）
4. 编写 adapter 单元测试（mock data 测试解析逻辑、空结果、超时）

### Phase 4：应用服务 + HTTP 接口
1. 实现 application/content use case：ArticleService（ListArticles、GetArticle）和 ProjectService（ListProjects、GetProject、ListLanguages）
2. 实现 application/collection use case：TriggerCollection（含 atomic 锁 + TransactionManager）、GetCollectionStatus、GetLatestStats
3. 实现 interfaces/http：handler、DTO、统一响应格式、健康检查、鉴权中间件
4. bootstrap 组装所有依赖，验证完整调用链路
5. 编写 handler 测试（Gin httptest 各端点）

### Phase 5：前端实现
1. 初始化 Nuxt 3 项目，配置 TailwindCSS + NaiveUI
2. 实现页面布局、导航、各页面组件
3. 对接后端 API（先 mock 数据，后端就绪后切换）

### Phase 6：集成与本地运行
1. 前后端联调
2. 编写 README.md（含依赖安装、数据库初始化、本地启动步骤）
3. 本地完整运行验证

### 交付顺序总结

```
Phase 2 (domain)          domain 实体 + 接口  ← 不依赖任何框架
      ↓
Phase 3 (infrastructure)  GORM 实现 / 采集器  ← 依赖 domain 接口
      ↓
Phase 4 (app + http)      use case + handler  ← 依赖 domain + infrastructure
      ↓
Phase 5 (frontend)        Nuxt 3 页面          ← 依赖后端 API
      ↓
Phase 6 (集成)            联调 + README
```

每层自底向上构建，上层依赖下层接口，可独立编译和测试。

---

## 十二、Docker Compose 部署

生产部署采用 Docker Compose 一键编排全栈（Go 后端 + Nuxt 3 前端 + PostgreSQL + nginx），单命令启动、健康链依赖等待、数据卷持久化。

### 12.1 服务组成

| 服务 | 镜像 | 说明 |
|------|------|------|
| `postgres` | postgres:15-alpine | 数据库，`pgdata` 命名卷持久化，`pg_isready` healthcheck |
| `backend` | 本地构建（`backend/Dockerfile`） | 多阶段构建（golang:1.25-alpine → 静态编译 alpine），GORM AutoMigrate |
| `frontend` | 本地构建（`frontend/Dockerfile`） | 多阶段构建（node:22-alpine build → `.output` runtime） |
| `nginx` | nginx:alpine | 统一入口：`/api/*` → backend:8088、`/` → frontend:3000、`location = /healthz` 直通 |

依赖顺序由 `depends_on condition: service_healthy` 健康链保障：postgres → backend → frontend → nginx。

### 12.2 配置注入

- 根目录 `.env`（模板 `.env.example`）由 compose `environment` 全量插值注入各容器
- `DOMAIN` 设置后 nginx 启用 443（`nginx/certs/fullchain.pem` + `privkey.pem`）并 80→443 跳转；证书缺失时 `entrypoint.sh` 降级为仅 80 服务
- backend / frontend 的 `.dockerignore` 排除 `.env`，密钥不进入镜像
- 后端 `LLM_API_KEY` 留空时简报功能自动关闭（`/ready` 返回 `brief.enabled=false`）

### 12.3 数据持久化与迁移

- 数据保存在 `pgdata` 命名卷，`docker compose down` 后重启数据仍在；`docker compose down -v` 才删除数据
- 已有本地开发库时用 `scripts/migrate-pgdata.sh` 迁移：`pg_dump` 导出 → 落盘备份 → TRUNCATE → `pg_restore --clean --if-exists` → 行数对比校验（`--force` 幂等重跑）

### 12.4 运维

```bash
docker compose up -d --build        # 一键构建并启动（按健康链等待）
docker compose ps                   # 服务状态与健康检查
docker compose logs -f backend      # 跟踪后端日志
docker compose down                 # 停止（保留数据卷）
docker compose up -d --build backend # 仅重建后端（改 .env 后生效）
```

对外访问统一走 nginx（默认 80）：`/api/*` 转发后端，其余路径转发前端（SSR）。管理接口（`POST /api/v1/collect`、`POST /api/v1/briefs/regenerate`）需 `ADMIN_TOKEN`（留空返回 403）。

---

## 十三、风险与应对

| 风险 | 影响 | 概率 | 应对 |
|------|------|------|------|
| NewsAPI 无有效 API Key | 该源无数据 | 中 | 仅依赖 HN + ArXiv + GitHub Trend，运行时检查并警告，/ready 暴露源状态 |
| GitHub Trending 反爬或 HTML 结构变更 | 项目数据缺失或静默失败 | 中 | 完整 HTTP Headers、结果合理性校验（< 5 条报警）、记录原始字节数、降级跳过 |
| ArXiv API 响应慢 | 采集耗时增加 | 中 | 设置 60s 超时（较其他源更宽松），不影响其他源 |
| PostgreSQL 未安装 | 无法启动 | 中 | README 中提供安装指引，/ready 快速反馈 DB 状态 |
| 前端开发时后端未就绪 | 前端阻塞 | 低 | 前端先用 Mock 数据开发，等后端接口就绪后切换 |
| 采集进程卡死 | 锁无法释放 | 低 | 15 分钟超时通过 context.WithTimeout 取消，不存在残留 goroutine 风险 |

---

## 十四、未来扩展预留

> 本章节说明已明确不进入 v1、但架构上已预留边界的扩展方向。与"将来再临时补"不同，本方案已在 domain 层定义了各个 bounded context 的边界接口和实体占位，后续扩展时只需在 infrastructure 层补充实现。

### 14.1 v1 范围声明

v1 聚焦于 `content` + `collection` + `brief` + `admin`（部分）四个 bounded context 的完整实现，**不实现**以下能力：

- Chat / 对话式交互
- RAG（检索增强生成）
- 知识库索引和向量检索
- 多用户 / 权限体系
- 模型 API 管理

### 14.2 架构现状

```
domain/
├── content/    -- ✅ 完整实现：Article, Project, ArticleRepository, ProjectRepository
├── collection/ -- ✅ 完整实现：CollectionRun, SourceResult, CollectedArticle, CollectedProject,
│                  RunRepository, ArticleCollector, ProjectCollector
├── brief/      -- ✅ 完整实现：Brief（3 态 generating/succeeded/failed）、BriefRepository、BriefGenerator
├── llm/        -- ✅ 完整实现：LLMPort 通用端口（LLMRequest/LLMResponse/Message 值对象）
├── knowledge/  -- 🚧 边界接口：Document, DocumentRepository, Retriever（v1 不实现业务逻辑）
└── chat/       -- 🚧 边界接口：Conversation, Message, Citation, ConversationRepository,
                  MessageRepository（v1 不实现业务逻辑）

application/
├── content/    -- ✅ ArticleService, ProjectService
├── collection/ -- ✅ CollectService（含 atomic 锁、TransactionManager 端口）
├── brief/      -- ✅ BriefService（atomic 并发锁 + 4 类 top 10 + LLM 重试 3 次 + 孤儿覆盖）
└── ...future: knowledge/, chat/

infrastructure/
├── persistence/postgres/ -- ✅ 含 TransactionManager 实现
├── collector/{arxiv,hackernews,newsapi,githubtrending}/ -- ✅ 数据源适配器
├── cron/                 -- ✅ robfig/cron 定时调度（双 job：采集 + 简报）
└── llm/                  -- ✅ OpenAI-compatible HTTP 客户端（标准库实现，可切换供应商）
```

当需要扩展 Chat/RAG 时，新增代码集中在 infrastructure 和 application 层：

| 新增位置 | 新增内容 |
|----------|----------|
| `infrastructure/persistence/postgres/` | document、document_chunk、conversation、message 表 |
| `infrastructure/llm/` | LLM provider 适配器 |
| `application/knowledge/` | 索引、检索用例 |
| `application/chat/` | 对话、消息用例 |

### 14.3 内容模型与知识模型的关系

当前 `articles` / `projects` 是展示模型。RAG 知识模型需要单独的 `documents` 表统一承载可检索内容：

| 表名 | 用途 | 说明 |
|------|------|------|
| `documents` | 统一承载可检索内容 | 文章、项目 README、论文摘要等的统一视图 |
| `document_chunks` | 切片后的文本块 | 按段落或固定窗口切片 |
| `embeddings` | 向量数据 | PostgreSQL + pgvector 扩展 |
| `conversations` | 会话 | 对话元数据 |
| `messages` | 消息记录 | 用户消息、助手回复、引用来源 |

数据流：`collector → articles/projects → index_jobs → document_chunks → embeddings → retrieval → chat`

**关键约束**：采集写入 `articles`/`projects` 后，由异步索引任务写入 `documents`/`chunks`/`embeddings`，**不在采集事务中同步做 embedding**。

### 14.4 对当前实现的约束

- 简报功能已引入 LLM 依赖（`infrastructure/llm/`，OpenAI-compatible 客户端），`LLM_API_KEY` 为空时简报功能自动关闭
- 不引入 pgvector 或任何向量数据库依赖
- 数据库 schema 中不与未来表名冲突（不使用 `documents`、`conversations` 等作为 v1 表名）

### 14.5 Chat API 流式响应预留

若后续实现聊天，API 设计建议：

- `POST /api/v1/chat/conversations` — 创建会话
- `GET /api/v1/chat/conversations` — 会话列表
- `POST /api/v1/chat/conversations/:id/messages` — 发送消息（流式返回使用 SSE）
- 响应中支持 `citations` 字段，用于 RAG 引用来源

本地项目使用 SSE 比 WebSocket 实现成本更低，与 Nuxt 3 的 `EventSource` 集成良好。

### 14.6 权限扩展方向

当前 `ADMIN_TOKEN` 仅覆盖管理操作。后续增加 chat 功能时：

- 管理接口与普通页面接口保持分离
- 模型 API Key 只走环境变量，不入库、不回传前端
- chat 请求添加并发限制和超时控制

---

## 十五、待确认问题

> 以下问题多数已由实现决策回答（标注 ✅）；仅保留仍开放的问题（标注 ⏳）。

1. ✅ **NewsAPI Key**: 未配置时静默跳过该源（采集器运行时检查）
2. ✅ **采集范围**: ArXiv 采集 `cat:cs.AI + cat:cs.LG + cat:cs.CL` 三个分类，按提交时间倒序取 50 条
3. ✅ **GitHub Trending**: 采集全部 Trending 项目，语言仅作为字段记录（不做 AI 相关筛选）
4. ✅ **数据留存**: 默认保留 30 天，`DATA_RETENTION_DAYS` 可配置（`0` 永久保留），定时任务自动清理
5. ✅ **前端 Mock**: 前端默认 mock 模式开发，`NUXT_PUBLIC_USE_MOCK=false` 切换真实 API
6. ✅ **Go 版本**: Go 1.22+（Dockerfile 构建镜像 golang:1.25-alpine）
7. ✅ **ADMIN_TOKEN 策略**: 由用户在 `.env` 中预设，缺失时管理接口返回 403
8. ✅ **前端 Mock 工具**: 手写假数据（`useMockData.ts`，内置 30 条新闻 + 20 个项目），未引入 MSW
9. ⏳ **需求变更流程**: 开发过程中 owner 提出新需求（如增加 RSS 订阅），变更流程如何？（建议：新需求开新 issue 单独处理，不影响当前 scope）
10. ⏳ **采集失败告警**: 当前仅记录日志。连续 N 天采集失败时，是否需要某种通知机制？
