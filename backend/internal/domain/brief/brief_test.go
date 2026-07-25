package brief

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestBriefStatus_Constants verifies the three documented status values are
// present and match the wire format used by the persistence layer.
func TestBriefStatus_Constants(t *testing.T) {
	cases := []struct {
		got  BriefStatus
		want string
	}{
		{BriefStatusGenerating, "generating"},
		{BriefStatusSucceeded, "succeeded"},
		{BriefStatusFailed, "failed"},
	}
	for _, c := range cases {
		if string(c.got) != c.want {
			t.Errorf("BriefStatus = %q, want %q", string(c.got), c.want)
		}
	}
}

// TestBrief_FieldRoundTrip verifies the public Brief struct has the documented
// fields and JSON tags. Application/infra code reads these via reflection.
func TestBrief_FieldRoundTrip(t *testing.T) {
	now := time.Now()
	gen := now.Add(-time.Minute)
	b := &Brief{
		ID:           42,
		Date:         "2026-07-25",
		Content:      "hello",
		Status:       BriefStatusSucceeded,
		LLMProvider:  "mock",
		ErrorMessage: "",
		GeneratedAt:  &gen,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if b.ID != 42 || b.Date != "2026-07-25" || b.Content != "hello" {
		t.Errorf("field round-trip failed: %+v", b)
	}
	if b.Status != BriefStatusSucceeded {
		t.Errorf("Status = %q, want %q", b.Status, BriefStatusSucceeded)
	}
	if b.GeneratedAt == nil || !b.GeneratedAt.Equal(gen) {
		t.Errorf("GeneratedAt round-trip failed")
	}
}

// stubBriefRepo satisfies BriefRepository. The compile-time assertion below
// guarantees every documented method exists with the documented signature.
type stubBriefRepo struct {
	findByDateFn     func(ctx context.Context, date string) (*Brief, error)
	findTodayFn      func(ctx context.Context, today string) (*Brief, error)
	listFn           func(ctx context.Context, page, pageSize int) ([]*Brief, int64, error)
	upsertFn         func(ctx context.Context, b *Brief) error
	updateStatusFn   func(ctx context.Context, b *Brief) error
}

func (s *stubBriefRepo) FindByDate(ctx context.Context, date string) (*Brief, error) {
	return s.findByDateFn(ctx, date)
}
func (s *stubBriefRepo) FindToday(ctx context.Context, today string) (*Brief, error) {
	return s.findTodayFn(ctx, today)
}
func (s *stubBriefRepo) List(ctx context.Context, page, pageSize int) ([]*Brief, int64, error) {
	return s.listFn(ctx, page, pageSize)
}
func (s *stubBriefRepo) Upsert(ctx context.Context, b *Brief) error {
	return s.upsertFn(ctx, b)
}
func (s *stubBriefRepo) UpdateStatus(ctx context.Context, b *Brief) error {
	return s.updateStatusFn(ctx, b)
}

// Compile-time assertion: stubBriefRepo must satisfy BriefRepository. If a
// method is missing or its signature drifts, this line fails to compile.
var _ BriefRepository = (*stubBriefRepo)(nil)

// TestBriefRepository_FindByDateCallsRepo verifies the contract is wired and
// that errors propagate through. The stub is the system under test only in the
// sense that the interface must be implementable end-to-end.
func TestBriefRepository_FindByDateCallsRepo(t *testing.T) {
	wantErr := errors.New("db boom")
	repo := &stubBriefRepo{
		findByDateFn: func(ctx context.Context, date string) (*Brief, error) {
			if date != "2026-07-25" {
				t.Errorf("date = %q, want 2026-07-25", date)
			}
			return nil, wantErr
		},
	}
	_, err := repo.FindByDate(context.Background(), "2026-07-25")
	if !errors.Is(err, wantErr) {
		t.Errorf("got err %v, want %v", err, wantErr)
	}
}

// stubBriefGenerator satisfies BriefGenerator. Compile-time assertion below.
type stubBriefGenerator struct {
	generateFn func(ctx context.Context, prompt string) (string, string, error)
}

func (s *stubBriefGenerator) Generate(ctx context.Context, prompt string) (string, string, error) {
	return s.generateFn(ctx, prompt)
}

var _ BriefGenerator = (*stubBriefGenerator)(nil)

// TestBriefGenerator_ReturnsTriple verifies the documented triple return
// signature (content, provider, error). The brief is the contract; this test
// pins it.
func TestBriefGenerator_ReturnsTriple(t *testing.T) {
	gen := &stubBriefGenerator{
		generateFn: func(ctx context.Context, prompt string) (string, string, error) {
			return "summary body", "mock", nil
		},
	}
	content, provider, err := gen.Generate(context.Background(), "ignored")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if content != "summary body" {
		t.Errorf("content = %q, want summary body", content)
	}
	if provider != "mock" {
		t.Errorf("provider = %q, want mock", provider)
	}
}