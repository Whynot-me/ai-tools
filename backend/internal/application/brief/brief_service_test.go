package brief

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

// --- Mocks ---

type mockBriefRepo struct {
	mu     sync.Mutex
	briefs map[string]*domainBrief.Brief
}

func newMockBriefRepo() *mockBriefRepo {
	return &mockBriefRepo{briefs: make(map[string]*domainBrief.Brief)}
}
func (m *mockBriefRepo) FindByDate(ctx context.Context, date string) (*domainBrief.Brief, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.briefs[date]
	if !ok {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}
func (m *mockBriefRepo) FindToday(ctx context.Context, today string) (*domainBrief.Brief, error) {
	return m.FindByDate(ctx, today)
}
func (m *mockBriefRepo) List(ctx context.Context, page, pageSize int) ([]*domainBrief.Brief, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []*domainBrief.Brief
	for _, b := range m.briefs {
		cp := *b
		all = append(all, &cp)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].Date > all[j].Date // date DESC
	})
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
func (m *mockBriefRepo) Upsert(ctx context.Context, b *domainBrief.Brief) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *b
	m.briefs[b.Date] = &cp
	return nil
}
func (m *mockBriefRepo) UpdateStatus(ctx context.Context, b *domainBrief.Brief) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.briefs[b.Date]; ok {
		cp := *b
		m.briefs[b.Date] = &cp
	}
	return nil
}

type mockArticleRepo struct {
	articles []*domainContent.Article
}

func newMockArticleRepo(articles ...*domainContent.Article) *mockArticleRepo {
	if len(articles) == 0 {
		return &mockArticleRepo{articles: []*domainContent.Article{
			{Title: "Test Article", Summary: "Summary text"},
		}}
	}
	return &mockArticleRepo{articles: articles}
}

// ListByDate returns articles whose Source matches the param or is empty (match-all).
func (m *mockArticleRepo) ListByDate(ctx context.Context, source, date string, limit int) ([]*domainContent.Article, error) {
	var out []*domainContent.Article
	for _, a := range m.articles {
		if a.Source == "" || a.Source == source {
			out = append(out, a)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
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

type mockProjectRepo struct {
	projects []*domainContent.Project
}

func newMockProjectRepo() *mockProjectRepo {
	return &mockProjectRepo{projects: []*domainContent.Project{
		{Name: "test/project", StarsToday: 100},
	}}
}

func (m *mockProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*domainContent.Project, error) {
	out := m.projects
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
func (m *mockProjectRepo) FindByID(ctx context.Context, id int64) (*domainContent.Project, error) {
	return nil, nil
}
func (m *mockProjectRepo) List(ctx context.Context, page, pageSize int, language, date string) ([]*domainContent.Project, int64, error) {
	return nil, 0, nil
}
func (m *mockProjectRepo) ListLanguages(ctx context.Context) ([]string, error) {
	return nil, nil
}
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
	mu sync.Mutex

	calls     int
	callTimes []time.Time

	// errs[i] is the error returned on i-th call. nil means success.
	errs    []error
	content string
	// blockFirst: if non-nil, first call blocks until channel is closed/received.
	blockFirst chan struct{}
	provider   string
}

func (m *mockLLM) Generate(ctx context.Context, prompt string) (string, string, error) {
	m.mu.Lock()
	idx := m.calls
	m.calls++
	m.callTimes = append(m.callTimes, time.Now())
	block := m.blockFirst
	m.mu.Unlock()

	if block != nil && idx == 0 {
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-block:
		}
	}

	var err error
	if idx < len(m.errs) {
		err = m.errs[idx]
	}
	if err != nil {
		return "", "", err
	}
	provider := m.provider
	if provider == "" {
		provider = "mock-model"
	}
	return m.content, provider, nil
}

// waitFor polls cond until it returns true or timeout expires.
func waitFor(t *testing.T, timeout time.Duration, msg string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for: %s", msg)
}

// --- Existing tests (preserved) ---

func TestGenerateDaily_Success(t *testing.T) {
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), &mockLLM{content: "# Test Brief\n\nContent"})
	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("GenerateDaily failed: %v", err)
	}
}

