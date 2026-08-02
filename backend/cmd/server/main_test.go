package main

import (
	"testing"
	"time"

	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

// TestLoadConfig_DefaultValues verifies that with no env vars set,
// loadConfig returns the documented DefaultConfig() values. This is the
// baseline contract — every other test in this file overrides one knob and
// asserts it changed, so we need a known starting point.
func TestLoadConfig_DefaultValues(t *testing.T) {
	// Clear the env vars that loadConfig reads so we get the defaults.
	t.Setenv("COLLECT_CRON_SPEC", "")
	t.Setenv("CRON_SPEC", "")
	t.Setenv("BRIEF_CRON_SPEC", "")
	t.Setenv("TIMEZONE", "")
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("LLM_BASE_URL", "")
	t.Setenv("LLM_MODEL", "")
	t.Setenv("LLM_TIMEOUT", "")
	t.Setenv("RATE_LIMIT_RATE", "")
	t.Setenv("RATE_LIMIT_BURST", "")

	cfg := loadConfig()

	want := shared.DefaultConfig()
	if cfg.CollectCronSpec != want.CollectCronSpec {
		t.Errorf("CollectCronSpec = %q, want default %q", cfg.CollectCronSpec, want.CollectCronSpec)
	}
	if cfg.BriefCronSpec != want.BriefCronSpec {
		t.Errorf("BriefCronSpec = %q, want default %q", cfg.BriefCronSpec, want.BriefCronSpec)
	}
	if cfg.Timezone != want.Timezone {
		t.Errorf("Timezone = %q, want default %q", cfg.Timezone, want.Timezone)
	}
	if cfg.LLMProvider != want.LLMProvider {
		t.Errorf("LLMProvider = %q, want default %q", cfg.LLMProvider, want.LLMProvider)
	}
	if cfg.LLMBaseURL != want.LLMBaseURL {
		t.Errorf("LLMBaseURL = %q, want default %q", cfg.LLMBaseURL, want.LLMBaseURL)
	}
	if cfg.LLMModel != want.LLMModel {
		t.Errorf("LLMModel = %q, want default %q", cfg.LLMModel, want.LLMModel)
	}
	if cfg.LLMTimeout != want.LLMTimeout {
		t.Errorf("LLMTimeout = %v, want default %v", cfg.LLMTimeout, want.LLMTimeout)
	}
	if cfg.LLMAPIKey != "" {
		t.Errorf("LLMAPIKey = %q, want empty", cfg.LLMAPIKey)
	}
	if cfg.RateLimitRate != want.RateLimitRate {
		t.Errorf("RateLimitRate = %v, want default %v", cfg.RateLimitRate, want.RateLimitRate)
	}
	if cfg.RateLimitBurst != want.RateLimitBurst {
		t.Errorf("RateLimitBurst = %d, want default %d", cfg.RateLimitBurst, want.RateLimitBurst)
	}
}

// TestLoadConfig_CollectCronSpec verifies the renamed COLLECT_CRON_SPEC
// env var overrides the collect schedule.
func TestLoadConfig_CollectCronSpec(t *testing.T) {
	t.Setenv("COLLECT_CRON_SPEC", "15 * * * *")
	t.Setenv("CRON_SPEC", "") // ensure legacy doesn't shadow

	cfg := loadConfig()
	if got, want := cfg.CollectCronSpec, "15 * * * *"; got != want {
		t.Errorf("CollectCronSpec = %q, want %q", got, want)
	}
}

// TestLoadConfig_CollectCronSpecLegacyFallback verifies that CRON_SPEC is
// still honored when COLLECT_CRON_SPEC is unset. Backward compatibility —
// existing deployments that only set CRON_SPEC must keep working.
func TestLoadConfig_CollectCronSpecLegacyFallback(t *testing.T) {
	t.Setenv("COLLECT_CRON_SPEC", "")
	t.Setenv("CRON_SPEC", "0 8 * * *")

	cfg := loadConfig()
	if got, want := cfg.CollectCronSpec, "0 8 * * *"; got != want {
		t.Errorf("CollectCronSpec = %q, want %q (legacy CRON_SPEC fallback)", got, want)
	}
}

// TestLoadConfig_BriefCronSpec verifies BRIEF_CRON_SPEC overrides the
// daily-brief schedule.
func TestLoadConfig_BriefCronSpec(t *testing.T) {
	t.Setenv("BRIEF_CRON_SPEC", "0 10 * * *")

	cfg := loadConfig()
	if got, want := cfg.BriefCronSpec, "0 10 * * *"; got != want {
		t.Errorf("BriefCronSpec = %q, want %q", got, want)
	}
}

// TestLoadConfig_Timezone verifies TIMEZONE overrides the configured zone.
func TestLoadConfig_Timezone(t *testing.T) {
	t.Setenv("TIMEZONE", "America/New_York")

	cfg := loadConfig()
	if got, want := cfg.Timezone, "America/New_York"; got != want {
		t.Errorf("Timezone = %q, want %q", got, want)
	}
}

// TestLoadConfig_LLMAPIKey verifies LLM_API_KEY populates the LLMAPIKey
// field. Without this, the brief feature stays opt-in and disabled.
func TestLoadConfig_LLMAPIKey(t *testing.T) {
	t.Setenv("LLM_API_KEY", "sk-test-123")

	cfg := loadConfig()
	if got, want := cfg.LLMAPIKey, "sk-test-123"; got != want {
		t.Errorf("LLMAPIKey = %q, want %q", got, want)
	}
}

// TestLoadConfig_LLMBaseURL verifies LLM_BASE_URL overrides the OpenAI
// endpoint (useful for Azure / proxy deployments).
func TestLoadConfig_LLMBaseURL(t *testing.T) {
	t.Setenv("LLM_BASE_URL", "https://api.example.com/v1")

	cfg := loadConfig()
	if got, want := cfg.LLMBaseURL, "https://api.example.com/v1"; got != want {
		t.Errorf("LLMBaseURL = %q, want %q", got, want)
	}
}

// TestLoadConfig_LLMModel verifies LLM_MODEL overrides the model name.
func TestLoadConfig_LLMModel(t *testing.T) {
	t.Setenv("LLM_MODEL", "gpt-4o")

	cfg := loadConfig()
	if got, want := cfg.LLMModel, "gpt-4o"; got != want {
		t.Errorf("LLMModel = %q, want %q", got, want)
	}
}

// TestLoadConfig_LLMTimeout verifies LLM_TIMEOUT is parsed as a
// time.Duration and overrides the 60s default.
func TestLoadConfig_LLMTimeout(t *testing.T) {
	t.Setenv("LLM_TIMEOUT", "30s")

	cfg := loadConfig()
	if got, want := cfg.LLMTimeout, 30*time.Second; got != want {
		t.Errorf("LLMTimeout = %v, want %v", got, want)
	}
}

// TestLoadConfig_LLMTimeoutInvalid verifies an unparseable LLM_TIMEOUT
// is ignored (the default stands) — loadConfig must not panic or zero-out
// the field on garbage input.
func TestLoadConfig_LLMTimeoutInvalid(t *testing.T) {
	t.Setenv("LLM_TIMEOUT", "not-a-duration")

	cfg := loadConfig()
	if cfg.LLMTimeout != 60*time.Second {
		t.Errorf("LLMTimeout = %v, want default 60s when env is garbage", cfg.LLMTimeout)
	}
}

// TestLoadConfig_RateLimitRate verifies RATE_LIMIT_RATE enables rate limiting.
func TestLoadConfig_RateLimitRate(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")

	cfg := loadConfig()
	if got, want := cfg.RateLimitRate, 10.0; got != want {
		t.Errorf("RateLimitRate = %v, want %v", got, want)
	}
}

// TestLoadConfig_RateLimitRateZero verifies RATE_LIMIT_RATE=0 disables
// rate limiting (field stays 0).
func TestLoadConfig_RateLimitRateZero(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "0")

	cfg := loadConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 when RATE=0", cfg.RateLimitRate)
	}
}

