---
change: add-daily-brief
design-doc: docs/superpowers/specs/2026-07-25-add-daily-brief-design.md
base-ref: a4e7a28ea76276a49b1f766ae6f516dccfbb6f7c
archived-with: 2026-07-26-add-daily-brief
---

# add-daily-brief Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add daily auto-generated Chinese categorized briefs (4 categories x top 10) to the AI news site, with LLM-powered content summarization, falling back gracefully when LLM is not configured.

**Architecture:** New `domain/brief/` bounded context for Brief entity + lifecycle; new `domain/llm/` port for LLM abstraction; existing `domain/content/` gets `ListByDate` on repositories; new `infrastructure/llm/` provides OpenAI-compatible HTTP adapter; new `application/brief/BriefService` orchestrates generation with atomic concurrency lock and 3x retry; existing cron scheduler extended with a second job; new HTTP handler for brief CRUD + regenerate; frontend adds BriefCard on homepage, history list, and detail page with Markdown rendering. Timezone unified via `TIMEZONE` env var, fixing existing `::date=CURRENT_DATE` timezone bugs.

**Tech Stack:** Go 1.25, Gin, GORM, robfig/cron, Nuxt 3 + Vue 3 + TypeScript, marked (Markdown renderer)

## Global Constraints

- All Go files use package path `github.com/Whynot-me/ai-tools/backend/internal/...`
- Existing `ArticleRepository` and `ProjectRepository` signatures must not change — add new methods only
- Brief entity has 3 statuses: `generating`, `succeeded`, `failed`
- LLM prompt input: 4 categories x top 10 items (title + 150-char summary); output: Chinese Markdown 500-800 chars
- Concurrency lock: `atomic.CompareAndSwapInt32` (same pattern as CollectService)
- LLM retry: 3 attempts with exponential backoff (5s/15s/45s)
- `UNIQUE(date)` constraint on briefs table
- Frontend mock mode must continue to work without backend

archived-with: 2026-07-26-add-daily-brief
---

## File Structure

### New Files
| File | Responsibility |
|------|---------------|
| `backend/internal/domain/brief/brief.go` | `Brief` entity, `BriefStatus` type, `BriefRepository` interface, `BriefGenerator` port |
| `backend/internal/domain/brief/errors.go` | Brief-specific error sentinels |
| `backend/internal/domain/llm/llm.go` | `LLMPort` interface, `LLMRequest`/`LLMResponse`/`Message` value objects |
| `backend/internal/infrastructure/llm/openai_client.go` | OpenAI-compatible HTTP adapter (std lib only) |
| `backend/internal/infrastructure/llm/openai_client_test.go` | Tests with mock HTTP server |
| `backend/internal/infrastructure/persistence/postgres/brief_model.go` | GORM model for `briefs` table + `toDomain`/`toModel` |
| `backend/internal/infrastructure/persistence/postgres/brief_repo.go` | `BriefRepository` GORM implementation |
| `backend/internal/application/brief/brief_service.go` | `BriefService`: `GenerateDaily`, `Regenerate`, `GetToday`, `GetByDate`, `List` |
| `backend/internal/application/brief/brief_service_test.go` | Tests with mocked LLM and repo |
| `backend/internal/interfaces/http/handler/brief.go` | `BriefHandler`: `GetToday`, `GetByDate`, `List`, `Regenerate` |
| `frontend/composables/useBrief.ts` | Brief API composable (mock + real) |
| `frontend/components/BriefCard.vue` | Homepage brief card with Markdown summary |
| `frontend/pages/briefs/index.vue` | Brief history list page |
| `frontend/pages/briefs/[date].vue` | Brief detail page with full Markdown render |

### Modified Files
| File | Change |
|------|--------|
| `backend/internal/shared/config.go` | Add `CollectCronSpec`, `BriefCronSpec`, `Timezone`, `LLMProvider`, `LLMAPIKey`, `LLMBaseURL`, `LLMModel`, `LLMTimeout`; rename `CronSpec`->`CollectCronSpec` |
| `backend/cmd/server/main.go` | Load new env vars |
| `backend/internal/domain/content/article.go` | Add `ListByDate(ctx, source, date string, limit int)` to `ArticleRepository` |
| `backend/internal/domain/content/project.go` | Add `ListByDate(ctx, date string, limit int)` to `ProjectRepository` |
| `backend/internal/infrastructure/persistence/postgres/models.go` | Add `briefModel` struct |
| `backend/internal/infrastructure/persistence/postgres/db.go` | Register `briefModel` in `AutoMigrate` |
| `backend/internal/infrastructure/persistence/postgres/article_repo.go` | Implement `ListByDate`; fix `CountPublishedToday` with range query |
| `backend/internal/infrastructure/persistence/postgres/project_repo.go` | Implement `ListByDate`; fix `CountCollectedToday` with range query |
| `backend/internal/infrastructure/cron/scheduler.go` | Support two jobs; accept `CollectCronSpec` and `BriefCronSpec`; check LLM config |
| `backend/internal/bootstrap/app.go` | Wire LLM adapter, BriefService, BriefHandler, second cron job |
| `backend/internal/interfaces/http/router.go` | Register brief routes |
| `backend/internal/interfaces/http/handler/health.go` | Add brief status to `/ready` response |
| `backend/internal/shared/errors.go` | Add `CodeBriefInProgress` (2001, same as collection) |
| `backend/.env.example` | Add new environment variables with comments |
| `frontend/types/index.ts` | Add `Brief` type |
| `frontend/composables/useApi.ts` | Add `getBriefToday`, `getBriefByDate`, `getBriefs` methods |
| `frontend/composables/useMockData.ts` | Add brief mock data |
| `frontend/pages/index.vue` | Add `<BriefCard>` above stats section |
| `frontend/components/AppHeader.vue` | Add "每日简报" nav entry |

archived-with: 2026-07-26-add-daily-brief
---

### Task 1: Domain Layer — brief + llm interfaces + article/project ListByDate

**Files:**
- Create: `backend/internal/domain/brief/brief.go`
- Create: `backend/internal/domain/brief/errors.go`
- Create: `backend/internal/domain/llm/llm.go`
- Modify: `backend/internal/domain/content/article.go` (add `ListByDate`)
- Modify: `backend/internal/domain/content/project.go` (add `ListByDate`)

**Interfaces:**
- Consumes: `domain/content.ArticleRepository`, `domain/content.ProjectRepository` (existing)
- Produces: `domain/brief.Brief`, `domain/brief.BriefRepository`, `domain/brief.BriefGenerator`, `domain/llm.LLMPort`, `domain/llm.LLMRequest`, `domain/llm.LLMResponse`, `domain/llm.Message`

- [x] **Step 1: Create `domain/brief/errors.go` with error sentinels**

```go
package brief

import "errors"

var (
	ErrBriefInProgress     = errors.New("brief generation already in progress")
	ErrBriefNotFound       = errors.New("brief not found")
	ErrLLMNotConfigured    = errors.New("LLM is not configured")
	ErrNoDataForDate       = errors.New("no content data for the specified date")
)
```

- [x] **Step 2: Create `domain/brief/brief.go` — Brief entity + BriefRepository + BriefGenerator**

```go
package brief

import (
	"context"
	"time"
)

// BriefStatus 简报状态
type BriefStatus string

const (
	BriefStatusGenerating BriefStatus = "generating"
	BriefStatusSucceeded  BriefStatus = "succeeded"
	BriefStatusFailed     BriefStatus = "failed"
)

// Brief 每日简报实体
type Brief struct {
	ID           int64       `json:"id"`
	Date         string      `json:"date"` // YYYY-MM-DD
	Content      string      `json:"content"`
	Status       BriefStatus `json:"status"`
	LLMProvider  string      `json:"llm_provider,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
	GeneratedAt  *time.Time  `json:"generated_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// BriefRepository 简报仓储接口
type BriefRepository interface {
	FindByDate(ctx context.Context, date string) (*Brief, error)
	FindToday(ctx context.Context, today string) (*Brief, error)
	List(ctx context.Context, page, pageSize int) ([]*Brief, int64, error)
	Upsert(ctx context.Context, b *Brief) error
	UpdateStatus(ctx context.Context, b *Brief) error
}

// BriefGenerator 简报生成器端口（application 层依赖此接口）
type BriefGenerator interface {
	Generate(ctx context.Context, prompt string) (string, string, error) // returns content, provider, error
}
```

- [x] **Step 3: Create `domain/llm/llm.go` — LLMPort interface + value objects**

```go
package llm

import "context"

// MessageRole 消息角色
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
)

// Message 对话消息
type Message struct {
	Role    MessageRole `json:"role"`
	Content string      `json:"content"`
}

// LLMRequest LLM 请求
type LLMRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// LLMResponse LLM 响应
type LLMResponse struct {
	Content      string
	Provider     string
	TotalTokens  int
}

// LLMPort LLM 调用端口
type LLMPort interface {
	Chat(ctx context.Context, req *LLMRequest) (*LLMResponse, error)
}
```

- [x] **Step 4: Add `ListByDate` to `ArticleRepository` interface**

In `backend/internal/domain/content/article.go`, add after `CountPublishedToday`:
```go
ListByDate(ctx context.Context, source string, date string, limit int) ([]*Article, error)
```

- [x] **Step 5: Add `ListByDate` to `ProjectRepository` interface**

In `backend/internal/domain/content/project.go`, add after `CountCollectedToday`:
```go
ListByDate(ctx context.Context, date string, limit int) ([]*Project, error)
```