func TestGenerateDaily_ConcurrentLock(t *testing.T) {
	block := make(chan struct{})
	llm := &mockLLM{content: "test", blockFirst: block}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), llm)
	ctx := context.Background()
	date := "2026-07-25"

	done := make(chan error, 1)
	go func() {
		_, err := svc.GenerateDaily(ctx, date, false)
		done <- err
	}()

	// Wait until first call enters LLM
	waitFor(t, time.Second, "first call enters LLM", func() bool {
		llm.mu.Lock()
		defer llm.mu.Unlock()
		return llm.calls >= 1
	})

	// Second concurrent call should fail immediately with ErrBriefInProgress
	_, err := svc.GenerateDaily(ctx, date, false)
	if !errors.Is(err, domainBrief.ErrBriefInProgress) {
		t.Errorf("expected ErrBriefInProgress, got %v", err)
	}

	// Release first call
	close(block)

	// First call should complete successfully
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("first call failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("first call did not complete")
	}

	// Lock must be released: a fresh call should now succeed
	if _, err := svc.GenerateDaily(ctx, date, false); err != nil {
		t.Errorf("post-release call should succeed, got %v", err)
	}
}

func TestGenerateDaily_LLMFailure(t *testing.T) {
	llm := &mockLLM{errs: []error{
		errors.New("llm error"),
		errors.New("llm error"),
		errors.New("llm error"),
		errors.New("llm error"),
	}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), llm)
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err == nil {
		t.Fatal("expected error from LLM failure")
	}
}

func TestGetToday_Success(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "# Hello"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockLLM{content: "test"})
	brief, err := svc.GetToday(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("GetToday failed: %v", err)
	}
	if brief == nil || brief.Content != "# Hello" {
		t.Errorf("unexpected brief: %+v", brief)
	}
}

// --- State-flow tests ---

func TestGenerateDaily_Scheduled_SkipsSucceeded(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "old",
	}
	llm := &mockLLM{errs: []error{errors.New("should not be called")}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if b == nil || b.Content != "old" {
		t.Errorf("expected cached brief, got %+v", b)
	}
	if llm.calls != 0 {
		t.Errorf("LLM should not be called, got %d calls", llm.calls)
	}
}

func TestGenerateDaily_Scheduled_OverridesFailed(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusFailed, ErrorMessage: "old",
	}
	llm := &mockLLM{content: "new"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Status != domainBrief.BriefStatusSucceeded || b.Content != "new" {
		t.Errorf("expected override succeeded, got %+v", b)
	}
	if llm.calls != 1 {
		t.Errorf("expected LLM called once, got %d", llm.calls)
	}
}

func TestGenerateDaily_Scheduled_OverridesOrphan(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusGenerating,
		UpdatedAt: time.Now().Add(-15 * time.Minute),
	}
	llm := &mockLLM{content: "new"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Status != domainBrief.BriefStatusSucceeded {
		t.Errorf("expected succeeded (orphan override), got %v", b.Status)
	}
	if llm.calls != 1 {
		t.Errorf("expected LLM called once, got %d", llm.calls)
	}
}

func TestGenerateDaily_Scheduled_SkipsFreshGenerating(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusGenerating,
		UpdatedAt: time.Now(),
	}
	llm := &mockLLM{errs: []error{errors.New("should not be called")}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if !errors.Is(err, domainBrief.ErrBriefInProgress) {
		t.Errorf("expected ErrBriefInProgress, got %v", err)
	}
	if llm.calls != 0 {
		t.Errorf("LLM should not be called for fresh generating, got %d calls", llm.calls)
	}
}

func TestRegenerate_RejectsFreshGenerating(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusGenerating,
		UpdatedAt: time.Now(),
	}
	llm := &mockLLM{errs: []error{errors.New("should not be called")}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	_, err := svc.Regenerate(context.Background(), "2026-07-25")
	if !errors.Is(err, domainBrief.ErrBriefInProgress) {
		t.Errorf("expected ErrBriefInProgress, got %v", err)
	}
	if llm.calls != 0 {
		t.Errorf("LLM should not be called, got %d calls", llm.calls)
	}
}

