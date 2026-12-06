package middlewares

import (
	"net/http"
	"time"

	"github.com/dracory/auth/internal/helpers"
	"github.com/dracory/auth/utils"
)

// RateLimiter is the minimal rate-limiting contract used by
// RateLimitMiddleware. *utils.InMemoryRateLimiter implements it.
type RateLimiter interface {
	Check(ip string, endpoint string) utils.RateLimitResult
}

// RateLimitOptions configures RateLimitMiddleware.
type RateLimitOptions struct {
	// Endpoint is the stable bucket name. When empty, the request URL path is
	// used. Prefer explicit endpoint names for auth routes so incidental path
	// normalization differences do not split buckets.
	Endpoint string

	// ClientIP resolves the client IP. When nil, the middleware uses
	// RemoteAddr and deliberately ignores client-controlled forwarding
	// headers. Behind a trusted proxy, supply a resolver that understands
	// that proxy chain.
	ClientIP func(r *http.Request) string

	// OnRateLimit is an optional observability hook called after a request is
	// rejected. It must be safe for concurrent use.
	OnRateLimit func(endpoint string, ip string, retryAfter time.Duration)
}

// RateLimitMiddleware applies endpoint/IP rate limiting to next. A nil
// limiter fails open, matching the package's internal auth-flow behavior;
// production callers should always provide a limiter.
func RateLimitMiddleware(next http.Handler, limiter RateLimiter, endpoint string) http.Handler {
	return RateLimitMiddlewareWithOptions(next, limiter, RateLimitOptions{Endpoint: endpoint})
}

// RateLimitMiddlewareWithOptions applies endpoint/IP rate limiting to next.
// Rejected requests receive the package-standard JSON error, HTTP 429, and a
// correct Retry-After header.
func RateLimitMiddlewareWithOptions(next http.Handler, limiter RateLimiter, options RateLimitOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limiter == nil {
			next.ServeHTTP(w, r)
			return
		}

		endpoint := options.Endpoint
		if endpoint == "" {
			endpoint = r.URL.Path
		}
		clientIP := helpers.GetClientIP
		if options.ClientIP != nil {
			clientIP = options.ClientIP
		}
		ip := clientIP(r)

		result := limiter.Check(ip, endpoint)
		if !result.Allowed {
			if options.OnRateLimit != nil {
				options.OnRateLimit(endpoint, ip, result.RetryAfter)
			}
			helpers.WriteRateLimitResponse(w, r, result.RetryAfter)
			return
		}

		next.ServeHTTP(w, r)
	})
}
