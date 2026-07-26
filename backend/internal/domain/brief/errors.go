package brief

import "errors"

var (
	ErrBriefInProgress  = errors.New("brief generation already in progress")
	ErrBriefNotFound    = errors.New("brief not found")
	ErrLLMNotConfigured = errors.New("LLM is not configured")
	ErrNoDataForDate    = errors.New("no content data for the specified date")
)