- [x] **Step 6: Commit all domain layer changes**

```bash
git add backend/internal/domain/brief/ backend/internal/domain/llm/ backend/internal/domain/content/
git commit -m "feat(brief): add domain layer — brief entity, llm port, ListByDate interfaces"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 2: Shared Config — new fields + env loading

**Files:**
- Modify: `backend/internal/shared/config.go`
- Modify: `backend/cmd/server/main.go`
- Modify: `backend/.env.example`

**Interfaces:**
- Consumes: none
- Produces: `shared.Config` with new fields consumed by all later tasks

- [x] **Step 1: Add new fields to `shared.Config`**

In `backend/internal/shared/config.go`, replace `CronSpec` field and add new fields:

```go
type Config struct {
	DSN               string
	ListenAddr        string
	CollectCronSpec   string        // renamed from CronSpec
	BriefCronSpec     string        // default "30 9 * * *"
	AdminToken        string
	NewsAPIKey        string
	DataRetentionDays int
	Timezone          string        // default "Asia/Shanghai"
	LLMProvider       string        // e.g. "openai"
	LLMAPIKey         string
	LLMBaseURL        string        // e.g. "https://api.openai.com"
	LLMModel          string        // e.g. "gpt-4o-mini"
	LLMTimeout        time.Duration // default 60s
	NewsAPITimeout    time.Duration
	HNTimeout         time.Duration
	ArXivTimeout      time.Duration
	GitHubTimeout     time.Duration
	GitHubUserAgent   string
}
```

- [x] **Step 2: Update `DefaultConfig` defaults**

```go
func DefaultConfig() *Config {
	return &Config{
		DSN:               "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable",
		ListenAddr:        ":8080",
		CollectCronSpec:   "0 9 * * *",
		BriefCronSpec:     "30 9 * * *",
		AdminToken:        "",
		NewsAPIKey:        "",
		DataRetentionDays: 30,
		Timezone:          "Asia/Shanghai",
		LLMProvider:       "openai",
		LLMBaseURL:        "https://api.openai.com",
		LLMModel:          "gpt-4o-mini",
		LLMTimeout:        60 * time.Second,
		NewsAPITimeout:    30 * time.Second,
		HNTimeout:         30 * time.Second,
		ArXivTimeout:      60 * time.Second,
		GitHubTimeout:     30 * time.Second,
		GitHubUserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}
```

- [x] **Step 3: Update `main.go` loadConfig to read new env vars**

In `backend/cmd/server/main.go`, replace `CRON_SPEC` loading and add new ones:

```go
if v := os.Getenv("COLLECT_CRON_SPEC"); v != "" {
	cfg.CollectCronSpec = v
} else if v := os.Getenv("CRON_SPEC"); v != "" {
	cfg.CollectCronSpec = v // backward compat
}
if v := os.Getenv("BRIEF_CRON_SPEC"); v != "" {
	cfg.BriefCronSpec = v
}
if v := os.Getenv("TIMEZONE"); v != "" {
	cfg.Timezone = v
}
if v := os.Getenv("LLM_API_KEY"); v != "" {
	cfg.LLMAPIKey = v
}
if v := os.Getenv("LLM_BASE_URL"); v != "" {
	cfg.LLMBaseURL = v
}
if v := os.Getenv("LLM_MODEL"); v != "" {
	cfg.LLMModel = v
}
if v := os.Getenv("LLM_TIMEOUT"); v != "" {
	if d, err := time.ParseDuration(v); err == nil {
		cfg.LLMTimeout = d
	}
}
```

- [x] **Step 4: Update `.env.example` with new variables**

Write to `backend/.env.example`:
```bash
# ... existing vars ...

# 定时任务
# COLLECT_CRON_SPEC=0 9 * * *    # 采集 cron（默认 09:00）
# BRIEF_CRON_SPEC=30 9 * * *     # 简报 cron（默认 09:30）

# 时区
# TIMEZONE=Asia/Shanghai

# LLM 配置（为空时简报功能禁用）
# LLM_API_KEY=sk-xxx
# LLM_BASE_URL=https://api.openai.com
# LLM_MODEL=gpt-4o-mini
# LLM_TIMEOUT=60s
```

- [x] **Step 5: Commit config changes**

```bash
git add backend/internal/shared/config.go backend/cmd/server/main.go backend/.env.example
git commit -m "feat(config): add brief cron, timezone, LLM config fields"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 3: Infrastructure — LLM OpenAI-compatible HTTP client

**Files:**
- Create: `backend/internal/infrastructure/llm/openai_client.go`
- Create: `backend/internal/infrastructure/llm/openai_client_test.go`

**Interfaces:**
- Consumes: `domain/llm.LLMPort`, `domain/llm.LLMRequest`, `domain/llm.LLMResponse`
- Produces: concrete `*OpenAIClient` implementing `LLMPort`

- [x] **Step 1: Write the failing test**

`backend/internal/infrastructure/llm/openai_client_test.go`:
```go
package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

func TestOpenAIClient_Chat_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"choices": [{"message": {"content": "Hello from LLM"}}],
			"usage": {"total_tokens": 42}
		}`))
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", 30*time.Second)
	resp, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Content != "Hello from LLM" {
		t.Errorf("expected 'Hello from LLM', got '%s'", resp.Content)
	}
}

func TestOpenAIClient_Chat_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", 10*time.Millisecond)
	_, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestOpenAIClient_Chat_NonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error": {"message": "rate limited"}}`))
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL, "test-key", "gpt-4o-mini", 30*time.Second)
	_, err := client.Chat(context.Background(), &domainLLM.LLMRequest{
		Model: "gpt-4o-mini",
		Messages: []domainLLM.Message{
			{Role: domainLLM.RoleUser, Content: "Hi"},
		},
	})
	if err == nil {
		t.Fatal("expected error for non-200 status, got nil")
	}
}
```

- [x] **Step 2: Run test to verify it fails**

```bash
cd backend && go test ./internal/infrastructure/llm/ -v
```
Expected: FAIL with "package .../llm is not in std" or similar (package doesn't exist yet).

- [x] **Step 3: Write `OpenAIClient` implementation**

`backend/internal/infrastructure/llm/openai_client.go`:
```go
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

// chatCompletionRequest OpenAI-compatible chat completion request body
type chatCompletionRequest struct {
	Model       string                  `json:"model"`
	Messages    []chatCompletionMessage `json:"messages"`
	Temperature float64                 `json:"temperature,omitempty"`
	MaxTokens   int                     `json:"max_tokens,omitempty"`
}

type chatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatCompletionResponse OpenAI-compatible chat completion response
type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

type errorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// OpenAIClient OpenAI-compatible HTTP client implementing LLMPort
type OpenAIClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenAIClient(baseURL, apiKey, model string, timeout time.Duration) *OpenAIClient {
	return &OpenAIClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   model,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *OpenAIClient) Chat(ctx context.Context, req *domainLLM.LLMRequest) (*domainLLM.LLMResponse, error) {
	model := req.Model
	if model == "" {
		model = c.model
	}

	apiMessages := make([]chatCompletionMessage, len(req.Messages))
	for i, m := range req.Messages {
		apiMessages[i] = chatCompletionMessage{
			Role:    string(m.Role),
			Content: m.Content,
		}
	}

	apiReq := chatCompletionRequest{
		Model:       model,
		Messages:    apiMessages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp errorResponse
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("llm api error (status=%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("llm api error (status=%d)", resp.StatusCode)
	}

	var apiResp chatCompletionResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response failed: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("llm response has no choices")
	}

	return &domainLLM.LLMResponse{
		Content:     apiResp.Choices[0].Message.Content,
		Provider:    c.model,
		TotalTokens: apiResp.Usage.TotalTokens,
	}, nil
}
```

- [x] **Step 4: Run tests to verify they pass**

```bash
cd backend && go test ./internal/infrastructure/llm/ -v
```
Expected: ALL PASS

- [x] **Step 5: Commit**

```bash
git add backend/internal/infrastructure/llm/
git commit -m "feat(llm): add OpenAI-compatible HTTP client implementing LLMPort"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 4: Infrastructure — briefs table + BriefRepository GORM impl

**Files:**
- Create: `backend/internal/infrastructure/persistence/postgres/brief_model.go`
- Create: `backend/internal/infrastructure/persistence/postgres/brief_repo.go`
- Modify: `backend/internal/infrastructure/persistence/postgres/db.go`
- Modify: `backend/internal/domain/brief/brief.go` (no, already done — just confirming)

**Interfaces:**
- Consumes: `domain/brief.Brief`, `domain/brief.BriefRepository`
- Produces: `briefModel` GORM model, concrete `*briefRepo` implementing `BriefRepository`

- [x] **Step 1: Create `briefModel` GORM model**

`backend/internal/infrastructure/persistence/postgres/brief_model.go`:
```go
package postgres

import (
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
)

type briefModel struct {
	ID           int64      `gorm:"primaryKey;autoIncrement"`
	Date         string     `gorm:"type:date;not null;uniqueIndex:uniq_briefs_date"`
	Content      string     `gorm:"type:text"`
	Status       string     `gorm:"type:varchar(20);not null;default:generating"`
	LLMProvider  string     `gorm:"type:varchar(50)"`
	ErrorMessage string     `gorm:"type:text"`
	GeneratedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;autoUpdateTime"`
}

func (briefModel) TableName() string { return "briefs" }

