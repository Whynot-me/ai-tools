package collection

import (
	"context"
	"testing"
	"time"

	domainCollection "github.com/Whynot-me/ai-tools/backend/internal/domain/collection"
	domainContent "github.com/Whynot-me/ai-tools/backend/internal/domain/content"
)

// mock repositories
type mockArticleRepo struct {
	domainContent.ArticleRepository
	deleteCalls int
	lastCutoff  time.Time
}

func (m *mockArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	m.deleteCalls++
	m.lastCutoff = cutoff
	return nil
}

type mockProjectRepo struct {
	domainContent.ProjectRepository
	deleteCalls int
	lastCutoff  time.Time
}

func (m *mockProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	m.deleteCalls++
	m.lastCutoff = cutoff
	return nil
}

type mockRunRepo struct {
	domainCollection.RunRepository
	deleteCalls int
	lastCutoff  time.Time
}

func (m *mockRunRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	m.deleteCalls++
	m.lastCutoff = cutoff
	return nil
}

func TestRunCleanup_SkipWhenZero(t *testing.T) {
	svc := &CollectService{retentionDays: 0}
	svc.RunCleanup(context.Background())
	// No panic = pass
}

func TestRunCleanup_SkipWhenNegative(t *testing.T) {
	svc := &CollectService{retentionDays: -1}
	svc.RunCleanup(context.Background())
	// No panic = pass
}

func TestRunCleanup_CallsAllRepos(t *testing.T) {
	articleMock := &mockArticleRepo{}
	projectMock := &mockProjectRepo{}
	runMock := &mockRunRepo{}

	svc := &CollectService{
		retentionDays: 30,
		articleRepo:   articleMock,
		projectRepo:   projectMock,
		runRepo:       runMock,
	}

	svc.RunCleanup(context.Background())

	if articleMock.deleteCalls != 1 {
		t.Errorf("articleRepo.DeleteOlderThan called %d times, want 1", articleMock.deleteCalls)
	}
	if projectMock.deleteCalls != 1 {
		t.Errorf("projectRepo.DeleteOlderThan called %d times, want 1", projectMock.deleteCalls)
	}
	if runMock.deleteCalls != 1 {
		t.Errorf("runRepo.DeleteOlderThan called %d times, want 1", runMock.deleteCalls)
	}
}

func TestRunCleanup_CutoffIsCorrect(t *testing.T) {
	articleMock := &mockArticleRepo{}

	svc := &CollectService{
		retentionDays: 30,
		articleRepo:   articleMock,
		projectRepo:   &mockProjectRepo{},
		runRepo:       &mockRunRepo{},
	}

	before := time.Now().AddDate(0, 0, -30).Truncate(24 * time.Hour)
	svc.RunCleanup(context.Background())
	after := time.Now().AddDate(0, 0, -30).Truncate(24 * time.Hour)

	cutoff := articleMock.lastCutoff.Truncate(24 * time.Hour)
	if cutoff.Before(before) || cutoff.After(after.Add(time.Second)) {
		t.Errorf("cutoff=%v outside expected range [%v, %v]", cutoff, before, after)
	}
}
