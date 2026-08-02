package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appCollection "github.com/Whynot-me/ai-tools/backend/internal/application/collection"
	appContent "github.com/Whynot-me/ai-tools/backend/internal/application/content"
	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/handler"
	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ---- 测试替身：实现 domain 仓储接口 ----

type routerMockArticleRepo struct{}

func (m *routerMockArticleRepo) FindByID(ctx context.Context, id int64) (*domainContent.Article, error) {
	return nil, nil
}
func (m *routerMockArticleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) {
	return nil, 0, nil
}
func (m *routerMockArticleRepo) BatchUpsert(ctx context.Context, articles []*domainContent.Article) error {
	return nil
}
func (m *routerMockArticleRepo) IsEmpty(ctx context.Context) (bool, error) {
	return true, nil
}
func (m *routerMockArticleRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockArticleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockArticleRepo) ListByDate(ctx context.Context, source, date string, limit int) ([]*domainContent.Article, error) {
	return nil, nil
}
func (m *routerMockArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockProjectRepo struct{}

func (m *routerMockProjectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	return nil, 0, nil
}
func (m *routerMockProjectRepo) ListLanguages(ctx context.Context) ([]string, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) BatchUpsert(ctx context.Context, projects []*domainContent.Project) error {
	return nil
}
func (m *routerMockProjectRepo) IsEmpty(ctx context.Context) (bool, error) {
	return true, nil
}
func (m *routerMockProjectRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockProjectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *routerMockProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	return nil, nil
}
func (m *routerMockProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockRunRepo struct{}

func (m *routerMockRunRepo) CreateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	return nil
}
func (m *routerMockRunRepo) UpdateRun(ctx context.Context, run *domainCollection.CollectionRun) error {
	return nil
}
func (m *routerMockRunRepo) AddSourceResult(ctx context.Context, result *domainCollection.SourceResult) error {
	return nil
}
func (m *routerMockRunRepo) GetRun(ctx context.Context, runID int64) (*domainCollection.CollectionRun, error) {
	return nil, nil
}
func (m *routerMockRunRepo) GetLatestRun(ctx context.Context) (*domainCollection.CollectionRun, error) {
	return nil, nil
}
func (m *routerMockRunRepo) GetLatestSourceResults(ctx context.Context, runID int64) ([]*domainCollection.SourceResult, error) {
	return nil, nil
}
func (m *routerMockRunRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type routerMockTxMgr struct{}

func (m *routerMockTxMgr) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// newRouterEngine 用 mock 仓储构造完整路由引擎。rateLimit 为待测挂载的中间件。
// 注意：ADMIN_TOKEN 需要在调用前用 t.Setenv 设置，因为 AdminAuth() 在 Setup 时读取环境变量。
func newRouterEngine(rateLimit gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	loc := time.UTC
	articleRepo := &routerMockArticleRepo{}
	projectRepo := &routerMockProjectRepo{}

	articleSvc := appContent.NewArticleService(articleRepo)
	projectSvc := appContent.NewProjectService(projectRepo)
	collectSvc := appCollection.NewCollectService(
		nil, nil, // 无采集器：TriggerCollection 立即完成，不产生真实网络调用
		articleRepo, projectRepo,
		&routerMockRunRepo{}, &routerMockTxMgr{},
		nil, 30, loc,
	)

	articleHandler := handler.NewArticleHandler(articleSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	collectHandler := handler.NewCollectHandler(collectSvc)
	// 零值 gorm.DB：Ready 走 err 分支返回 503；本测试只关心"非 429"
	healthHandler := handler.NewHealthHandler(&gorm.DB{}, false)
	briefHandler := handler.NewBriefHandler(nil, loc) // 简报未启用，GET /briefs 返回 enabled=false 的 200

	r := NewRouter(articleHandler, projectHandler, collectHandler, healthHandler, briefHandler, rateLimit)
	return r.Setup()
}

// TestRouter_PublicEndpoint_RateLimited verifies that a public read-only
// endpoint mounted under the public group is rate-limited when enabled.
func TestRouter_PublicEndpoint_RateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	codes := make([]int, 0, 3)
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/news", nil))
		codes = append(codes, w.Code)
	}
	if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
		t.Fatalf("前 2 个请求应放行, got %v", codes)
	}
	if codes[2] != http.StatusTooManyRequests {
		t.Errorf("第 3 个请求应返回 429, got %d", codes[2])
	}
}

// TestRouter_AdminEndpoint_NotRateLimited verifies POST /api/v1/collect is
// never rate-limited; it is handled by auth + business logic instead.
func TestRouter_AdminEndpoint_NotRateLimited(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "test-token")
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/collect", nil)
		req.Header.Set("Authorization", "Bearer test-token")
		e.ServeHTTP(w, req)
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("管理接口第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}

// TestRouter_AdminRegenerate_NotRateLimited verifies POST /api/v1/briefs/regenerate
// is never rate-limited even with rate limiting enabled and the burst exhausted;
// it sits in the admin group and is handled by auth + business logic instead.
func TestRouter_AdminRegenerate_NotRateLimited(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "test-token")
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/briefs/regenerate", nil)
		req.Header.Set("Authorization", "Bearer test-token")
		e.ServeHTTP(w, req)
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("regenerate 第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}

// TestRouter_Healthz_NotRateLimited verifies /healthz (outside /api/v1) is
// never rate-limited.
func TestRouter_Healthz_NotRateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("/healthz 第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}

// TestRouter_Ready_NotRateLimited verifies /ready (outside /api/v1) is never
// rate-limited. 注意：零值 gorm.DB 使 /ready 返回 503，但测试只断言非 429。
func TestRouter_Ready_NotRateLimited(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	e := newRouterEngine(middleware.RateLimit(cfg))

	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if w.Code == http.StatusTooManyRequests {
			t.Fatalf("/ready 第 %d 次请求不应被限流 (429)", i+1)
		}
	}
}
