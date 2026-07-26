package postgres

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"gorm.io/gorm"
)

func TestArticleRepo_DeleteOlderThan(t *testing.T) {
	db := setupTestDB(t)
	repo := NewArticleRepo(db, time.UTC)

	ctx := context.Background()
	now := time.Now()
	ts := t.Name()

	oldURL := "http://test.dev/old-" + ts
	newURL := "http://test.dev/new-" + ts

	old := &domainContent.Article{
		Title:       "old-article-" + ts,
		Summary:     "old",
		Source:      "test",
		SourceName:  "Test",
		URL:         oldURL,
		ExternalID:  ts + "-old",
		PublishedAt: now.AddDate(0, 0, -60),
	}
	newArticle := &domainContent.Article{
		Title:       "new-article-" + ts,
		Summary:     "new",
		Source:      "test",
		SourceName:  "Test",
		URL:         newURL,
		ExternalID:  ts + "-new",
		PublishedAt: now.AddDate(0, 0, -5),
	}

	if err := repo.BatchUpsert(ctx, []*domainContent.Article{old, newArticle}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	// 通过 URL 查找确认写入成功
	var oldModel, newModel articleModel
	if err := db.Where("url = ?", oldURL).First(&oldModel).Error; err != nil {
		t.Fatalf("failed to find old article: %v", err)
	}
	if err := db.Where("url = ?", newURL).First(&newModel).Error; err != nil {
		t.Fatalf("failed to find new article: %v", err)
	}

	// 清理 30 天前的数据
	cutoff := now.AddDate(0, 0, -30)
	if err := repo.DeleteOlderThan(ctx, cutoff); err != nil {
		t.Fatalf("DeleteOlderThan failed: %v", err)
	}

	// 验证旧数据已被删除
	if err := db.Where("url = ?", oldURL).First(&oldModel).Error; err == nil {
		t.Error("old article should be deleted, but still found")
	}

	// 验证新数据仍然存在
	if err := db.Where("url = ?", newURL).First(&newModel).Error; err != nil {
		t.Error("new article should not be deleted, but was not found")
	}
}

func TestProjectRepo_DeleteOlderThan(t *testing.T) {
	db := setupTestDB(t)
	repo := NewProjectRepo(db, time.UTC)

	ctx := context.Background()
	now := time.Now()
	ts := t.Name()

	oldName := "old-project-" + ts
	newName := "new-project-" + ts
	today := now.Truncate(24 * time.Hour)

	old := &domainContent.Project{
		Name:        oldName,
		URL:         "http://test.dev/old-" + ts,
		Description: "old",
		CollectedAt: today.AddDate(0, 0, -60),
	}
	newProject := &domainContent.Project{
		Name:        newName,
		URL:         "http://test.dev/new-" + ts,
		Description: "new",
		CollectedAt: today.AddDate(0, 0, -5),
	}

	if err := repo.BatchUpsert(ctx, []*domainContent.Project{old, newProject}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	// 按名称查找
	var oldModel, newModel projectModel
	if err := db.Where("name = ?", oldName).First(&oldModel).Error; err != nil {
		t.Fatalf("failed to find old project: %v", err)
	}
	if err := db.Where("name = ?", newName).First(&newModel).Error; err != nil {
		t.Fatalf("failed to find new project: %v", err)
	}

	// 清理
	cutoff := now.AddDate(0, 0, -30)
	if err := repo.DeleteOlderThan(ctx, cutoff); err != nil {
		t.Fatalf("DeleteOlderThan failed: %v", err)
	}

	// 验证旧数据已被删除
	if err := db.Where("name = ?", oldName).First(&oldModel).Error; err == nil {
		t.Error("old project should be deleted, but still found")
	}

	// 验证新数据仍然存在
	if err := db.Where("name = ?", newName).First(&newModel).Error; err != nil {
		t.Error("new project should not be deleted, but was not found")
	}
}

func TestArticleRepo_ListByDate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewArticleRepo(db, time.UTC)

	ctx := context.Background()
	ts := t.Name()
	src := "lbd-" + ts

	mk := func(suffix string, pub time.Time, source string) *domainContent.Article {
		return &domainContent.Article{
			Title:       "a-" + suffix + "-" + ts,
			Summary:     "s",
			Source:      source,
			SourceName:  "T",
			URL:         "http://test.dev/lbd-" + suffix + "-" + ts,
			ExternalID:  ts + "-" + suffix,
			PublishedAt: pub,
		}
	}

	date := "2025-03-10"
	a1 := mk("a1", time.Date(2025, 3, 10, 5, 0, 0, 0, time.UTC), src)       // same date, earlier
	a2 := mk("a2", time.Date(2025, 3, 10, 9, 0, 0, 0, time.UTC), src)       // same date, later
	other := mk("o", time.Date(2025, 3, 10, 6, 0, 0, 0, time.UTC), src+"x") // same date, different source
	next := mk("n", time.Date(2025, 3, 11, 1, 0, 0, 0, time.UTC), src)      // next day, excluded

	if err := repo.BatchUpsert(ctx, []*domainContent.Article{a1, a2, other, next}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	// source filter: exactly the two matching-source articles, newest first
	got, err := repo.ListByDate(ctx, src, date, 10)
	if err != nil {
		t.Fatalf("ListByDate failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].URL != a2.URL {
		t.Errorf("got[0].URL = %q, want %q (newest first)", got[0].URL, a2.URL)
	}
	if got[1].URL != a1.URL {
		t.Errorf("got[1].URL = %q, want %q", got[1].URL, a1.URL)
	}

	// limit is honored
	limited, err := repo.ListByDate(ctx, src, date, 1)
	if err != nil {
		t.Fatalf("ListByDate(limit=1) failed: %v", err)
	}
	if len(limited) != 1 || limited[0].URL != a2.URL {
		t.Errorf("limit=1 got %v, want single newest %q", limited, a2.URL)
	}

	// empty source: includes other source on same date, excludes next day
	all, err := repo.ListByDate(ctx, "", date, 100)
	if err != nil {
		t.Fatalf("ListByDate(all) failed: %v", err)
	}
	urls := map[string]bool{}
	for _, a := range all {
		urls[a.URL] = true
	}
	if !urls[a1.URL] || !urls[a2.URL] || !urls[other.URL] {
		t.Errorf("empty-source result missing expected same-date articles: %v", urls)
	}
	if urls[next.URL] {
		t.Errorf("empty-source result must exclude next-day article %q", next.URL)
	}
}

func TestArticleRepo_CountPublishedToday_UsesLocation(t *testing.T) {
	db := setupTestDB(t)
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("LoadLocation failed: %v", err)
	}
	repo := NewArticleRepo(db, shanghai)

	ctx := context.Background()
	ts := t.Name() + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)

	before, err := repo.CountPublishedToday(ctx)
	if err != nil {
		t.Fatalf("CountPublishedToday(before) failed: %v", err)
	}

	now := time.Now().In(shanghai)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, shanghai)

	today := &domainContent.Article{
		Title: "today-" + ts, Summary: "s", Source: "test", SourceName: "T",
		URL: "http://test.dev/today-" + ts, ExternalID: ts + "-today",
		PublishedAt: now, // within today in the configured location
	}
	yesterday := &domainContent.Article{
		Title: "yst-" + ts, Summary: "s", Source: "test", SourceName: "T",
		URL: "http://test.dev/yst-" + ts, ExternalID: ts + "-yst",
		PublishedAt: todayStart.Add(-time.Hour), // yesterday in the configured location
	}
	if err := repo.BatchUpsert(ctx, []*domainContent.Article{today, yesterday}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	after, err := repo.CountPublishedToday(ctx)
	if err != nil {
		t.Fatalf("CountPublishedToday(after) failed: %v", err)
	}
	if after-before != 1 {
		t.Errorf("count delta = %d, want 1 (only the article published today in %s)", after-before, shanghai)
	}
}

func TestProjectRepo_ListByDate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewProjectRepo(db, time.UTC)

	ctx := context.Background()
	ts := t.Name()

	day := time.Date(2025, 3, 10, 0, 0, 0, 0, time.UTC)
	nextDay := time.Date(2025, 3, 11, 0, 0, 0, 0, time.UTC)

	p1 := &domainContent.Project{Name: "p1-" + ts, URL: "http://test.dev/p1-" + ts, Description: "d", Stars: 100, StarsToday: 5, CollectedAt: day}
	p2 := &domainContent.Project{Name: "p2-" + ts, URL: "http://test.dev/p2-" + ts, Description: "d", Stars: 50, StarsToday: 20, CollectedAt: day}
	p3 := &domainContent.Project{Name: "p3-" + ts, URL: "http://test.dev/p3-" + ts, Description: "d", Stars: 999, StarsToday: 999, CollectedAt: nextDay}

	if err := repo.BatchUpsert(ctx, []*domainContent.Project{p1, p2, p3}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	got, err := repo.ListByDate(ctx, "2025-03-10", 100)
	if err != nil {
		t.Fatalf("ListByDate failed: %v", err)
	}

	idx := map[string]int{}
	for i, p := range got {
		idx[p.Name] = i
	}
	i1, ok1 := idx[p1.Name]
	i2, ok2 := idx[p2.Name]
	if !ok1 || !ok2 {
		t.Fatalf("expected both same-date projects present, got names %v", idx)
	}
	// stars_today DESC: p2 (20) must come before p1 (5)
	if i2 >= i1 {
		t.Errorf("ordering wrong: p2 idx %d should precede p1 idx %d (stars_today DESC)", i2, i1)
	}
	if _, present := idx[p3.Name]; present {
		t.Errorf("next-day project %q must be excluded", p3.Name)
	}
}

func TestProjectRepo_CountCollectedToday_UsesLocation(t *testing.T) {
	db := setupTestDB(t)
	repo := NewProjectRepo(db, time.UTC)

	ctx := context.Background()
	ts := t.Name() + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)

	before, err := repo.CountCollectedToday(ctx)
	if err != nil {
		t.Fatalf("CountCollectedToday(before) failed: %v", err)
	}

	now := time.Now().In(time.UTC)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	todayP := &domainContent.Project{Name: "today-" + ts, URL: "http://test.dev/today-" + ts, Description: "d", CollectedAt: today}
	yesterdayP := &domainContent.Project{Name: "yst-" + ts, URL: "http://test.dev/yst-" + ts, Description: "d", CollectedAt: yesterday}
	if err := repo.BatchUpsert(ctx, []*domainContent.Project{todayP, yesterdayP}); err != nil {
		t.Fatalf("BatchUpsert failed: %v", err)
	}

	after, err := repo.CountCollectedToday(ctx)
	if err != nil {
		t.Fatalf("CountCollectedToday(after) failed: %v", err)
	}
	if after-before != 1 {
		t.Errorf("count delta = %d, want 1 (only project collected today)", after-before)
	}
}

