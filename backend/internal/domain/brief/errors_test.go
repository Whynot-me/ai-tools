package brief

import (
	"errors"
	"testing"
)

// TestErrorSentinels_ExistAndDistinct verifies each error sentinel variable is
// non-nil and wraps a non-empty message. These sentinels are part of the public
// domain contract — application/interface layers will use errors.Is to detect
// them. If any of them is removed or renamed, this test fails to compile.
func TestErrorSentinels_ExistAndDistinct(t *testing.T) {
	sentinels := []struct {
		name string
		err  error
		want string
	}{
		{"ErrBriefInProgress", ErrBriefInProgress, "brief generation already in progress"},
		{"ErrBriefNotFound", ErrBriefNotFound, "brief not found"},
		{"ErrLLMNotConfigured", ErrLLMNotConfigured, "LLM is not configured"},
		{"ErrNoDataForDate", ErrNoDataForDate, "no content data for the specified date"},
	}

	for _, s := range sentinels {
		t.Run(s.name, func(t *testing.T) {
			if s.err == nil {
				t.Fatalf("%s must not be nil", s.name)
			}
			if s.err.Error() != s.want {
				t.Errorf("%s message = %q, want %q", s.name, s.err.Error(), s.want)
			}
		})
	}
}

// TestErrorSentinels_IsCompatible verifies errors.Is works for wrapped errors.
// Application layer wraps these with fmt.Errorf("...: %w", brief.ErrXxx) and
// must be able to detect them.
func TestErrorSentinels_IsCompatible(t *testing.T) {
	wrapped := errors.Join(errors.New("context"), ErrBriefNotFound)
	if !errors.Is(wrapped, ErrBriefNotFound) {
		t.Errorf("errors.Is should detect ErrBriefNotFound in wrapped chain")
	}
}