func (m *briefModel) toDomain() *domainBrief.Brief {
	return &domainBrief.Brief{
		ID:           m.ID,
		Date:         m.Date,
		Content:      m.Content,
		Status:       domainBrief.BriefStatus(m.Status),
		LLMProvider:  m.LLMProvider,
		ErrorMessage: m.ErrorMessage,
		GeneratedAt:  m.GeneratedAt,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func toBriefModel(b *domainBrief.Brief) *briefModel {
	return &briefModel{
		ID:           b.ID,
		Date:         b.Date,
		Content:      b.Content,
		Status:       string(b.Status),
		LLMProvider:  b.LLMProvider,
		ErrorMessage: b.ErrorMessage,
		GeneratedAt:  b.GeneratedAt,
	}
}
```

- [x] **Step 2: Register `briefModel` in `AutoMigrate`**

In `backend/internal/infrastructure/persistence/postgres/db.go`, add `&briefModel{}` to the `AutoMigrate` call:
```go
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&articleModel{},
		&projectModel{},
		&collectionRunModel{},
		&sourceResultModel{},
		&briefModel{},
	)
}
```

- [x] **Step 3: Write the failing test for brief repo**

`backend/internal/infrastructure/persistence/postgres/brief_repo_test.go`:
```go
package postgres

import (
	"context"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
)

func TestBriefRepo_UpsertAndFindByDate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBriefRepo(db)
	ctx := context.Background()
	date := "2026-07-25"

	brief := &domainBrief.Brief{
		Date:    date,
		Content: "# Test Brief",
		Status:  domainBrief.BriefStatusGenerating,
	}

	if err := repo.Upsert(ctx, brief); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	found, err := repo.FindByDate(ctx, date)
	if err != nil {
		t.Fatalf("FindByDate failed: %v", err)
	}
	if found == nil {
		t.Fatal("FindByDate returned nil")
	}
	if found.Date != date {
		t.Errorf("expected date %s, got %s", date, found.Date)
	}
	if found.Status != domainBrief.BriefStatusGenerating {
		t.Errorf("expected status generating, got %s", found.Status)
	}

	now := time.Now()
	brief.Status = domainBrief.BriefStatusSucceeded
	brief.Content = "# Updated Brief"
	brief.LLMProvider = "gpt-4o-mini"
	brief.GeneratedAt = &now
	if err := repo.UpdateStatus(ctx, brief); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	updated, err := repo.FindByDate(ctx, date)
	if err != nil {
		t.Fatalf("FindByDate after update failed: %v", err)
	}
	if updated.Status != domainBrief.BriefStatusSucceeded {
		t.Errorf("expected status succeeded, got %s", updated.Status)
	}
	if updated.Content != "# Updated Brief" {
		t.Errorf("expected updated content, got %s", updated.Content)
	}
}

func TestBriefRepo_List(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBriefRepo(db)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		date := "2026-07-2" + string(rune('0'+i))
		repo.Upsert(ctx, &domainBrief.Brief{
			Date:   date,
			Status: domainBrief.BriefStatusSucceeded,
		})
	}

	briefs, total, err := repo.List(ctx, 1, 3)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	if len(briefs) != 3 {
		t.Errorf("expected 3 items, got %d", len(briefs))
	}
}
```

- [x] **Step 4: Run test to verify it fails**

```bash
cd backend && go test ./internal/infrastructure/persistence/postgres/ -run TestBriefRepo -v
```
Expected: FAIL (repo not implemented yet)

- [x] **Step 5: Implement `briefRepo`**

`backend/internal/infrastructure/persistence/postgres/brief_repo.go`:
```go
package postgres

import (
	"context"
	"fmt"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type briefRepo struct {
	db *gorm.DB
}

func NewBriefRepo(db *gorm.DB) domainBrief.BriefRepository {
	return &briefRepo{db: db}
}

func (r *briefRepo) FindByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	var m briefModel
	err := ExtractDB(ctx, r.db).WithContext(ctx).Where("date = ?", date).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询简报失败: %w", err)
	}
	return m.toDomain(), nil
}

func (r *briefRepo) FindToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return r.FindByDate(ctx, today)
}

func (r *briefRepo) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&briefModel{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计简报数失败: %w", err)
	}

	offset := (page - 1) * pageSize
	var models []briefModel
	if err := query.Order("date DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("查询简报列表失败: %w", err)
	}

	result := make([]*domainBrief.Brief, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, total, nil
}

func (r *briefRepo) Upsert(ctx context.Context, b *domainBrief.Brief) error {
	m := toBriefModel(b)
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return ExtractDB(ctx, r.db).WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "date"}},
			DoUpdates: clause.AssignmentColumns([]string{"content", "status", "llm_provider", "error_message", "generated_at", "updated_at"}),
		}).
		Create(m).Error
}

func (r *briefRepo) UpdateStatus(ctx context.Context, b *domainBrief.Brief) error {
	updates := map[string]interface{}{
		"status":        string(b.Status),
		"content":       b.Content,
		"llm_provider":  b.LLMProvider,
		"error_message": b.ErrorMessage,
		"generated_at":  b.GeneratedAt,
		"updated_at":    time.Now(),
	}
	return ExtractDB(ctx, r.db).WithContext(ctx).Model(&briefModel{}).
		Where("date = ?", b.Date).
		Updates(updates).Error
}
```

- [x] **Step 6: Run tests to verify they pass**

```bash
cd backend && go test ./internal/infrastructure/persistence/postgres/ -run TestBriefRepo -v
```
Expected: ALL PASS

- [x] **Step 7: Commit**

```bash
git add backend/internal/infrastructure/persistence/postgres/brief_model.go backend/internal/infrastructure/persistence/postgres/brief_repo.go backend/internal/infrastructure/persistence/postgres/brief_repo_test.go backend/internal/infrastructure/persistence/postgres/db.go
git commit -m "feat(brief): add briefs table and BriefRepository GORM implementation"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 5: Repository ListByDate implementations + fix CountToday timezone bugs

**Files:**
- Modify: `backend/internal/infrastructure/persistence/postgres/article_repo.go`
- Modify: `backend/internal/infrastructure/persistence/postgres/project_repo.go`

**Interfaces:**
- Consumes: `domain/content.ArticleRepository`, `domain/content.ProjectRepository` (with newly added `ListByDate`)
- Produces: concrete implementations of `ListByDate`; fixed `CountPublishedToday`/`CountCollectedToday` using range queries

- [x] **Step 1: Add `ListByDate` to `articleRepo` and fix `CountPublishedToday`**

First, add a `location` field to `articleRepo` and accept it via constructor:

```go
type articleRepo struct {
	db       *gorm.DB
	location *time.Location
}

func NewArticleRepo(db *gorm.DB, location *time.Location) domainContent.ArticleRepository {
	if location == nil {
		location = time.UTC
	}
	return &articleRepo{db: db, location: location}
}
```

Then add:
```go
func (r *articleRepo) ListByDate(ctx context.Context, source string, date string, limit int) ([]*domainContent.Article, error) {
	start, end := dateRange(date, r.location)
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).
		Where("published_at >= ? AND published_at < ?", start, end)
	if source != "" {
		query = query.Where("source = ?", source)
	}

	var models []articleModel
	if err := query.Order("published_at DESC").Limit(limit).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("按日期查询文章失败: %w", err)
	}

	result := make([]*domainContent.Article, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, nil
}
```

Fix `CountPublishedToday` to use location-aware range query:
```go
func (r *articleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	today := time.Now().In(r.location).Format("2006-01-02")
	start, end := dateRange(today, r.location)
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&articleModel{}).
		Where("published_at >= ? AND published_at < ?", start, end).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计今日文章数失败: %w", err)
	}
	return count, nil
}
```

Add helper at bottom of file:
```go
// dateRange 将 YYYY-MM-DD 字符串转为当天 00:00 ~ 次日 00:00 的范围（应用 cfg.Timezone）
func dateRange(date string, loc *time.Location) (start, end time.Time) {
	start, _ = time.ParseInLocation("2006-01-02", date, loc)
	end = start.Add(24 * time.Hour)
	return
}
```

- [x] **Step 2: Add `ListByDate` to `projectRepo` and fix `CountCollectedToday`**

Same constructor pattern for `projectRepo`:
```go
type projectRepo struct {
	db       *gorm.DB
	location *time.Location
}

func NewProjectRepo(db *gorm.DB, location *time.Location) domainContent.ProjectRepository {
	if location == nil {
		location = time.UTC
	}
	return &projectRepo{db: db, location: location}
}
```

Add:
```go
func (r *projectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	start, end := dateRange(date, r.location)
	query := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).
		Where("collected_at >= ? AND collected_at < ?", start, end)

	var models []projectModel
	if err := query.Order("stars_today DESC, stars DESC").Limit(limit).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("按日期查询项目失败: %w", err)
	}

	result := make([]*domainContent.Project, len(models))
	for i := range models {
		result[i] = models[i].toDomain()
	}
	return result, nil
}
```

Fix `CountCollectedToday` to use location-aware range query:
```go
func (r *projectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	today := time.Now().In(r.location).Format("2006-01-02")
	start, end := dateRange(today, r.location)
	var count int64
	err := ExtractDB(ctx, r.db).WithContext(ctx).Model(&projectModel{}).
		Where("collected_at >= ? AND collected_at < ?", start, end).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计今日项目数失败: %w", err)
	}
	return count, nil
}
```

- [x] **Step 3: Update existing test setup to pass UTC location**

In `backend/internal/infrastructure/persistence/postgres/repo_test.go`, update the calls in `TestArticleRepo_DeleteOlderThan` and `TestProjectRepo_DeleteOlderThan` to pass `time.UTC`:
```go
repo := NewArticleRepo(db, time.UTC)
// ...
repo := NewProjectRepo(db, time.UTC)
```

