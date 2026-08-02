package http

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Whynot-me/ai-tools/backend/internal/interfaces/http/middleware"
	"github.com/Whynot-me/ai-tools/backend/internal/shared"
)

// newRateLimitServer 用完整路由引擎 + 真实 HTTP server 启动被测服务。
// 与 router_test.go 的 newRouterEngine 一致：mock 仓储，无需真实数据库，
// 验证的是 RateLimit 中间件在真实网络请求下的实际效果。
func newRateLimitServer(t *testing.T, cfg *shared.Config) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(newRouterEngine(middleware.RateLimit(cfg)))
	t.Cleanup(srv.Close)
	return srv
}

// e2eRequest 通过真实 HTTP client 发送请求并返回响应，测试结束时自动关闭 body。
func e2eRequest(t *testing.T, client *http.Client, srv *httptest.Server, method, path, authToken string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, nil)
	if err != nil {
		t.Fatalf("构造请求失败: %v", err)
	}
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s 请求失败: %v", method, path, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// TestE2E_RateLimit_Disabled_AllRequestsPass 验证未配置 RATE_LIMIT_RATE（限流关闭）
// 时，即使高频连续请求也全部放行——no-op 中间件在真实链路上的实际效果。
func TestE2E_RateLimit_Disabled_AllRequestsPass(t *testing.T) {
	srv := newRateLimitServer(t, &shared.Config{}) // RateLimitRate = 0
	client := &http.Client{}

	for i := 0; i < 30; i++ {
		resp := e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("未启用限流时第 %d 次请求 = %d, want 200", i+1, resp.StatusCode)
		}
	}
}

// TestE2E_RateLimit_BurstThen429 验证启用限流后，public 接口在桶容量（burst）内的
// 请求放行、超出后立即 429，且 429 携带 Retry-After 头与 {code,message} JSON body。
func TestE2E_RateLimit_BurstThen429(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	srv := newRateLimitServer(t, cfg)
	client := &http.Client{}

	// 前 2 次（burst=2）放行
	for i := 0; i < 2; i++ {
		resp := e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("burst 内第 %d 次请求 = %d, want 200", i+1, resp.StatusCode)
		}
	}

	// 第 3 次超出桶容量 → 429
	resp := e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("第 3 次请求 = %d, want 429", resp.StatusCode)
	}

	// 429 语义：Retry-After = ceil(1/rate) = 1s（rate=10 → ceil(0.1)=1）
	if got := resp.Header.Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want \"1\"（ceil(1/10)）", got)
	}
	// 429 body：统一错误 JSON {code:1003, message}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读取 429 body 失败: %v", err)
	}
	var errResp shared.ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		t.Fatalf("解析 429 body 失败: %v", err)
	}
	if errResp.Code != shared.CodeTooManyRequests {
		t.Errorf("429 body code = %d, want %d", errResp.Code, shared.CodeTooManyRequests)
	}
	if errResp.Message != "请求过于频繁，请稍后重试" {
		t.Errorf("429 body message = %q, want %q", errResp.Message, "请求过于频繁，请稍后重试")
	}
}

// TestE2E_RateLimit_Refill_Recovers 验证令牌桶随时间补充：耗尽后等待 refill 窗口，
// 下一请求重新放行（rate=10/s → 每 100ms 补充 1 个令牌，等待 300ms 必回满）。
func TestE2E_RateLimit_Refill_Recovers(t *testing.T) {
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 2}
	srv := newRateLimitServer(t, cfg)
	client := &http.Client{}

	// 耗尽桶：前 2 次放行 + 第 3 次 429
	for i := 0; i < 3; i++ {
		e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")
	}

	time.Sleep(300 * time.Millisecond) // 补充 3 个令牌，封顶 burst=2

	resp := e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("等待 refill 后请求 = %d, want 200", resp.StatusCode)
	}
}

// TestE2E_RateLimit_AdminAndHealth_Exempt 验证管理接口与健康检查即使限流启用且桶已
// 耗尽也放行（不受限流）：POST /collect、POST /briefs/regenerate、/healthz、/ready。
func TestE2E_RateLimit_AdminAndHealth_Exempt(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "test-token") // AdminAuth 在 Setup 时读取，须先设置
	cfg := &shared.Config{RateLimitRate: 10, RateLimitBurst: 1}
	srv := newRateLimitServer(t, cfg)
	client := &http.Client{}

	// 先耗尽 public 桶
	e2eRequest(t, client, srv, http.MethodGet, "/api/v1/news", "")

	paths := []struct {
		method, path, token string
	}{
		{http.MethodPost, "/api/v1/collect", "test-token"},
		{http.MethodPost, "/api/v1/briefs/regenerate", "test-token"},
		{http.MethodGet, "/healthz", ""},
		{http.MethodGet, "/ready", ""},
	}
	for _, p := range paths {
		for i := 0; i < 5; i++ {
			resp := e2eRequest(t, client, srv, p.method, p.path, p.token)
			if resp.StatusCode == http.StatusTooManyRequests {
				t.Fatalf("%s %s 第 %d 次请求不应被限流 (429)", p.method, p.path, i+1)
			}
		}
	}
}
