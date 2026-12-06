package middlewares_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dracory/auth/middlewares"
	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
)

func TestRateLimitMiddlewareRejectsWithRetryAfter(t *testing.T) {
	limiter := utils.NewInMemoryRateLimiter(1, time.Minute, 30*time.Second)
	defer limiter.Stop()

	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	})
	handler := middlewares.RateLimitMiddleware(next, limiter, "/api/auth/login")

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/api/auth/login", nil))
	if first.Code != http.StatusNoContent || calls != 1 {
		t.Fatalf("first request failed: status=%d calls=%d", first.Code, calls)
	}

	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/api/auth/login", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", second.Code)
	}
	if second.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
	if second.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON content type, got %q", second.Header().Get("Content-Type"))
	}
	var body struct {
		Status  string         `json:"status"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON body %q: %v", second.Body.String(), err)
	}
	if body.Status != "error" || body.Message != types.MsgTooManyRequests {
		t.Fatalf("unexpected body %#v", body)
	}
	if calls != 1 {
		t.Fatalf("next was called for rejected request: %d", calls)
	}
}

func TestRateLimitMiddlewareEndpointIsolationAndHook(t *testing.T) {
	limiter := utils.NewInMemoryRateLimiter(1, time.Minute, 30*time.Second)
	defer limiter.Stop()

	var hookedEndpoint, hookedIP string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	handler := middlewares.RateLimitMiddlewareWithOptions(next, limiter, middlewares.RateLimitOptions{
		Endpoint: "custom",
		OnRateLimit: func(endpoint string, ip string, retryAfter time.Duration) {
			hookedEndpoint = endpoint
			hookedIP = ip
		},
	})

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/anything", nil))
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, httptest.NewRequest(http.MethodPost, "/anything-else", nil))
	if rejected.Code != http.StatusTooManyRequests {
		t.Fatalf("expected custom endpoint bucket rejection, got %d", rejected.Code)
	}
	if hookedEndpoint != "custom" || hookedIP == "" {
		t.Fatalf("unexpected hook values endpoint=%q ip=%q", hookedEndpoint, hookedIP)
	}
}

func TestRateLimitMiddlewareNilLimiterFailsOpen(t *testing.T) {
	called := false
	handler := middlewares.RateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}), nil, "/x")
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	if !called {
		t.Fatal("expected nil limiter to fail open")
	}
}