- [x] **Step 4: Run existing tests to verify no regressions**

```bash
cd backend && go test ./internal/infrastructure/persistence/postgres/ -v
```
Expected: ALL PASS

- [x] **Step 5: Commit**

```bash
git add backend/internal/infrastructure/persistence/postgres/article_repo.go backend/internal/infrastructure/persistence/postgres/project_repo.go backend/internal/infrastructure/persistence/postgres/repo_test.go
git commit -m "feat(repo): add ListByDate; fix CountToday timezone with range query"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 6: Application — BriefService

**Files:**
- Create: `backend/internal/application/brief/brief_service.go`
- Create: `backend/internal/application/brief/brief_service_test.go`

**Interfaces:**
- Consumes: `domain/brief.BriefRepository`, `domain/content.ArticleRepository`, `domain/content.ProjectRepository`, `domain/llm.LLMPort` (via `domain/brief.BriefGenerator` adapter)
- Produces: `*BriefService` with methods `GenerateDaily`, `Regenerate`, `GetToday`, `GetByDate`, `List`

- [x] **Step 1: Write the test first**

`backend/internal/application/brief/brief_service_test.go`:
```go
package brief

import (
	"context"
	"errors"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
)

// --- Mocks ---

type mockBriefRepo struct {
	briefs map[string]*domainBrief.Brief
}

func newMockBriefRepo() *mockBriefRepo {
	return &mockBriefRepo{briefs: make(map[string]*domainBrief.Brief)}
}
func (m *mockBriefRepo) FindByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	b, ok := m.briefs[date]
	if !ok {
		return nil, nil
	}
	return b, nil
}
func (m *mockBriefRepo) FindToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return m.FindByDate(ctx, today)
}
func (m *mockBriefRepo) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	return nil, 0, nil
}
func (m *mockBriefRepo) Upsert(ctx context.Context, b *domainBrief.Brief) error {
	m.briefs[b.Date] = b
	return nil
}
func (m *mockBriefRepo) UpdateStatus(ctx context.Context, b *domainBrief.Brief) error {
	if _, ok := m.briefs[b.Date]; ok {
		m.briefs[b.Date] = b
	}
	return nil
}

type mockArticleRepo struct{}

func (m *mockArticleRepo) ListByDate(ctx context.Context, source, date string, limit int) ([]*domainContent.Article, error) {
	return []*domainContent.Article{
		{Title: "Test Article", Summary: "Summary text", Source: source},
	}, nil
}
func (m *mockArticleRepo) FindByID(ctx context.Context, id int64) (*domainContent.Article, error) { return nil, nil }
func (m *mockArticleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) { return nil, 0, nil }
func (m *mockArticleRepo) BatchUpsert(ctx context.Context, articles []*domainContent.Article) error { return nil }
func (m *mockArticleRepo) IsEmpty(ctx context.Context) (bool, error) { return true, nil }
func (m *mockArticleRepo) CountAll(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockArticleRepo) CountPublishedToday(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error { return nil }

type mockProjectRepo struct{}

func (m *mockProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	return []*domainContent.Project{
		{Name: "test/project", StarsToday: 100},
	}, nil
}
func (m *mockProjectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) { return nil, nil }
func (m *mockProjectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) { return nil, 0, nil }
func (m *mockProjectRepo) ListLanguages(ctx context.Context) ([]string, error) { return nil, nil }
func (m *mockProjectRepo) BatchUpsert(ctx context.Context, projects []*domainContent.Project) error { return nil }
func (m *mockProjectRepo) IsEmpty(ctx context.Context) (bool, error) { return true, nil }
func (m *mockProjectRepo) CountAll(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockProjectRepo) CountCollectedToday(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error { return nil }

type mockLLM struct {
	content string
	err     error
	delay   time.Duration
}

func (m *mockLLM) Generate(ctx context.Context, prompt string) (string, string, error) {
	if m.delay > 0 {
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-time.After(m.delay):
		}
	}
	if m.err != nil {
		return "", "", m.err
	}
	return m.content, "mock-model", nil
}

// --- Tests ---

func TestGenerateDaily_Success(t *testing.T) {
	svc := NewBriefService(&mockArticleRepo{}, &mockProjectRepo{}, newMockBriefRepo(), &mockLLM{content: "# Test Brief\n\nContent"})
	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("GenerateDaily failed: %v", err)
	}
}

func TestGenerateDaily_ConcurrentLock(t *testing.T) {
	svc := NewBriefService(&mockArticleRepo{}, &mockProjectRepo{}, newMockBriefRepo(),
		&mockLLM{content: "test", delay: 200 * time.Millisecond})
	ctx := context.Background()
	date := "2026-07-25"

	// First call holds the lock for 200ms; second call should fail immediately
	go func() {
		_, _ = svc.GenerateDaily(ctx, date, false)
	}()
	time.Sleep(50 * time.Millisecond) // give first call time to acquire lock

	_, err := svc.GenerateDaily(ctx, date, false)
	if !errors.Is(err, domainBrief.ErrBriefInProgress) {
		t.Errorf("expected ErrBriefInProgress, got %v", err)
	}
}

func TestGenerateDaily_LLMFailure(t *testing.T) {
	svc := NewBriefService(&mockArticleRepo{}, &mockProjectRepo{}, newMockBriefRepo(), &mockLLM{err: errors.New("llm error")})
	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err == nil {
		t.Fatal("expected error from LLM failure")
	}
}

func TestGetToday_Success(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "# Hello"}
	svc := NewBriefService(&mockArticleRepo{}, &mockProjectRepo{}, repo, &mockLLM{content: "test"})
	brief, err := svc.GetToday(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("GetToday failed: %v", err)
	}
	if brief == nil || brief.Content != "# Hello" {
		t.Errorf("unexpected brief: %+v", brief)
	}
}
```

- [x] **Step 2: Run test to verify it fails**

```bash
cd backend && go test ./internal/application/brief/ -v
```
Expected: FAIL (package doesn't exist yet)

- [x] **Step 3: Write `BriefService` implementation**

`backend/internal/application/brief/brief_service.go`:
```go
package brief

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

const (
	maxRetries  = 3
	orphanLimit = 10 * time.Minute
)

// BriefService 简报应用服务
type BriefService struct {
	articleRepo domainContent.ArticleRepository
	projectRepo domainContent.ProjectRepository
	briefRepo   domainBrief.BriefRepository
	generator   domainBrief.BriefGenerator
	generating  int32
}

func NewBriefService(
	articleRepo domainContent.ArticleRepository,
	projectRepo domainContent.ProjectRepository,
	briefRepo domainBrief.BriefRepository,
	generator domainBrief.BriefGenerator,
) *BriefService {
	return &BriefService{
		articleRepo: articleRepo,
		projectRepo: projectRepo,
		briefRepo:   briefRepo,
		generator:   generator,
	}
}

// GenerateDaily 生成指定日期的简报
// isManual: true=手动重生成, false=定时任务
func (s *BriefService) GenerateDaily(ctx context.Context, date string, isManual bool) (*domainBrief.Brief, error) {
	if !atomic.CompareAndSwapInt32(&s.generating, 0, 1) {
		return nil, domainBrief.ErrBriefInProgress
	}
	defer atomic.StoreInt32(&s.generating, 0)
	return s.runGeneration(ctx, date, isManual)
}

// runGeneration 核心生成逻辑（已持有锁），被 GenerateDaily 和 Regenerate 复用
func (s *BriefService) runGeneration(ctx context.Context, date string, isManual bool) (*domainBrief.Brief, error) {
	// 定时任务跳过检查（手动重生成忽略此检查，无条件覆盖）
	if !isManual {
		existing, err := s.briefRepo.FindByDate(ctx, date)
		if err != nil {
			return nil, fmt.Errorf("检查简报状态失败: %w", err)
		}
		if existing != nil {
			switch existing.Status {
			case domainBrief.BriefStatusSucceeded:
				return existing, nil // 已成功，跳过
			case domainBrief.BriefStatusGenerating:
				if time.Since(existing.UpdatedAt) <= orphanLimit {
					return nil, domainBrief.ErrBriefInProgress // 正在生成
				}
				// >10min 视为孤儿，允许覆盖
			case domainBrief.BriefStatusFailed:
				// 允许覆盖重试
			}
		}
	}

	// 读取 4 类 top 10
	var articles []*domainContent.Article
	for _, source := range []string{"newsapi", "hackernews", "arxiv"} {
		items, err := s.articleRepo.ListByDate(ctx, source, date, 10)
		if err != nil {
			log.Printf("[brief] 读取文章失败 source=%s: %v", source, err)
			continue
		}
		articles = append(articles, items...)
	}

	projects, err := s.projectRepo.ListByDate(ctx, date, 10)
	if err != nil {
		log.Printf("[brief] 读取项目失败: %v", err)
		projects = nil
	}

	// 检查是否全空
	if len(articles) == 0 && len(projects) == 0 {
		return nil, domainBrief.ErrNoDataForDate
	}

	// 构建 prompt
	prompt := buildPrompt(articles, projects)

	// 写入 generating 状态
	brief := &domainBrief.Brief{
		Date:   date,
		Status: domainBrief.BriefStatusGenerating,
	}
	if err := s.briefRepo.Upsert(ctx, brief); err != nil {
		return nil, fmt.Errorf("写入简报初始状态失败: %w", err)
	}

	// 调用 LLM，重试 3 次
	var content, provider string
	var lastErr error
	retryDelays := []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		content, provider, lastErr = s.generator.Generate(ctx, prompt)
		if lastErr == nil {
			break
		}
		log.Printf("[brief] LLM 调用失败 attempt=%d/%d: %v", attempt+1, maxRetries+1, lastErr)
		if attempt < maxRetries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryDelays[attempt]):
			}
		}
	}

	now := time.Now()
	if lastErr == nil {
		brief.Status = domainBrief.BriefStatusSucceeded
		brief.Content = content
		brief.LLMProvider = provider
		brief.GeneratedAt = &now
	} else {
		brief.Status = domainBrief.BriefStatusFailed
		brief.ErrorMessage = lastErr.Error()
		brief.GeneratedAt = &now
	}

	if err := s.briefRepo.UpdateStatus(ctx, brief); err != nil {
		return nil, fmt.Errorf("更新简报状态失败: %w", err)
	}

	return brief, nil
}