func TestRegenerate_OverridesOrphan(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusGenerating,
		UpdatedAt: time.Now().Add(-15 * time.Minute),
	}
	llm := &mockLLM{content: "regenerated"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	b, err := svc.Regenerate(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("Regenerate should not reject orphan, got %v", err)
	}
	if b == nil || b.Status != domainBrief.BriefStatusGenerating {
		t.Errorf("expected immediate generating brief, got %+v", b)
	}
	waitFor(t, time.Second, "async LLM called", func() bool {
		llm.mu.Lock()
		defer llm.mu.Unlock()
		return llm.calls >= 1
	})
}

func TestRegenerate_OverridesSucceeded(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{
		Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "old",
	}
	llm := &mockLLM{content: "fresh"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, llm)

	b, err := svc.Regenerate(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("Regenerate should accept succeeded, got %v", err)
	}
	if b == nil || b.Status != domainBrief.BriefStatusGenerating {
		t.Errorf("expected immediate generating brief, got %+v", b)
	}
	waitFor(t, time.Second, "async LLM called", func() bool {
		llm.mu.Lock()
		defer llm.mu.Unlock()
		return llm.calls >= 1
	})
}

// --- LLM retry tests ---

func TestLLMRetry_ThreeAttempts(t *testing.T) {
	llm := &mockLLM{errs: []error{
		errors.New("attempt1"),
		errors.New("attempt2"),
		errors.New("attempt3"),
	}, content: "ok"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), llm)
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
	if b.Status != domainBrief.BriefStatusSucceeded {
		t.Errorf("expected succeeded, got %v", b.Status)
	}
	// initial + 3 retries = 4 calls
	if llm.calls != 4 {
		t.Errorf("expected 4 LLM calls (1 initial + 3 retries), got %d", llm.calls)
	}
}

func TestLLMRetry_AllFail(t *testing.T) {
	finalErr := errors.New("final failure")
	llm := &mockLLM{errs: []error{
		errors.New("e1"), errors.New("e2"), errors.New("e3"), finalErr,
	}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), llm)
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err == nil {
		t.Fatal("expected error after all retries fail")
	}
	if b == nil || b.Status != domainBrief.BriefStatusFailed {
		t.Errorf("expected brief with status=failed, got %+v", b)
	}
	if b.ErrorMessage != finalErr.Error() {
		t.Errorf("expected ErrorMessage=%q, got %q", finalErr.Error(), b.ErrorMessage)
	}
	if llm.calls != 4 {
		t.Errorf("expected 4 attempts, got %d", llm.calls)
	}
}

func TestLLMRetry_Delays(t *testing.T) {
	llm := &mockLLM{errs: []error{errors.New("e1")}, content: "ok"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), llm)
	// Use 1ms delays so the test runs quickly
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}

	if _, err := svc.GenerateDaily(context.Background(), "2026-07-25", false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(llm.callTimes) < 2 {
		t.Fatalf("expected at least 2 calls, got %d", len(llm.callTimes))
	}
	// Verify the gap between call 0 and call 1 is at least the first delay
	gap := llm.callTimes[1].Sub(llm.callTimes[0])
	if gap < time.Millisecond {
		t.Errorf("expected delay >= 1ms between call 0 and 1, got %v", gap)
	}
}

// --- Prompt-build tests ---