// setupTestDB opens a connection, migrates the schema, and TRUNCATEs the
// business tables so each test starts from a clean slate.
//
// WARNING: this helper is DESTRUCTIVE — it TRUNCATEs the `briefs`, `articles`,
// and `projects` tables. To avoid wiping a real/development database it refuses
// to run unless the target is clearly a test database: the DSN's dbname must
// contain "test", OR the operator must opt in with ALLOW_DESTRUCTIVE_DB_TESTS=1.
// Point TEST_DSN at a dedicated test database (e.g. dbname=ainews_test) to run
// these integration tests safely.
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable"
	}

	if !destructiveDBAllowed(dsn) {
		t.Skip("skipping destructive DB test: refusing to TRUNCATE a non-test database; " +
			"point TEST_DSN at a *test* database (dbname contains \"test\") or set " +
			"ALLOW_DESTRUCTIVE_DB_TESTS=1 to opt in")
	}

	db, err := NewDB(dsn)
	if err != nil {
		t.Fatalf("NewDB failed: %v", err)
	}

	if err := db.AutoMigrate(&articleModel{}, &projectModel{}, &briefModel{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	// 每个测试启动前清空业务表，避免前一个 case（如 TestBriefRepo_UpsertAndFindByDate
	// 写入 date=2026-07-25）残留数据污染后续 Test*_List 等统计敏感的断言。
	for _, table := range []string{"briefs", "articles", "projects"} {
		if err := db.Exec("TRUNCATE TABLE " + table).Error; err != nil {
			t.Fatalf("truncate %s failed: %v", table, err)
		}
	}

	return db
}

// destructiveDBAllowed reports whether setupTestDB may TRUNCATE the target DB.
// It permits the operation only for an explicit test database or an explicit
// opt-in, so an accidental `go test ./...` against a real DSN skips instead of
// wiping data.
func destructiveDBAllowed(dsn string) bool {
	if os.Getenv("ALLOW_DESTRUCTIVE_DB_TESTS") == "1" {
		return true
	}
	return strings.Contains(strings.ToLower(dbNameFromDSN(dsn)), "test")
}

// dbNameFromDSN extracts the dbname value from a key=value space-separated DSN.
func dbNameFromDSN(dsn string) string {
	for _, field := range strings.Fields(dsn) {
		if strings.HasPrefix(field, "dbname=") {
			return strings.TrimPrefix(field, "dbname=")
		}
	}
	return ""
}

// --- Brief repository tests (Deferred A) ---

// TestBriefRepo_FindByDate_NotFound verifies a missing date returns (nil, nil)
// rather than an error, matching the repository contract.
func TestBriefRepo_FindByDate_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBriefRepo(db, time.UTC)

	got, err := repo.FindByDate(context.Background(), "2099-01-01")
	if err != nil {
		t.Fatalf("FindByDate(missing) returned error: %v", err)
	}
	if got != nil {
		t.Errorf("FindByDate(missing) = %+v, want nil", got)
	}
}