// Regenerate 手动重生成简报（异步）
// 返回当前状态，后台 goroutine 执行实际生成
func (s *BriefService) Regenerate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	existing, err := s.briefRepo.FindByDate(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("查询简报失败: %w", err)
	}
	if existing != nil && existing.Status == domainBrief.BriefStatusGenerating {
		if time.Since(existing.UpdatedAt) <= orphanLimit {
			return nil, domainBrief.ErrBriefInProgress
		}
	}

	if !atomic.CompareAndSwapInt32(&s.generating, 0, 1) {
		return nil, domainBrief.ErrBriefInProgress
	}

	go func() {
		defer atomic.StoreInt32(&s.generating, 0)
		if _, err := s.runGeneration(context.Background(), date, true); err != nil {
			log.Printf("[brief] regenerate failed date=%s: %v", date, err)
		}
	}()

	return &domainBrief.Brief{Date: date, Status: domainBrief.BriefStatusGenerating}, nil
}

// GetToday 获取当天简报
func (s *BriefService) GetToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return s.briefRepo.FindToday(ctx, today)
}

// GetByDate 获取指定日期简报
func (s *BriefService) GetByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	return s.briefRepo.FindByDate(ctx, date)
}

// List 获取简报历史列表
func (s *BriefService) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	return s.briefRepo.List(ctx, page, pageSize)
}

// buildPrompt 构建 LLM prompt
func buildPrompt(articles []*domainContent.Article, projects []*domainContent.Project) string {
	var b strings.Builder
	b.WriteString("请根据以下今日收集的 AI 相关内容，生成一份中文分类简报。\n")
	b.WriteString("要求：按类别分类，语言为中文，总字数 500-800 字。\n")
	b.WriteString("简报开头点明\"今日精选\"，结尾建议补充\"以上为今日精选\"。\n\n")

	// 按类别分组
	categories := map[string][]*domainContent.Article{
		"行业动态": {},
		"社区热议": {},
		"论文速递": {},
	}
	for _, a := range articles {
		switch a.Source {
		case "newsapi":
			categories["行业动态"] = append(categories["行业动态"], a)
		case "hackernews":
			categories["社区热议"] = append(categories["社区热议"], a)
		case "arxiv":
			categories["论文速递"] = append(categories["论文速递"], a)
		}
	}

	for cat, items := range categories {
		if len(items) == 0 {
			continue
		}
		b.WriteString(fmt.Sprintf("## %s\n", cat))
		for _, item := range items {
			summary := item.Summary
			if len([]rune(summary)) > 150 {
				summary = string([]rune(summary)[:150]) + "..."
			}
			b.WriteString(fmt.Sprintf("- %s: %s\n", item.Title, summary))
		}
		b.WriteString("\n")
	}

	if len(projects) > 0 {
		b.WriteString("## 项目亮点\n")
		for _, p := range projects {
			desc := p.Description
			if len([]rune(desc)) > 150 {
				desc = string([]rune(desc)[:150]) + "..."
			}
			b.WriteString(fmt.Sprintf("- %s (⭐%d, 今日+%d): %s\n", p.Name, p.Stars, p.StarsToday, desc))
		}
		b.WriteString("\n")
	}

	b.WriteString("请输出纯净的 Markdown 格式，每类用 ## 标题分隔。")
	return b.String()
}
```

- [x] **Step 4: Run tests to verify they pass**

```bash
cd backend && go test ./internal/application/brief/ -v
```
Expected: ALL PASS

- [x] **Step 5: Commit**

```bash
git add backend/internal/application/brief/
git commit -m "feat(brief): add BriefService with generate/regenerate/list/get"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 7: Cron dual-job scheduler

**Files:**
- Modify: `backend/internal/infrastructure/cron/scheduler.go`

**Interfaces:**
- Consumes: `shared.Config` fields (`CollectCronSpec`, `BriefCronSpec`), `*BriefService`
- Produces: refactored `Scheduler` supporting two jobs

- [x] **Step 1: Refactor `Scheduler` to support dual jobs**

`backend/internal/infrastructure/cron/scheduler.go`:
```go
package cron

import (
	"context"
	"log"
	"sync"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	"github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务适配器
type Scheduler struct {
	collectSvc  *collection.CollectService
	briefSvc    *appBrief.BriefService
	cron        *cron.Cron
	collectSpec string
	briefSpec   string
	mu          sync.Mutex
	running     bool
}

func NewScheduler(collectSvc *collection.CollectService, briefSvc *appBrief.BriefService) *Scheduler {
	return &Scheduler{
		collectSvc: collectSvc,
		briefSvc:   briefSvc,
		cron:       cron.New(cron.WithSeconds()),
	}
}

// Start 启动定时任务
func (s *Scheduler) Start(collectSpec, briefSpec string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.collectSpec = collectSpec
	s.briefSpec = briefSpec

	// 采集 job
	collectSixField := "0 " + collectSpec
	if _, err := s.cron.AddFunc(collectSixField, func() {
		log.Printf("[cron] 触发定时采集")
		_, err := s.collectSvc.TriggerCollection(context.Background(), "scheduled")
		if err != nil {
			log.Printf("[cron] 定时采集触发失败: %v", err)
		}
	}); err != nil {
		return err
	}

	// 简报 job（如果 briefSvc 不为空）
	if s.briefSvc != nil && briefSpec != "" {
		briefSixField := "0 " + briefSpec
		if _, err := s.cron.AddFunc(briefSixField, func() {
			today := time.Now().Format("2006-01-02")
			log.Printf("[cron] 触发定时简报生成 date=%s", today)
			if _, err := s.briefSvc.GenerateDaily(context.Background(), today, false); err != nil {
				log.Printf("[cron] 定时简报生成失败: %v", err)
			}
		}); err != nil {
			return err
		}
	}

	s.cron.Start()
	s.running = true
	log.Printf("[cron] 定时任务已启动, collect=%s, brief=%s", collectSpec, briefSpec)
	return nil
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
	log.Printf("[cron] 定时任务已停止")
}

func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}
```

- [x] **Step 2: Build to verify compilation**

```bash
cd backend && go build ./...
```
Expected: PASS

- [x] **Step 3: Commit**

```bash
git add backend/internal/infrastructure/cron/scheduler.go
git commit -m "refactor(cron): support dual cron jobs for collect and brief"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 8: HTTP handler + routes + health status

**Files:**
- Create: `backend/internal/interfaces/http/handler/brief.go`
- Modify: `backend/internal/interfaces/http/router.go`
- Modify: `backend/internal/interfaces/http/handler/health.go`
- Modify: `backend/internal/shared/errors.go`

**Interfaces:**
- Consumes: `*BriefService`
- Produces: `*BriefHandler`, routes registered in Gin

- [x] **Step 1: Add `CodeBriefInProgress` to errors.go**

```go
const (
	// ... existing codes ...
	CodeBriefInProgress = 2001 // same as collection, already defined
)
```

- [x] **Step 2: Create `BriefHandler`**

`backend/internal/interfaces/http/handler/brief.go`:
```go
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

type BriefHandler struct {
	svc     *appBrief.BriefService
	enabled bool
}

func NewBriefHandler(svc *appBrief.BriefService) *BriefHandler {
	return &BriefHandler{
		svc:     svc,
		enabled: svc != nil,
	}
}

func (h *BriefHandler) IsEnabled() bool { return h.enabled }

// GetToday GET /api/v1/briefs/today
func (h *BriefHandler) GetToday(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": false}))
		return
	}
	today := time.Now().Format("2006-01-02")
	brief, err := h.svc.GetToday(c.Request.Context(), today)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报失败"))
		return
	}
	if brief == nil {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": true}))
		return
	}
	c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": brief, "enabled": true}))
}

// GetBrief GET /api/v1/briefs?date=YYYY-MM-DD 或 ?page=&page_size=
// 当 date 提供时返回指定日期简报；否则返回分页列表
func (h *BriefHandler) GetBrief(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": false}))
		return
	}
	if date := c.Query("date"); date != "" {
		brief, err := h.svc.GetByDate(c.Request.Context(), date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报失败"))
			return
		}
		if brief == nil {
			c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": nil, "enabled": true}))
			return
		}
		c.JSON(http.StatusOK, shared.NewSuccess(gin.H{"data": brief, "enabled": true}))
		return
	}
	h.listBriefs(c)
}

