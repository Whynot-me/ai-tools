package content

import (
	"context"
	"errors"
	"testing"
	"time"
)

// stubArticleRepo satisfies ArticleRepository. The compile-time assertion
// below pins the full method set including ListByDate. If ListByDate is missing
// or its signature changes, this file fails to compile.
type stubArticleRepo struct {
	listByDateFn func(ctx context.Context, source string, date string, limit int) ([]*Article, error)
}

func (s *stubArticleRepo) FindByID(ctx context.Context, id int64) (*Article, error) {
	return nil, nil
}
func (s *stubArticleRepo) List(ctx context.Context, page, pageSize int, source string) ([]*Article, int64, error) {
	return nil, 0, nil
}
func (s *stubArticleRepo) BatchUpsert(ctx context.Context, articles []*Article) error {
	return nil
}
func (s *stubArticleRepo) IsEmpty(ctx context.Context) (bool, error) {
	return false, nil
}
func (s *stubArticleRepo) CountAll(ctx context.Context) (int64, error) {
	return 0, nil
}
func (s *stubArticleRepo) CountPublishedToday(ctx context.Context) (int64, error) {
	return 0, nil
}
func (s *stubArticleRepo) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	return nil
}

// ListByDate is the method under test. If ArticleRepository does not declare
// it, the compile-time assertion below fails.
func (s *stubArticleRepo) ListByDate(ctx context.Context, source string, date string, limit int) ([]*Article, error) {
	return s.listByDateFn(ctx, source, date, limit)
}

var _ ArticleRepository = (*stubArticleRepo)(nil)

// callArticleListByDate invokes ListByDate through the ArticleRepository
// interface. If the interface does not declare ListByDate, this helper fails to
// compile and the assertion below it fails.
func callArticleListByDate(ctx context.Context, r ArticleRepository, source, date string, limit int) ([]*Article, error) {
	return r.ListByDate(ctx, source, date, limit)
}

// TestArticleRepository_ListByDatePropagates verifies the documented signature
// passes through (ctx, source, date, limit) and surfaces errors. The call goes
// through the interface, not the concrete stub, so the interface itself must
// declare ListByDate.
func TestArticleRepository_ListByDatePropagates(t *testing.T) {
	wantErr := errors.New("query failed")
	repo := &stubArticleRepo{
		listByDateFn: func(ctx context.Context, source string, date string, limit int) ([]*Article, error) {
			if source != "arxiv" {
				t.Errorf("source = %q, want arxiv", source)
			}
			if date != "2026-07-25" {
				t.Errorf("date = %q, want 2026-07-25", date)
			}
			if limit != 50 {
				t.Errorf("limit = %d, want 50", limit)
			}
			return nil, wantErr
		},
	}
	_, err := callArticleListByDate(context.Background(), repo, "arxiv", "2026-07-25", 50)
	if !errors.Is(err, wantErr) {
		t.Errorf("got err %v, want %v", err, wantErr)
	}
}