// TestBriefRepo_Upsert_Overwrite verifies that upserting twice for the same
// date overwrites content/status/provider (ON CONFLICT (date) DO UPDATE) and
// does not create a duplicate row.
func TestBriefRepo_Upsert_Overwrite(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBriefRepo(db, time.UTC)
	ctx := context.Background()
	date := "2026-07-25"

	first := &domainBrief.Brief{
		Date:        date,
		Content:     "first content",
		Status:      domainBrief.BriefStatusGenerating,
		LLMProvider: "prov-a",
	}
	if err := repo.Upsert(ctx, first); err != nil {
		t.Fatalf("first Upsert failed: %v", err)
	}

	now := time.Now()
	second := &domainBrief.Brief{
		Date:        date,
		Content:     "second content",
		Status:      domainBrief.BriefStatusSucceeded,
		LLMProvider: "prov-b",
		GeneratedAt: &now,
	}
	if err := repo.Upsert(ctx, second); err != nil {
		t.Fatalf("second Upsert failed: %v", err)
	}

	got, err := repo.FindByDate(ctx, date)
	if err != nil {
		t.Fatalf("FindByDate failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected a brief after upsert, got nil")
	}
	if got.Content != "second content" {
		t.Errorf("Content = %q, want overwritten %q", got.Content, "second content")
	}
	if got.Status != domainBrief.BriefStatusSucceeded {
		t.Errorf("Status = %q, want %q", got.Status, domainBrief.BriefStatusSucceeded)
	}
	if got.LLMProvider != "prov-b" {
		t.Errorf("LLMProvider = %q, want overwritten %q", got.LLMProvider, "prov-b")
	}

	// Exactly one row for this date (no duplicate insert).
	var count int64
	if err := db.Model(&briefModel{}).Where("date = ?", date).Count(&count).Error; err != nil {
		t.Fatalf("count failed: %v", err)
	}
	if count != 1 {
		t.Errorf("row count for date = %d, want 1 (upsert must not duplicate)", count)
	}
}