// listBriefs 内部辅助，分页列表
func (h *BriefHandler) listBriefs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	briefs, total, err := h.svc.List(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeDBError, "查询简报列表失败"))
		return
	}

	items := make([]interface{}, len(briefs))
	for i, b := range briefs {
		items[i] = b
	}
	c.JSON(http.StatusOK, shared.NewPaginated(items, total, page, pageSize))
}

// List GET /api/v1/briefs 分页列表（向后兼容）
func (h *BriefHandler) List(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewPaginated([]interface{}{}, 0, 1, 20))
		return
	}
	h.listBriefs(c)
}

// Regenerate POST /api/v1/briefs/regenerate?date=YYYY-MM-DD
func (h *BriefHandler) Regenerate(c *gin.Context) {
	if !h.enabled {
		c.JSON(http.StatusOK, shared.NewError(shared.CodeInternalError, "简报功能未启用"))
		return
	}
	date := c.Query("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	brief, err := h.svc.Regenerate(c.Request.Context(), date)
	if err != nil {
		if errors.Is(err, domainBrief.ErrBriefInProgress) {
			c.JSON(http.StatusConflict, shared.NewError(shared.CodeBriefInProgress, "简报正在生成中"))
			return
		}
		c.JSON(http.StatusInternalServerError, shared.NewError(shared.CodeInternalError, "重生成简报失败"))
		return
	}

	c.JSON(http.StatusAccepted, shared.NewSuccess(gin.H{"date": brief.Date, "status": brief.Status}))
}
```

- [x] **Step 3: Update router to register brief routes**

In `backend/internal/interfaces/http/router.go`, add `brief *handler.BriefHandler` field to `Router` struct, update `NewRouter` signature, and add routes:

```go
type Router struct {
	article *handler.ArticleHandler
	project *handler.ProjectHandler
	collect *handler.CollectHandler
	health  *handler.HealthHandler
	brief   *handler.BriefHandler
}

func NewRouter(
	article *handler.ArticleHandler,
	project *handler.ProjectHandler,
	collect *handler.CollectHandler,
	health *handler.HealthHandler,
	brief *handler.BriefHandler,
) *Router {
	return &Router{
		article: article,
		project: project,
		collect: collect,
		health:  health,
		brief:   brief,
	}
}
```

In `Setup()`, add after the stats route:
```go
// 简报接口
briefs := v1.Group("/briefs")
{
	briefs.GET("/today", r.brief.GetToday)
	briefs.GET("", r.brief.GetBrief) // ?date= 单条 OR ?page=&page_size= 列表
}

// 管理接口（需鉴权）
admin := v1.Group("")
admin.Use(middleware.AdminAuth())
{
	admin.POST("/collect", r.collect.TriggerCollection)
	admin.POST("/briefs/regenerate", r.brief.Regenerate)
}
```

- [x] **Step 4: Update health handler to expose brief status**

In `backend/internal/interfaces/http/handler/health.go`, modify `Ready` to accept a `enabled bool` parameter, or add optional field:

Store `briefEnabled` in a struct field instead. Add to HealthHandler:
```go
type HealthHandler struct {
	db           *gorm.DB
	briefEnabled bool
}

func NewHealthHandler(db *gorm.DB, briefEnabled bool) *HealthHandler {
	return &HealthHandler{db: db, briefEnabled: briefEnabled}
}
```

In `Ready` response, add:
```go
c.JSON(http.StatusOK, gin.H{
	"status":   "ok",
	"database": "connected",
	"brief":    map[string]bool{"enabled": h.briefEnabled},
})
```

- [x] **Step 5: Compile to verify**

```bash
cd backend && go build ./...
```
Expected: PASS

- [x] **Step 6: Commit**

```bash
git add backend/internal/interfaces/http/handler/brief.go backend/internal/interfaces/http/router.go backend/internal/interfaces/http/handler/health.go backend/internal/shared/errors.go
git commit -m "feat(api): add brief HTTP handlers and routes"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 9: Bootstrap — DI assembly

**Files:**
- Modify: `backend/internal/bootstrap/app.go`

**Interfaces:**
- Consumes: all previously built components

- [x] **Step 1: Update `app.go` to wire new dependencies**

```go
package bootstrap

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	appCollection "github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainLLM "github.com/Whynot-me/ai-tools/backend/internal/domain/llm"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/arxiv"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/githubtrending"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/hackernews"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/collector/newsapi"
	cronpkg "github.com/Whynot-me/ai-tools/backend/internal/infrastructure/cron"
	infraLLM "github.com/Whynot-me/ai-tools/backend/internal/infrastructure/llm"
	"github.com/Whynot-me/ai-tools/backend/internal/infrastructure/persistence/postgres"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	httppkg "github.com/Whynot-me/ai-tools/backend/internal/interfaces/http"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"gorm.io/gorm"
)

type App struct {
	DB        *gorm.DB
	Cfg       *shared.Config
	Engine    *gin.Engine
	Scheduler *cronpkg.Scheduler
}

func Initialize(cfg *shared.Config) (*App, error) {
	// 1. 数据库连接
	db, err := postgres.NewDB(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	// 2. 自动迁移
	if err := postgres.AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 3. 仓储层
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return nil, fmt.Errorf("加载时区失败: %w", err)
	}
	articleRepo := postgres.NewArticleRepo(db, loc)
	projectRepo := postgres.NewProjectRepo(db, loc)
	runRepo := postgres.NewRunRepo(db)
	briefRepo := postgres.NewBriefRepo(db)
	txMgr := postgres.NewTransactionManager(db)

	// 4. 采集器
	var articleCollectors []domainCollection.ArticleCollector
	var projectCollectors []domainCollection.ProjectCollector
	var disabledSrcs []string

	articleCollectors = append(articleCollectors, arxiv.New(cfg))
	if cfg.NewsAPIKey != "" {
		articleCollectors = append(articleCollectors, newsapi.New(cfg))
	} else {
		disabledSrcs = append(disabledSrcs, "newsapi")
	}
	articleCollectors = append(articleCollectors, hackernews.New(cfg))
	projectCollectors = append(projectCollectors, githubtrending.New(cfg))

	// 5. 应用服务
	articleSvc := appContent.NewArticleService(articleRepo)
	projectSvc := appContent.NewProjectService(projectRepo)
	collectSvc := appCollection.NewCollectService(
		articleCollectors, projectCollectors, articleRepo, projectRepo, runRepo, txMgr, disabledSrcs, cfg.DataRetentionDays,
	)

	// 6. LLM + Brief (可选)
	var briefSvc *appBrief.BriefService
	var briefGenerator domainBrief.BriefGenerator
	briefEnabled := cfg.LLMAPIKey != ""

	if briefEnabled {
		llmClient := infraLLM.NewOpenAIClient(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMTimeout)
		// LLM adapter: wraps LLMPort into BriefGenerator
		briefGenerator = &llmBriefGenerator{client: llmClient, model: cfg.LLMModel}
		briefSvc = appBrief.NewBriefService(articleRepo, projectRepo, briefRepo, briefGenerator)
	} else {
		log.Println("[bootstrap] LLM_API_KEY 未配置，简报功能禁用")
	}

	// 7. HTTP 处理器
	articleHandler := handler.NewArticleHandler(articleSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	collectHandler := handler.NewCollectHandler(collectSvc)
	healthHandler := handler.NewHealthHandler(db, briefEnabled)
	briefHandler := handler.NewBriefHandler(briefSvc)

	// 8. 路由
	router := httppkg.NewRouter(articleHandler, projectHandler, collectHandler, healthHandler, briefHandler)
	engine := router.Setup()

	// 9. 定时任务
	scheduler := cronpkg.NewScheduler(collectSvc, briefSvc)
	briefSpec := ""
	if briefEnabled {
		briefSpec = cfg.BriefCronSpec
	}
	if err := scheduler.Start(cfg.CollectCronSpec, briefSpec); err != nil {
		return nil, fmt.Errorf("启动定时任务失败: %w", err)
	}

	log.Printf("[bootstrap] 应用初始化完成, listen=%s, collect_cron=%s, brief_cron=%s, brief_enabled=%v",
		cfg.ListenAddr, cfg.CollectCronSpec, briefSpec, briefEnabled)
	return &App{
		DB:        db,
		Cfg:       cfg,
		Engine:    engine,
		Scheduler: scheduler,
	}, nil
}

// llmBriefGenerator adapts LLMPort into BriefGenerator
type llmBriefGenerator struct {
	client domainLLM.LLMPort
	model  string
}

func (g *llmBriefGenerator) Generate(ctx context.Context, prompt string) (string, string, error) {
	resp, err := g.client.Chat(ctx, &domainLLM.LLMRequest{
		Model:       g.model,
		Messages:    []domainLLM.Message{{Role: domainLLM.RoleUser, Content: prompt}},
		Temperature: 0.7,
		MaxTokens:   2048,
	})
	if err != nil {
		return "", "", err
	}
	return resp.Content, resp.Provider, nil
}
```

- [x] **Step 2: Build to verify**

```bash
cd backend && go build ./...
```
Expected: PASS

- [x] **Step 3: Commit**

```bash
git add backend/internal/bootstrap/app.go
git commit -m "feat(bootstrap): wire LLM, BriefService, and second cron job"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 10: Frontend — types + composables + mock data

**Files:**
- Modify: `frontend/types/index.ts`
- Create: `frontend/composables/useBrief.ts`
- Modify: `frontend/composables/useApi.ts`
- Modify: `frontend/composables/useMockData.ts`

**Interfaces:**
- Produces: `Brief` type, `useBrief` composable, brief mock data

- [x] **Step 1: Add `Brief` type to `types/index.ts`**

```typescript
export interface Brief {
  id: number
  date: string
  content: string
  status: 'generating' | 'succeeded' | 'failed'
  llm_provider?: string
  error_message?: string
  generated_at?: string
  created_at: string
  updated_at: string
}
```

- [x] **Step 2: Add brief mock data to `useMockData.ts`**

```typescript
export const mockBriefs: Brief[] = [
  {
    id: 1,
    date: new Date().toISOString().split('T')[0],
    content: `## 行业动态

- **OpenAI 发布 GPT-5，推理能力大幅提升**: OpenAI 最新一代大语言模型 GPT-5 正式发布，在多项基准测试中取得突破性进展，推理能力较 GPT-4 提升 40%...

## 社区热议

- **AI 自主代理实验平台 AutoGPT 引发热议**: 开发者社区对 AI 自主代理的热度持续升温...

## 论文速递

- **MIT 研究团队开发出新型神经网络架构**: 新架构在 ImageNet 上达到 90.2% 的准确率，同时计算量减少 90%...

## 项目亮点

- **langchain-ai/langchain (⭐50000, 今日+120)**: 构建基于语言模型的应用程序的框架

> 以上为今日精选。今日共 42 条新闻，15 个项目。`,
    status: 'succeeded' as const,
    llm_provider: 'gpt-4o-mini',
    generated_at: new Date().toISOString(),
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  },
  {
    id: 2,
    date: '2026-07-24',
    content: `## 行业动态

- **Google DeepMind 推出 AlphaFold 3**: 能够预测蛋白质与药物分子的相互作用...

> 以上为今日精选。`,
    status: 'succeeded' as const,
    llm_provider: 'gpt-4o-mini',
    generated_at: '2026-07-24T09:35:00Z',
    created_at: '2026-07-24T09:35:00Z',
    updated_at: '2026-07-24T09:35:00Z',
  },
]
```

- [x] **Step 3: Create `useBrief.ts` composable**

```typescript
import type { ApiResponse, Brief } from '~/types'
import { mockBriefs } from './useMockData'

export function useBrief() {
  const config = useRuntimeConfig()
  const useMock = String(config.public.useMock) !== 'false'
  const apiBase = config.public.apiBase

  function delay(ms: number) {
    return new Promise(resolve => setTimeout(resolve, ms))
  }

  async function getBriefToday(): Promise<ApiResponse<{ data: Brief | null; enabled: boolean }>> {
    if (useMock) {
      await delay(200)
      const today = new Date().toISOString().split('T')[0]
      const brief = mockBriefs.find(b => b.date === today) || null
      return { code: 0, message: 'ok', data: { data: brief, enabled: true } }
    }
    const { data } = await useFetch<ApiResponse<{ data: Brief | null; enabled: boolean }>>(`${apiBase}/api/v1/briefs/today`)
    return data.value!
  }

  async function getBriefsByDate(date: string): Promise<ApiResponse<{ data: Brief | null; enabled: boolean }>> {
    if (useMock) {
      await delay(200)
      const brief = mockBriefs.find(b => b.date === date) || null
      return { code: 0, message: 'ok', data: { data: brief, enabled: true } }
    }
    const { data } = await useFetch<ApiResponse<{ data: Brief | null; enabled: boolean }>>(`${apiBase}/api/v1/briefs?date=${date}`)
    return data.value!
  }

  async function getBriefs(params: { page?: number; page_size?: number } = {}): Promise<ApiResponse<{ items: Brief[]; total: number; page: number; page_size: number }>> {
    if (useMock) {
      await delay(300)
      const page = params.page || 1
      const pageSize = params.page_size || 20
      const start = (page - 1) * pageSize
      const items = mockBriefs.slice(start, start + pageSize)
      return { code: 0, message: 'ok', data: { items, total: mockBriefs.length, page, page_size: pageSize } }
    }
    const query = new URLSearchParams()
    if (params.page) query.set('page', String(params.page))
    if (params.page_size) query.set('page_size', String(params.page_size))
    const { data } = await useFetch<ApiResponse<{ items: Brief[]; total: number; page: number; page_size: number }>>(`${apiBase}/api/v1/briefs?${query}`)
    return data.value!
  }

  return { getBriefToday, getBriefsByDate, getBriefs }
}
```

- [x] **Step 4: Import `Brief` type and add compose export**

Update `useApi.ts` to also export `useBrief`:

```typescript
export function useApi() {
  // ...existing code...
  return {
    getNews,
    getNewsDetail,
    getProjects,
    getProjectDetail,
    getLanguages,
    getStats,
  }
}
```

The `useBrief` composable is standalone (not part of `useApi`), so no changes needed to `useApi.ts`.

- [x] **Step 5: Commit**

```bash
git add frontend/types/index.ts frontend/composables/useBrief.ts frontend/composables/useMockData.ts
git commit -m "feat(frontend): add Brief type, useBrief composable, and mock data"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 11: Frontend — BriefCard component + homepage integration

**Files:**
- Create: `frontend/components/BriefCard.vue`
- Modify: `frontend/pages/index.vue`

- [x] **Step 1: Create `BriefCard.vue`**

```vue
<template>
  <div class="mb-8">
    <!-- Loading -->
    <div v-if="pending" class="h-48 animate-pulse rounded-xl bg-gray-100"></div>

    <!-- Error / Disabled -->
    <div v-else-if="error || !briefData" class="rounded-xl border border-gray-200 bg-gray-50 p-4 text-sm text-gray-500">
      <div class="flex items-center gap-2">
        <span class="text-lg">📋</span>
        <span>今日简报暂不可用</span>
      </div>
      <p class="mt-1 text-xs text-gray-400">完整新闻和项目列表如下</p>
    </div>

    <!-- Failed brief -->
    <div v-else-if="briefData.status === 'failed'" class="rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm text-amber-700">
      <div class="flex items-center gap-2">
        <span class="text-lg">📋</span>
        <span class="font-medium">今日简报生成失败</span>
      </div>
      <p class="mt-1 text-xs text-amber-500">正在重试中，完整列表如下</p>
    </div>

    <!-- Generating -->
    <div v-else-if="briefData.status === 'generating'" class="rounded-xl border border-blue-200 bg-blue-50 p-4 text-sm text-blue-700">
      <div class="flex items-center gap-2">
        <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-blue-500 border-t-transparent"></span>
        <span class="font-medium">简报生成中...</span>
      </div>
    </div>

    <!-- Success -->
    <div v-else class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <div class="border-b border-gray-100 bg-gradient-to-r from-primary-50 to-white px-5 py-3">
        <div class="flex items-center justify-between">
          <h3 class="flex items-center gap-2 text-base font-bold text-gray-900">
            <span>📋</span>
            <span>每日简报</span>
            <span class="rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">{{ briefData.date }}</span>
          </h3>
          <NuxtLink to="/briefs" class="text-xs font-medium text-primary-600 hover:text-primary-700">
            历史简报 &raquo;
          </NuxtLink>
        </div>
      </div>
      <div class="prose prose-sm max-w-none px-5 py-4 text-gray-700"
        v-html="renderedContent">
      </div>
      <div class="border-t border-gray-100 bg-gray-50 px-5 py-2 text-xs text-gray-400">
        今日共 {{ stats?.today_news_count ?? 0 }} 条新闻，{{ stats?.today_projects_count ?? 0 }} 个项目。
        <NuxtLink to="/news" class="text-primary-600 hover:text-primary-700">查看完整列表 &raquo;</NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { marked } from 'marked'
import type { Brief, Stats } from '~/types'

const props = defineProps<{
  stats: Stats | null
}>()

const { getBriefToday } = useBrief()
const { data: briefResponse, pending, error } = await useAsyncData('brief-today', () => getBriefToday().then(r => r.data))

const briefData = computed<Brief | null>(() => briefResponse.value?.data ?? null)

const renderedContent = computed(() => {
  if (!briefData.value?.content) return ''
  return marked(briefData.value.content, { breaks: true })
})
</script>
```

- [x] **Step 2: Add BriefCard to `index.vue`**

In `pages/index.vue`, add `<BriefCard :stats="stats ?? null" />` at the top of the template, before the stats section:

```vue
<template>
  <div class="mx-auto max-w-7xl px-4 py-8">
    <!-- Daily Brief -->
    <BriefCard :stats="stats ?? null" />

    <!-- Stats -->
    <div v-if="pending" class="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      ...
```

- [x] **Step 3: Install `marked` dependency**

```bash
cd frontend && pnpm add marked
```

- [x] **Step 4: Commit**

```bash
git add frontend/components/BriefCard.vue frontend/pages/index.vue frontend/package.json frontend/pnpm-lock.yaml
git commit -m "feat(frontend): add BriefCard component on homepage"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 12: Frontend — brief pages (history list + detail)

**Files:**
- Create: `frontend/pages/briefs/index.vue`
- Create: `frontend/pages/briefs/[date].vue`
- Modify: `frontend/components/AppHeader.vue`

- [x] **Step 1: Create `briefs/index.vue` — history list**

```vue
<template>
  <div class="mx-auto max-w-4xl px-4 py-8">
    <h1 class="mb-6 text-2xl font-bold text-gray-900">每日简报</h1>

    <div v-if="pending" class="space-y-4">
      <div v-for="i in 5" :key="i" class="h-20 animate-pulse rounded-xl bg-gray-100"></div>
    </div>

    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
      加载简报列表失败
    </div>

    <div v-else-if="briefs.length === 0" class="rounded-xl border border-gray-200 bg-gray-50 p-8 text-center text-sm text-gray-500">
      暂无简报记录
    </div>

    <div v-else class="space-y-3">
      <NuxtLink
        v-for="brief in briefs"
        :key="brief.id"
        :to="`/briefs/${brief.date}`"
        class="block rounded-xl border border-gray-200 bg-white p-4 transition-shadow hover:shadow-md"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <span class="text-lg">📋</span>
            <span class="font-medium text-gray-900">{{ brief.date }}</span>
            <span
              class="rounded-full px-2 py-0.5 text-xs font-medium"
              :class="statusClass(brief.status)"
            >{{ statusLabel(brief.status) }}</span>
          </div>
          <span class="text-sm text-gray-400">&raquo;</span>
        </div>
        <p v-if="brief.content" class="mt-2 line-clamp-2 text-sm text-gray-500">
          {{ stripMarkdown(brief.content).slice(0, 120) }}...
        </p>
        <p v-else-if="brief.status === 'generating'" class="mt-2 text-sm text-blue-500">生成中...</p>
        <p v-else-if="brief.status === 'failed'" class="mt-2 text-sm text-red-400">生成失败</p>
      </NuxtLink>

      <UiPagination v-if="total > pageSize" :page="page" :page-size="pageSize" :total="total" @change="onPageChange" />
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Brief } from '~/types'

