package shared

import "time"

// Config 应用配置
type Config struct {
	DSN               string
	ListenAddr        string
	CollectCronSpec   string // 重命名自 CronSpec；旧名 CRON_SPEC 仍受支持
	BriefCronSpec     string // 简报触发 cron，默认 "30 9 * * *"
	AdminToken        string
	NewsAPIKey        string
	DataRetentionDays int
	RateLimitRate     float64       // 令牌补充速率（请求/秒）；≤0 或未设置 → 限流关闭
	RateLimitBurst    int           // 桶容量（大小）；未设置时取 rate 四舍五入，最小 1
	Timezone          string        // IANA 时区，默认 "Asia/Shanghai"
	LLMProvider       string        // LLM 提供方，如 "openai"
	LLMAPIKey         string        // 简报功能开关：空时简报禁用
	LLMBaseURL        string        // 默认 "https://api.openai.com"
	LLMModel          string        // 默认 "gpt-4o-mini"
	LLMTimeout        time.Duration // 默认 60s
	NewsAPITimeout    time.Duration
	HNTimeout         time.Duration
	ArXivTimeout      time.Duration
	GitHubTimeout     time.Duration
	GitHubUserAgent   string
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		DSN:               "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable",
		ListenAddr:        ":8088",
		CollectCronSpec:   "0 9 * * *",
		BriefCronSpec:     "30 9 * * *",
		AdminToken:        "",
		NewsAPIKey:        "",
		DataRetentionDays: 30,
		RateLimitRate:     0, // 默认关闭，需显式配置 RATE_LIMIT_RATE 启用
		RateLimitBurst:    0, // 默认 0，中间件构造时回退为 rate 四舍五入（最小 1）
		Timezone:          "Asia/Shanghai",
		LLMProvider:       "openai",
		LLMBaseURL:        "https://api.openai.com",
		LLMModel:          "gpt-4o-mini",
		LLMTimeout:        60 * time.Second,
		NewsAPITimeout:    30 * time.Second,
		HNTimeout:         30 * time.Second,
		ArXivTimeout:      60 * time.Second,
		GitHubTimeout:     30 * time.Second,
		GitHubUserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}
