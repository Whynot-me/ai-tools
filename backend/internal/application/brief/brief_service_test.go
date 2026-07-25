package brief

import (
	"context"
	"errors"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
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
func (m *mockArticleRepo) FindByID(ctx context.Context, id int64) (*domainContent.Article, error) {
	return nil, nil
}
func (m *mockArticleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*domainContent.Article, int64, error) {
	return nil, 0, nil
}
func (m *mockArticleRepo) BatchUpsert(ctx context.Context, articles []*domainContent.Article) error {
	return nil
}
func (m *mockArticleRepo) IsEmpty(ctx context.Context) (bool, error)   { return true, nil }
func (m *mockArticleRepo) CountAll(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockArticleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *mockArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

type mockProjectRepo struct{}

func (m *mockProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	return []*domainContent.Project{
		{Name: "test/project", StarsToday: 100},
	}, nil
}
func (m *mockProjectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) {
	return nil, nil
}
func (m *mockProjectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	return nil, 0, nil
}
func (m *mockProjectRepo) ListLanguages(ctx context.Context) ([]string, error) { return nil, nil }
func (m *mockProjectRepo) BatchUpsert(ctx context.Context, projects []*domainContent.Project) error {
	return nil
}
func (m *mockProjectRepo) IsEmpty(ctx context.Context) (bool, error)   { return true, nil }
func (m *mockProjectRepo) CountAll(ctx context.Context) (int64, error) { return 0, nil }
func (m *mockProjectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *mockProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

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
	// 注入极短退避间隔，避免真实 5s/15s/45s 退避拖慢单测
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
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
