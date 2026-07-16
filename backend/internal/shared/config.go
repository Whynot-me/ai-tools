package shared

import "time"

// Config 应用配置
type Config struct {
	DSN               string
	ListenAddr        string
	CronSpec          string
	AdminToken        string
	NewsAPIKey        string
	DataRetentionDays int
	NewsAPITimeout    time.Duration
	HNTimeout       time.Duration
	ArXivTimeout    time.Duration
	GitHubTimeout   time.Duration
	GitHubUserAgent string
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		DSN:               "host=localhost user=postgres password=postgres dbname=ainews port=5432 sslmode=disable",
		ListenAddr:        ":8080",
		CronSpec:          "0 9 * * *",
		AdminToken:        "",
		NewsAPIKey:        "",
		DataRetentionDays: 30,
		NewsAPITimeout:    30 * time.Second,
		HNTimeout:       30 * time.Second,
		ArXivTimeout:    60 * time.Second,
		GitHubTimeout:   30 * time.Second,
		GitHubUserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}
