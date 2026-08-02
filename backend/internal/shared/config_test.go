package shared

import (
	"testing"
	"time"
)

// TestDefaultConfig_RenamedCollectCronSpec verifies that the renamed
// CollectCronSpec field carries the historical default of "0 9 * * *"
// (the previous CronSpec default). The old CronSpec field must no longer
// exist on Config, so production code that scheduled collection keeps
// firing at the same wall-clock time after the rename.
func TestDefaultConfig_RenamedCollectCronSpec(t *testing.T) {
	cfg := DefaultConfig()
	if got, want := cfg.CollectCronSpec, "0 9 * * *"; got != want {
		t.Errorf("CollectCronSpec = %q, want %q (backward-compat default)", got, want)
	}
}

// TestDefaultConfig_BriefCronSpec verifies the brief cron field default
// is "30 9 * * *" so the daily brief fires 30 minutes after collection.
func TestDefaultConfig_BriefCronSpec(t *testing.T) {
	cfg := DefaultConfig()
	if got, want := cfg.BriefCronSpec, "30 9 * * *"; got != want {
		t.Errorf("BriefCronSpec = %q, want %q", got, want)
	}
}

// TestDefaultConfig_Timezone verifies the configured default timezone is
// Asia/Shanghai. Daily-brief triggers and content "today" semantics depend
// on this being a real IANA zone, not UTC.
func TestDefaultConfig_Timezone(t *testing.T) {
	cfg := DefaultConfig()
	if got, want := cfg.Timezone, "Asia/Shanghai"; got != want {
		t.Errorf("Timezone = %q, want %q", got, want)
	}
}

// TestDefaultConfig_LLMDefaults verifies the OpenAI-shaped defaults are
// present so the LLM port can be constructed with only LLM_API_KEY supplied.
// LLMAPIKey itself must default to empty (brief feature is opt-in).
func TestDefaultConfig_LLMDefaults(t *testing.T) {
	cfg := DefaultConfig()

	if got, want := cfg.LLMProvider, "openai"; got != want {
		t.Errorf("LLMProvider = %q, want %q", got, want)
	}
	if got, want := cfg.LLMBaseURL, "https://api.openai.com"; got != want {
		t.Errorf("LLMBaseURL = %q, want %q", got, want)
	}
	if got, want := cfg.LLMModel, "gpt-4o-mini"; got != want {
		t.Errorf("LLMModel = %q, want %q", got, want)
	}
	if got, want := cfg.LLMTimeout, 60*time.Second; got != want {
		t.Errorf("LLMTimeout = %v, want %v", got, want)
	}
	if cfg.LLMAPIKey != "" {
		t.Errorf("LLMAPIKey = %q, want empty (brief feature must be opt-in)", cfg.LLMAPIKey)
	}
}

// TestDefaultConfig_ExistingFieldsUnchanged verifies the historical
// defaults for DSN, ListenAddr, AdminToken, NewsAPIKey, retention, and
// the four collector timeouts are preserved so this rename + add-fields
// change is non-breaking for already-running deployments.
func TestDefaultConfig_ExistingFieldsUnchanged(t *testing.T) {
	cfg := DefaultConfig()

	if got, want := cfg.DSN, "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable"; got != want {
		t.Errorf("DSN = %q, want %q", got, want)
	}
	if got, want := cfg.ListenAddr, ":8088"; got != want {
		t.Errorf("ListenAddr = %q, want %q", got, want)
	}
	if cfg.AdminToken != "" {
		t.Errorf("AdminToken = %q, want empty", cfg.AdminToken)
	}
	if cfg.NewsAPIKey != "" {
		t.Errorf("NewsAPIKey = %q, want empty", cfg.NewsAPIKey)
	}
	if got, want := cfg.DataRetentionDays, 30; got != want {
		t.Errorf("DataRetentionDays = %d, want %d", got, want)
	}
	if got, want := cfg.NewsAPITimeout, 30*time.Second; got != want {
		t.Errorf("NewsAPITimeout = %v, want %v", got, want)
	}
	if got, want := cfg.HNTimeout, 30*time.Second; got != want {
		t.Errorf("HNTimeout = %v, want %v", got, want)
	}
	if got, want := cfg.ArXivTimeout, 60*time.Second; got != want {
		t.Errorf("ArXivTimeout = %v, want %v", got, want)
	}
	if got, want := cfg.GitHubTimeout, 30*time.Second; got != want {
		t.Errorf("GitHubTimeout = %v, want %v", got, want)
	}
	if cfg.GitHubUserAgent == "" {
		t.Error("GitHubUserAgent is empty, want non-empty UA string")
	}
}

// TestDefaultConfig_RateLimitDisabled verifies the rate-limit fields default
// to zero so the feature is opt-in: without RATE_LIMIT_RATE the middleware
// stays a no-op and public endpoints behave exactly as before.
func TestDefaultConfig_RateLimitDisabled(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 (disabled)", cfg.RateLimitRate)
	}
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (disabled)", cfg.RateLimitBurst)
	}
}
