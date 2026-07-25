package postgres

import (
	"context"
	"testing"
	"time"

	domainBrief "github.com/Whynot-me/ai-tools/backend/internal/domain/brief"
)

func TestBriefRepo_UpsertAndFindByDate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBriefRepo(db, time.UTC)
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
	repo := NewBriefRepo(db, time.UTC)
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
