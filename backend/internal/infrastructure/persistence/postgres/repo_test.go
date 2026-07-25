package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
	"gorm.io/gorm"
)

func TestArticleRepo_DeleteOlderThan(t *testing.T) {
	db := setupTestDB(t)
	repo := NewArticleRepo(db)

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
	repo := NewProjectRepo(db)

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

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable"
	}

	db, err := NewDB(dsn)
	if err != nil {
		t.Fatalf("NewDB failed: %v", err)
	}

	if err := db.AutoMigrate(&articleModel{}, &projectModel{}, &briefModel{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	return db
}