const { getBriefs } = useBrief()
const page = ref(1)
const pageSize = 20

const { data: response, pending, error } = await useAsyncData('briefs-list', () => getBriefs({ page: page.value, page_size: pageSize }).then(r => r.data))
const briefs = computed<Brief[]>(() => response.value?.items ?? [])
const total = computed(() => response.value?.total ?? 0)

function onPageChange(newPage: number) {
  page.value = newPage
  refresh()
}

function statusClass(status: string) {
  switch (status) {
    case 'succeeded': return 'bg-green-100 text-green-700'
    case 'generating': return 'bg-blue-100 text-blue-700'
    case 'failed': return 'bg-red-100 text-red-700'
    default: return 'bg-gray-100 text-gray-700'
  }
}

function statusLabel(status: string) {
  switch (status) {
    case 'succeeded': return '已生成'
    case 'generating': return '生成中'
    case 'failed': return '失败'
    default: return status
  }
}

function stripMarkdown(md: string): string {
  return md.replace(/[#*>`\[\]]/g, '').replace(/\n+/g, ' ').trim()
}
</script>
```

- [x] **Step 2: Create `briefs/[date].vue` — detail page**

```vue
<template>
  <div class="mx-auto max-w-4xl px-4 py-8">
    <div class="mb-4 flex items-center gap-2 text-sm text-gray-500">
      <NuxtLink to="/briefs" class="text-primary-600 hover:text-primary-700">每日简报</NuxtLink>
      <span>/</span>
      <span>{{ date }}</span>
    </div>

    <div v-if="pending" class="h-64 animate-pulse rounded-xl bg-gray-100"></div>

    <div v-else-if="error || !briefData" class="rounded-xl border border-gray-200 bg-gray-50 p-8 text-center text-sm text-gray-500">
      该日期暂无简报
    </div>

    <div v-else>
      <div class="mb-4 flex items-center justify-between">
        <h1 class="text-2xl font-bold text-gray-900">
          简报 · {{ briefData.date }}
        </h1>
        <span
          class="rounded-full px-3 py-1 text-sm font-medium"
          :class="briefData.status === 'succeeded' ? 'bg-green-100 text-green-700' : briefData.status === 'generating' ? 'bg-blue-100 text-blue-700' : 'bg-red-100 text-red-700'"
        >
          {{ briefData.status === 'succeeded' ? '已生成' : briefData.status === 'generating' ? '生成中' : '生成失败' }}
        </span>
      </div>

      <div v-if="briefData.status === 'generating'" class="rounded-xl border border-blue-200 bg-blue-50 p-4 text-sm text-blue-700">
        简报正在生成中，请稍后刷新查看...
      </div>

      <div v-else-if="briefData.status === 'failed'" class="mb-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
        简报生成失败: {{ briefData.error_message || '未知错误' }}
      </div>

      <div v-else class="prose prose-sm max-w-none rounded-xl border border-gray-200 bg-white p-6"
        v-html="renderedContent">
      </div>

      <p v-if="briefData.generated_at" class="mt-4 text-xs text-gray-400">
        生成时间: {{ new Date(briefData.generated_at).toLocaleString('zh-CN') }}
        · 模型: {{ briefData.llm_provider }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { marked } from 'marked'
import type { Brief } from '~/types'

const route = useRoute()
const date = computed(() => (route.params.date as string) || '')

const { getBriefsByDate } = useBrief()
const { data: response, pending, error } = await useAsyncData('brief-detail', () => getBriefsByDate(date.value).then(r => r.data))
const briefData = computed<Brief | null>(() => response.value?.data ?? null)

const renderedContent = computed(() => {
  if (!briefData.value?.content) return ''
  return marked(briefData.value.content, { breaks: true })
})
</script>
```

- [x] **Step 3: Add "每日简报" to AppHeader navigation**

In `frontend/components/AppHeader.vue`, add to `navItems`:
```typescript
const navItems = [
  { path: '/', label: '首页' },
  { path: '/briefs', label: '每日简报' },
  { path: '/news', label: '新闻' },
  { path: '/projects', label: '项目' },
]
```

- [x] **Step 4: Build frontend to verify**

```bash
cd frontend && npx nuxi build 2>&1 | tail -20
```
Expected: no errors

- [x] **Step 5: Commit**

```bash
git add frontend/pages/briefs/ frontend/components/AppHeader.vue
git commit -m "feat(frontend): add brief list and detail pages, update nav"
```

archived-with: 2026-07-26-add-daily-brief
---

### Task 13: Integration verification

**Files:**
- No new files — run verification commands

- [x] **Step 1: Run Go vet and build**

```bash
cd backend && go vet ./... && go build ./...
```
Expected: PASS (exit 0)

- [x] **Step 2: Run all Go unit tests**

```bash
cd backend && go test ./... -v 2>&1 | tail -30
```
Expected: ALL PASS

- [x] **Step 3: Verify frontend builds**

```bash
cd frontend && npx nuxi build 2>&1 | tail -20
```
Expected: Build succeeds

- [x] **Step 4: Review all changes for completeness**

```bash
git status --short
```
Expected: all planned files modified/created, no unexpected changes

- [x] **Step 5: Create final commit if any fixups were needed**

```bash
git add -A
git commit -m "chore: final integration fixes"
```

archived-with: 2026-07-26-add-daily-brief
---

## Self-Review Checklist

**1. Spec coverage:**
- D1 (domain/brief bounded context): Task 1
- D2 (domain/llm LLMPort): Task 1
- D3 (independent cron, 9:30 default): Task 7 (default set in Task 2 config)
- D4 (TIMEZONE config + range query): Tasks 2, 5
- D5 (4 categories × top 10): Task 6 (`buildPrompt` + `runGeneration` slice selection)
- D6 (ListByDate on repos): Task 1 (interface) + Task 5 (impl)
- D7 (Markdown content): Tasks 11, 12 (frontend render)
- D8 (LLM prompt contract): Task 6 (`buildPrompt`)
- D9 (OpenAI-compatible HTTP): Task 3
- D10 (generation flow with atomic lock): Task 6 (`runGeneration` core + `GenerateDaily`/`Regenerate` wrappers)
- D11 (3-state failure, no degradation): Task 6 (no fallback path, just mark failed)
- D12 (bootstrap + LLM unconfigured): Task 9
- D13 (HTTP endpoints): Task 8 (with `GetBrief` dispatcher on date param)
- D14 (briefs table): Task 4
- D15 (frontend display): Tasks 10, 11, 12

**2. Placeholder scan:**
- No "TBD", "TODO", "implement later"
- All Go code shown in full with imports and bodies
- All Vue components show full `<template>` + `<script setup>`
- No "Add appropriate error handling" — error paths explicitly implemented
- No empty test descriptions — each test has actual assertions

**3. Type consistency:**
- `domain/brief.BriefRepository` interface methods (FindByDate, FindToday, List, Upsert, UpdateStatus) match `briefRepo` implementation and mocks
- `domain/llm.LLMPort.Chat(ctx, *LLMRequest) (*LLMResponse, error)` matches `OpenAIClient.Chat` and the `llmBriefGenerator` adapter
- `ArticleRepository.ListByDate(ctx, source, date, limit)` matches `articleRepo.ListByDate` and `mockArticleRepo.ListByDate`
- `ProjectRepository.ListByDate(ctx, date, limit)` matches `projectRepo.ListByDate` and `mockProjectRepo.ListByDate`
- `BriefService.GenerateDaily` and `Regenerate` share `runGeneration` (no double-lock bug)
- `BriefHandler` constructor accepts nil `*BriefService` (disabled mode)
- `Scheduler.Start(collectSpec, briefSpec)` signature change propagated to bootstrap only

**4. Identified and fixed during review:**
- Double-lock bug: `Regenerate` previously called `GenerateDaily` which re-acquires the lock → refactored to share `runGeneration` private method
- `/briefs` route dispatch: `date` and pagination collided → added `GetBrief` dispatcher handler that branches on `date` query param

archived-with: 2026-07-26-add-daily-brief
---

## Execution Handoff

**Plan complete and saved to `docs/superpowers/plans/2026-07-25-add-daily-brief.md`. Two execution options:**

**1. Subagent-Driven (recommended)** — Dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** — Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
