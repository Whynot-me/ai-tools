package content

import (
	"context"
	"errors"
	"testing"
	"time"
)

// stubProjectRepo satisfies ProjectRepository. The compile-time assertion
// below pins the full method set including ListByDate. If ListByDate is
// missing or its signature changes, this file fails to compile.
type stubProjectRepo struct {
	listByDateFn func(ctx context.Context, date string, limit int) ([]*Project, error)
}

func (s *stubProjectRepo) FindByID(ctx context.Context, id int64) (*Project, error) {
	return nil, nil
}
func (s *stubProjectRepo) List(ctx context.Context, page, pageSize int, language string, date string) ([]*Project, int64, error) {
	return nil, 0, nil
}
func (s *stubProjectRepo) ListLanguages(ctx context.Context) ([]string, error) {
	return nil, nil
}
func (s *stubProjectRepo) BatchUpsert(ctx context.Context, projects []*Project) error {
	return nil
}
func (s *stubProjectRepo) IsEmpty(ctx context.Context) (bool, error) {
	return false, nil
}
func (s *stubProjectRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (s *stubProjectRepo) CountCollectedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (s *stubProjectRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

// ListByDate is the method under test. If ProjectRepository does not declare
// it, the compile-time assertion below fails.
func (s *stubProjectRepo) ListByDate(ctx context.Context, date string, limit int) ([]*Project, error) {
	return s.listByDateFn(ctx, date, limit)
}

var _ ProjectRepository = (*stubProjectRepo)(nil)

// callProjectListByDate invokes ListByDate through the ProjectRepository
// interface. If the interface does not declare ListByDate, this helper fails
// to compile.
func callProjectListByDate(ctx context.Context, r ProjectRepository, date string, limit int) ([]*Project, error) {
	return r.ListByDate(ctx, date, limit)
}

// TestProjectRepository_ListByDatePropagates verifies the documented signature
// passes through (ctx, date, limit) and surfaces errors. The call goes
// through the interface, not the concrete stub, so the interface itself must
// declare ListByDate. Note: Project's ListByDate does NOT take a source filter
// (vs. Article's which does).
func TestProjectRepository_ListByDatePropagates(t *testing.T) {
	wantErr := errors.New("query failed")
	repo := &stubProjectRepo{
		listByDateFn: func(ctx context.Context, date string, limit int) ([]*Project, error) {
			if date != "2026-07-25" {
				t.Errorf("date = %q, want 2026-07-25", date)
			}
			if limit != 30 {
				t.Errorf("limit = %d, want 30", limit)
			}
			return nil, wantErr
		},
	}
	_, err := callProjectListByDate(context.Background(), repo, "2026-07-25", 30)
	if !errors.Is(err, wantErr) {
		t.Errorf("got err %v, want %v", err, wantErr)
	}
}