func TestBuildPrompt_FourCategories(t *testing.T) {
	prompt := buildPrompt(
		[]*domainContent.Article{
			{Title: "n1", Source: "newsapi", URL: "https://news.example.com/n1"},
			{Title: "h1", Source: "hackernews", URL: "https://hn.example.com/h1"},
			{Title: "a1", Source: "arxiv", URL: "https://arxiv.org/abs/1234.56789"},
		},
		[]*domainContent.Project{
			{Name: "owner/repo", Stars: 100, StarsToday: 5, URL: "https://github.com/owner/repo"},
		},
	)
	for _, want := range []string{"## 行业动态", "## 社区热议", "## 论文速递", "## 项目亮点"} {
		if !contains(prompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
	// Verify new format: numbered items with markdown links
	if !contains(prompt, "1. [n1](https://news.example.com/n1)") {
		t.Error("expected numbered link format '1. [n1](url)' in prompt")
	}
	if !contains(prompt, "1. [h1](https://hn.example.com/h1)") {
		t.Error("expected numbered link for hackernews")
	}
	if !contains(prompt, "1. [a1](https://arxiv.org/abs/1234.56789)") {
		t.Error("expected numbered link for arxiv")
	}
	if !contains(prompt, "1. [owner/repo](https://github.com/owner/repo)") {
		t.Error("expected numbered link for project")
	}
}

func TestBuildPrompt_EmptyCategoryOmitted(t *testing.T) {
	prompt := buildPrompt(
		[]*domainContent.Article{
			{Title: "n1", Source: "newsapi", URL: "https://example.com/n1"},
		},
		nil,
	)
	if contains(prompt, "## 社区热议") {
		t.Error("empty category 社区热议 should be omitted")
	}
	if contains(prompt, "## 论文速递") {
		t.Error("empty category 论文速递 should be omitted")
	}
	if contains(prompt, "## 项目亮点") {
		t.Error("empty projects category should be omitted")
	}
}

func TestBuildPrompt_SummaryTruncated150Chars(t *testing.T) {
	long := ""
	for i := 0; i < 200; i++ {
		long += "x"
	}
	prompt := buildPrompt(
		[]*domainContent.Article{
			{Title: "long", Source: "newsapi", URL: "https://arxiv.org/abs/1234", Summary: long},
		},
		nil,
	)
	// Expect "..." suffix after exactly 150 runes of 'x'
	if !contains(prompt, string([]rune(long)[:150])+"...") {
		t.Error("expected truncated summary (150 runes + '...')")
	}
	if contains(prompt, string([]rune(long)[:151])) {
		t.Error("summary should be truncated at 150 runes")
	}
}

func TestBuildPrompt_MentionsHighlights(t *testing.T) {
	prompt := buildPrompt(
		[]*domainContent.Article{{Title: "a", Source: "newsapi", URL: "https://example.com/a"}},
		nil,
	)
	if !contains(prompt, "今日精选") {
		t.Error("prompt should mention 今日精选")
	}
}

func TestBuildPrompt_URLIncluded(t *testing.T) {
	articles := []*domainContent.Article{
		{Title: "test", Source: "newsapi", Summary: "summary", URL: "https://example.com/article"},
	}
	prompt := buildPrompt(articles, nil)
	if !contains(prompt, "https://example.com/article") {
		t.Error("expected article URL in prompt")
	}
	if !contains(prompt, "[test](https://example.com/article)") {
		t.Error("expected markdown link [test](url) in prompt")
	}
}

// --- Query-method tests ---

func TestGetToday_DelegatesToFindByDate(t *testing.T) {
	repo := newMockBriefRepo()
	repo.briefs["2026-07-25"] = &domainBrief.Brief{Date: "2026-07-25", Status: domainBrief.BriefStatusSucceeded, Content: "today"}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockLLM{content: "x"})

	b, err := svc.GetToday(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("GetToday failed: %v", err)
	}
	if b == nil || b.Content != "today" {
		t.Errorf("expected delegation result, got %+v", b)
	}
}

func TestGetByDate_NotFoundReturnsNil(t *testing.T) {
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), &mockLLM{content: "x"})
	b, err := svc.GetByDate(context.Background(), "2099-01-01")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if b != nil {
		t.Errorf("expected nil brief for missing date, got %+v", b)
	}
}

