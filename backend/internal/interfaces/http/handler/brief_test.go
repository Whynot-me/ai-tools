package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	appBrief "github.com/Whynot-me/ai-tools/backend/internal/application/brief"
	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// Mocks for handler tests
// ---------------------------------------------------------------------------

type mockBriefRepo struct {
	mu     sync.Mutex
	briefs map[string]*domainBrief.Brief
}

func newMockBriefRepo() *mockBriefRepo {
	return &mockBriefRepo{briefs: make(map[string]*domainBrief.Brief)}
}

func (m *mockBriefRepo) FindByDate(_ context.Context, date string) (*domainBrief.Brief, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.briefs[date]
	if !ok {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (m *mockBriefRepo) FindToday(_ context.Context, today string) (*domainBrief.Brief, error) {
	return m.FindByDate(nil, today)
}

func (m *mockBriefRepo) List(_ context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []*domainBrief.Brief
	for _, b := range m.briefs {
		cp := *b
		all = append(all, &cp)
	}
	total := int64(len(all))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	start := (page - 1) * pageSize
	if start >= len(all) {
		return nil, total, nil
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (m *mockBriefRepo) Upsert(_ context.Context, b *domainBrief.Brief) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *b
	m.briefs[b.Date] = &cp
	return nil
}

func (m *mockBriefRepo) UpdateStatus(_ context.Context, b *domainBrief.Brief) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.briefs[b.Date]; ok {
		cp := *b
		m.briefs[b.Date] = &cp
	}
	return nil
}

type mockArticleRepo struct{}

func newMockArticleRepo() *mockArticleRepo { return &mockArticleRepo{} }

func (m *mockArticleRepo) FindByID(_ context.Context, _ int64) (*domainContent.Article, error) {
	return nil, nil
}
func (m *mockArticleRepo) List(_ context.Context, _ int, _ int, _ string) ([]*domainContent.Article, int64, error) {
	return nil, 0, nil
}
func (m *mockArticleRepo) BatchUpsert(_ context.Context, _ []*domainContent.Article) error {
	return nil
}
func (m *mockArticleRepo) IsEmpty(_ context.Context) (bool, error)              { return true, nil }
func (m *mockArticleRepo) CountAll(_ context.Context) (int64, error)            { return 0, nil }
func (m *mockArticleRepo) CountPublishedToday(_ context.Context) (int64, error) { return 0, nil }
func (m *mockArticleRepo) ListByDate(_ context.Context, _, _ string, _ int) ([]*domainContent.Article, error) {
	// Return one article by default so BriefService.HasDataForDate sees data
	// and Regenerate proceeds. Tests that need the no-data path use
	// emptyDataArticleRepo instead.
	return []*domainContent.Article{{Title: "seed"}}, nil
}
func (m *mockArticleRepo) DeleteOlderThan(_ context.Context, _ time.Time) error { return nil }

type mockProjectRepo struct{}

func newMockProjectRepo() *mockProjectRepo { return &mockProjectRepo{} }

func (m *mockProjectRepo) FindByID(_ context.Context, _ int64) (*domainContent.Project, error) {
	return nil, nil
}
func (m *mockProjectRepo) List(_ context.Context, _ int, _ int, _, _ string) ([]*domainContent.Project, int64, error) {
	return nil, 0, nil
}
func (m *mockProjectRepo) ListLanguages(_ context.Context) ([]string, error) { return nil, nil }
func (m *mockProjectRepo) BatchUpsert(_ context.Context, _ []*domainContent.Project) error {
	return nil
}
func (m *mockProjectRepo) IsEmpty(_ context.Context) (bool, error)              { return true, nil }
func (m *mockProjectRepo) CountAll(_ context.Context) (int64, error)            { return 0, nil }
func (m *mockProjectRepo) CountCollectedToday(_ context.Context) (int64, error) { return 0, nil }
func (m *mockProjectRepo) ListByDate(_ context.Context, _ string, _ int) ([]*domainContent.Project, error) {
	return nil, nil
}
func (m *mockProjectRepo) DeleteOlderThan(_ context.Context, _ time.Time) error { return nil }

type mockGenerator struct {
	content string
}

func (m *mockGenerator) Generate(_ context.Context, _ string) (string, string, error) {
	return m.content, "mock", nil
}

// ---------------------------------------------------------------------------
// Helper: create a test Gin context
// ---------------------------------------------------------------------------

func newTestGin(method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	return c, w
}

// ---------------------------------------------------------------------------
// GetToday tests
// ---------------------------------------------------------------------------

func TestBriefHandler_GetToday_Enabled_Success(t *testing.T) {
	repo := newMockBriefRepo()
	today := time.Now().Format("2006-01-02")
	repo.briefs[today] = &domainBrief.Brief{
		Date: today, Status: domainBrief.BriefStatusSucceeded, Content: "# Today's Brief",
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)
	if !h.IsEnabled() {
		t.Fatal("expected enabled handler")
	}

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs/today")
	h.GetToday(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("expected code 0, got %d", resp.Code)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if enabled, ok := data["enabled"].(bool); !ok || !enabled {
		t.Errorf("expected enabled=true, got %v", enabled)
	}
	if data["data"] == nil {
		t.Error("expected data to be non-nil")
	}
}

func TestBriefHandler_GetToday_Enabled_NotFound(t *testing.T) {
	// Seed with a different date so today is empty
	repo := newMockBriefRepo()
	repo.briefs["2099-01-01"] = &domainBrief.Brief{Date: "2099-01-01", Status: domainBrief.BriefStatusSucceeded}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs/today")
	h.GetToday(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if enabled, ok := data["enabled"].(bool); !ok || !enabled {
		t.Errorf("expected enabled=true, got %v", enabled)
	}
	if data["data"] != nil {
		t.Error("expected data to be nil when no brief found")
	}
}

func TestBriefHandler_GetToday_Disabled(t *testing.T) {
	h := NewBriefHandler(nil, time.UTC)
	if h.IsEnabled() {
		t.Fatal("expected disabled handler")
	}

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs/today")
	h.GetToday(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if enabled, ok := data["enabled"].(bool); ok && enabled {
		t.Error("expected enabled=false when handler is disabled")
	}
	if data["data"] != nil {
		t.Error("expected data to be nil when disabled")
	}
}

// ---------------------------------------------------------------------------
// GetBrief (with ?date= query) tests
// ---------------------------------------------------------------------------

func TestBriefHandler_GetBrief_WithDate_Success(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "# Brief",
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs?date=2026-07-25")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if data["data"] == nil {
		t.Error("expected data to be non-nil")
	}
}

func TestBriefHandler_GetBrief_WithDate_NotFound(t *testing.T) {
	repo := newMockBriefRepo()
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs?date=2099-01-01")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if data["data"] != nil {
		t.Error("expected data to be nil when not found")
	}
}

// ---------------------------------------------------------------------------
// GetBrief (without ?date= → list) tests
// ---------------------------------------------------------------------------

func TestBriefHandler_GetBrief_List_DefaultPagination(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "a"}
	repo.briefs["2026-07-24"] = &domainBrief.Brief{Date: "2026-07-24", Status: domainBrief.BriefStatusSucceeded, Content: "b"}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if items, ok := data["items"].([]interface{}); !ok || len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}
	total, _ := data["total"].(float64)
	if total != 2 {
		t.Errorf("expected total 2, got %v", total)
	}
}

func TestBriefHandler_GetBrief_List_CustomPagination(t *testing.T) {
	repo := newMockBriefRepo()
	for i := 0; i < 5; i++ {
		date := "2026-07-" + string(rune('0'+i+1))
		repo.briefs[date] = &domainBrief.Brief{Date: date, Status: domainBrief.BriefStatusSucceeded}
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs?page=1&page_size=2")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	items := data["items"].([]interface{})
	if len(items) != 2 {
		t.Errorf("expected 2 items on page 1, got %d", len(items))
	}
	pagesize, _ := data["page_size"].(float64)
	if pagesize != 2 {
		t.Errorf("expected page_size 2, got %v", pagesize)
	}
}

func TestBriefHandler_GetBrief_List_InvalidPagination(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	// page < 1 → should default to 1
	c, w := newTestGin(http.MethodGet, "/api/v1/briefs?page=0&page_size=10")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	page, _ := data["page"].(float64)
	if page != 1 {
		t.Errorf("expected page=1 when input is 0, got %v", page)
	}

	// page_size > 100 → should default to 20
	c2, w2 := newTestGin(http.MethodGet, "/api/v1/briefs?page=1&page_size=999")
	h.GetBrief(c2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok = resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	pagesize, _ := data["page_size"].(float64)
	if pagesize != 20 {
		t.Errorf("expected page_size=20 when input is 999, got %v", pagesize)
	}
}

func TestBriefHandler_GetBrief_Disabled(t *testing.T) {
	h := NewBriefHandler(nil, time.UTC)

	c, w := newTestGin(http.MethodGet, "/api/v1/briefs?date=2026-07-25")
	h.GetBrief(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if enabled, ok := data["enabled"].(bool); ok && enabled {
		t.Error("expected enabled=false when disabled")
	}
}

// ---------------------------------------------------------------------------
// Regenerate tests
// ---------------------------------------------------------------------------

func TestBriefHandler_Regenerate_Success(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "old",
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "new"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodPost, "/api/v1/briefs/regenerate?date=2026-07-25")
	h.Regenerate(c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("expected code 0, got %d", resp.Code)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if date, ok := data["date"].(string); !ok || date != "2026-07-25" {
		t.Errorf("expected date 2026-07-25, got %v", date)
	}
	if status, ok := data["status"].(string); !ok || status != "generating" {
		t.Errorf("expected status generating, got %v", status)
	}
}

func TestBriefHandler_Regenerate_Conflict(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusGenerating,
		UpdatedAt: time.Now(),
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodPost, "/api/v1/briefs/regenerate?date=2026-07-25")
	h.Regenerate(c)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}

	var errResp shared.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if errResp.Code != shared.CodeBriefInProgress {
		t.Errorf("expected code %d, got %d", shared.CodeBriefInProgress, errResp.Code)
	}
	if errResp.Message == "" {
		t.Error("expected non-empty error message")
	}
}

// emptyDataArticleRepo mirrors mockArticleRepo but always reports no articles,
// so that combined with the default mockProjectRepo (which also returns no
// projects) BriefService.HasDataForDate hits the no-data branch. Needed because
// the default mockArticleRepo seeds one article for the happy-path tests.
type emptyDataArticleRepo struct{ mockArticleRepo }

func (m *emptyDataArticleRepo) ListByDate(_ context.Context, _, _ string, _ int) ([]*domainContent.Article, error) {
	return nil, nil
}

// TestBriefHandler_Regenerate_NoData verifies that when the requested date has
// no collected data, Regenerate rejects up-front with 400/CodeBadRequest
// instead of returning 202 and failing silently in the background.
func TestBriefHandler_Regenerate_NoData(t *testing.T) {
	repo := newMockBriefRepo() // no existing brief
	svc := appBrief.NewBriefService(&emptyDataArticleRepo{}, newMockProjectRepo(), repo, &mockGenerator{content: "x"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodPost, "/api/v1/briefs/regenerate?date=2099-01-01")
	h.Regenerate(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}

	var errResp shared.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if errResp.Code != shared.CodeBadRequest {
		t.Errorf("expected code %d (CodeBadRequest), got %d", shared.CodeBadRequest, errResp.Code)
	}
}

func TestBriefHandler_Regenerate_WithoutDate_UsesToday(t *testing.T) {
	repo := newMockBriefRepo()
	today := time.Now().Format("2006-01-02")
	repo.briefs[today] = &domainBrief.Brief{
		Date: today, Status: domainBrief.BriefStatusSucceeded, Content: "old",
	}
	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockGenerator{content: "new"})
	h := NewBriefHandler(svc, time.UTC)

	c, w := newTestGin(http.MethodPost, "/api/v1/briefs/regenerate")
	h.Regenerate(c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", w.Code)
	}

	var resp shared.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data is not a map, got %T", resp.Data)
	}
	if date, ok := data["date"].(string); !ok || date != today {
		t.Errorf("expected date %s, got %v", today, date)
	}
}

func TestBriefHandler_Regenerate_Disabled(t *testing.T) {
	h := NewBriefHandler(nil, time.UTC)

	c, w := newTestGin(http.MethodPost, "/api/v1/briefs/regenerate")
	h.Regenerate(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var errResp shared.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if errResp.Code == 0 {
		t.Error("expected non-zero error code when disabled")
	}
}

// ---------------------------------------------------------------------------
// IsEnabled test
// ---------------------------------------------------------------------------

func TestBriefHandler_IsEnabled(t *testing.T) {
	if h := NewBriefHandler(nil, time.UTC); h.IsEnabled() {
		t.Error("nil svc → IsEnabled should be false")
	}

	svc := appBrief.NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), &mockGenerator{content: ""})
	if h := NewBriefHandler(svc, time.UTC); !h.IsEnabled() {
		t.Error("non-nil svc → IsEnabled should be true")
	}
}