// TestLoadConfig_RateLimitRateInvalid verifies a non-numeric RATE_LIMIT_RATE
// is treated as disabled (0), never panics.
func TestLoadConfig_RateLimitRateInvalid(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "abc")

	cfg := loadConfig()
	if cfg.RateLimitRate != 0 {
		t.Errorf("RateLimitRate = %v, want 0 when RATE is non-numeric", cfg.RateLimitRate)
	}
}

// TestLoadConfig_RateLimitBurst verifies RATE_LIMIT_BURST overrides the bucket size.
func TestLoadConfig_RateLimitBurst(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "5")

	cfg := loadConfig()
	if got, want := cfg.RateLimitBurst, 5; got != want {
		t.Errorf("RateLimitBurst = %d, want %d", got, want)
	}
}

// TestLoadConfig_RateLimitBurstInvalid verifies a non-numeric RATE_LIMIT_BURST
// falls back to 0 (the middleware computes the default bucket size from rate).
func TestLoadConfig_RateLimitBurstInvalid(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "abc")

	cfg := loadConfig()
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (fallback) when BURST is non-numeric", cfg.RateLimitBurst)
	}
}

// TestLoadConfig_RateLimitBurstNonPositive verifies a non-positive
// RATE_LIMIT_BURST falls back to 0 (the middleware computes the default).
func TestLoadConfig_RateLimitBurstNonPositive(t *testing.T) {
	t.Setenv("RATE_LIMIT_RATE", "10")
	t.Setenv("RATE_LIMIT_BURST", "-1")

	cfg := loadConfig()
	if cfg.RateLimitBurst != 0 {
		t.Errorf("RateLimitBurst = %d, want 0 (fallback) when BURST <= 0", cfg.RateLimitBurst)
	}
}