func TestList_PaginationAndOrder(t *testing.T) {
	repo := newMockBriefRepo()
	dates := []string{"2026-07-20", "2026-07-25", "2026-07-22", "2026-07-23", "2026-07-21"}
	for _, d := range dates {
		repo.briefs[d] = &domainBrief.Brief{Date: d, Status: domainBrief.BriefStatusSucceeded}
	}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, &mockLLM{content: "x"})

	all, total, err := svc.List(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if total != int64(len(dates)) {
		t.Errorf("expected total=%d, got %d", len(dates), total)
	}
	// date DESC
	for i := 1; i < len(all); i++ {
		if all[i-1].Date < all[i].Date {
			t.Errorf("not sorted DESC: %v then %v", all[i-1].Date, all[i].Date)
			break
		}
	}

	// page=1 size=2 → top 2 dates (DESC)
	page1, _, _ := svc.List(context.Background(), 1, 2)
	if len(page1) != 2 || page1[0].Date != "2026-07-25" || page1[1].Date != "2026-07-23" {
		t.Errorf("page1 unexpected: %+v", page1)
	}

	// page=2 size=2 → next 2
	page2, _, _ := svc.List(context.Background(), 2, 2)
	if len(page2) != 2 || page2[0].Date != "2026-07-22" || page2[1].Date != "2026-07-21" {
		t.Errorf("page2 unexpected: %+v", page2)
	}

	// page=3 size=2 → 1 left
	page3, _, _ := svc.List(context.Background(), 3, 2)
	if len(page3) != 1 || page3[0].Date != "2026-07-20" {
		t.Errorf("page3 unexpected: %+v", page3)
	}

	// page=99 → empty
	page99, total99, _ := svc.List(context.Background(), 99, 2)
	if len(page99) != 0 {
		t.Errorf("page99 expected empty, got %+v", page99)
	}
	if total99 != int64(len(dates)) {
		t.Errorf("page99 total mismatch: %d", total99)
	}
}

// --- Failed status persistence test ---

func TestGenerateDaily_FailedStatusPersisted(t *testing.T) {
	repo := newMockBriefRepo()
	failLLM := &mockLLM{errs: []error{
		errors.New("e1"), errors.New("e2"), errors.New("e3"), errors.New("e4"),
	}}
	svc := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), repo, failLLM)
	svc.retryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}

	// First call: all 4 attempts fail
	b1, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err == nil {
		t.Fatal("expected error from LLM failure")
	}
	if b1 == nil || b1.Status != domainBrief.BriefStatusFailed {
		t.Errorf("expected brief status=failed, got %+v", b1)
	}
	if b1.ErrorMessage == "" {
		t.Error("expected ErrorMessage to be set")
	}

	// Verify persisted state
	stored, _ := repo.FindByDate(context.Background(), "2026-07-25")
	if stored == nil || stored.Status != domainBrief.BriefStatusFailed {
		t.Errorf("expected persisted status=failed, got %+v", stored)
	}

	// Second call (replace LLM): should override and succeed
	svc.generator = &mockLLM{content: "fresh", provider: "p2"}
	b2, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err != nil {
		t.Fatalf("retry should succeed, got %v", err)
	}
	if b2.Status != domainBrief.BriefStatusSucceeded || b2.Content != "fresh" {
		t.Errorf("expected succeeded/fresh, got %+v", b2)
	}
}

// --- helpers ---

// errArticleRepo returns an error from ListByDate to exercise the
// query-failure path. All other methods delegate to a base mock.
type errArticleRepo struct {
	*mockArticleRepo
	err error
}

func (m *errArticleRepo) ListByDate(context.Context, string, string, int) ([]*domainContent.Article, error) {
	return nil, m.err
}

// emptyArticleRepo returns no articles for any date/source.
type emptyArticleRepo struct{ *mockArticleRepo }

func (m *emptyArticleRepo) ListByDate(context.Context, string, string, int) ([]*domainContent.Article, error) {
	return nil, nil
}

// emptyProjectRepo returns no projects for any date.
type emptyProjectRepo struct{ *mockProjectRepo }

func (m *emptyProjectRepo) ListByDate(context.Context, string, int) ([]*domainContent.Project, error) {
	return nil, nil
}

// TestGenerateDaily_QueryError_FailsWholeBrief verifies that a category query
// error aborts generation entirely and persists a failed brief, rather than
// silently building a partial (and permanently-skipped) succeeded brief.
func TestGenerateDaily_QueryError_FailsWholeBrief(t *testing.T) {
	repo := newMockBriefRepo()
	queryErr := errors.New("db connection lost")
	svc := NewBriefService(
		&errArticleRepo{mockArticleRepo: newMockArticleRepo(), err: queryErr},
		newMockProjectRepo(),
		repo,
		&mockLLM{errs: []error{errors.New("LLM must not be called")}},
	)

	b, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if err == nil {
		t.Fatal("expected error when a category query fails")
	}
	if !errors.Is(err, queryErr) {
		t.Errorf("expected wrapped queryErr, got %v", err)
	}
	if b == nil || b.Status != domainBrief.BriefStatusFailed {
		t.Errorf("expected returned failed brief, got %+v", b)
	}
	// A failed brief must be persisted (failed is retryable, so no permanent skip).
	stored, _ := repo.FindByDate(context.Background(), "2026-07-25")
	if stored == nil || stored.Status != domainBrief.BriefStatusFailed {
		t.Fatalf("expected persisted failed brief, got %+v", stored)
	}
	if stored.ErrorMessage == "" {
		t.Error("expected non-empty error_message on failed brief")
	}
}

// TestGenerateDaily_AllEmpty_ReturnsNoData verifies the "zero results skip"
// path (all categories empty) is distinct from the "partial failure" path:
// it returns ErrNoDataForDate and does NOT persist a failed brief.
func TestGenerateDaily_AllEmpty_ReturnsNoData(t *testing.T) {
	repo := newMockBriefRepo()
	svc := NewBriefService(
		&emptyArticleRepo{mockArticleRepo: newMockArticleRepo()},
		&emptyProjectRepo{mockProjectRepo: newMockProjectRepo()},
		repo,
		&mockLLM{errs: []error{errors.New("LLM must not be called")}},
	)

	_, err := svc.GenerateDaily(context.Background(), "2026-07-25", false)
	if !errors.Is(err, domainBrief.ErrNoDataForDate) {
		t.Errorf("expected ErrNoDataForDate for all-empty data, got %v", err)
	}
	if stored, _ := repo.FindByDate(context.Background(), "2026-07-25"); stored != nil {
		t.Errorf("no brief should be persisted on skip, got %+v", stored)
	}
}

// TestHasDataForDate verifies the pre-flight data check used by Regenerate.
func TestHasDataForDate(t *testing.T) {
	withData := NewBriefService(newMockArticleRepo(), newMockProjectRepo(), newMockBriefRepo(), &mockLLM{})
	ok, err := withData.HasDataForDate(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Error("expected HasDataForDate=true when repos return data")
	}

	empty := NewBriefService(
		&emptyArticleRepo{mockArticleRepo: newMockArticleRepo()},
		&emptyProjectRepo{mockProjectRepo: newMockProjectRepo()},
		newMockBriefRepo(), &mockLLM{},
	)
	ok, err = empty.HasDataForDate(context.Background(), "2026-07-25")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected HasDataForDate=false when repos are empty")
	}
}

// TestRegenerate_NoData_ReturnsErr verifies Regenerate refuses up-front (no
// background goroutine, no 202) when the date has no collected data.
func TestRegenerate_NoData_ReturnsErr(t *testing.T) {
	llm := &mockLLM{errs: []error{errors.New("LLM must not be called")}}
	svc := NewBriefService(
		&emptyArticleRepo{mockArticleRepo: newMockArticleRepo()},
		&emptyProjectRepo{mockProjectRepo: newMockProjectRepo()},
		newMockBriefRepo(), llm,
	)

	_, err := svc.Regenerate(context.Background(), "2099-01-01")
	if !errors.Is(err, domainBrief.ErrNoDataForDate) {
		t.Errorf("expected ErrNoDataForDate, got %v", err)
	}
	// Give any (erroneously-spawned) goroutine a chance to run.
	time.Sleep(20 * time.Millisecond)
	llm.mu.Lock()
	calls := llm.calls
	llm.mu.Unlock()
	if calls != 0 {
		t.Errorf("LLM must not be called on no-data regenerate, got %d calls", calls)
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
