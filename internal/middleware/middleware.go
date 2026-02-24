// Package middleware provides HTTP middleware for rate limiting.
package middleware

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/karthikSunkari/GoRateGuard/internal/limiter"
)

// rateLimitResponse is the JSON body returned when a request is rate limited.
type rateLimitResponse struct {
	Error      string  `json:"error"`
	RetryAfter float64 `json:"retry_after"`
}

// EndpointLimiter pairs a path pattern with its rate limiter.
type EndpointLimiter struct {
	Path    string
	Limiter limiter.RateLimiter
}

// RateLimitMiddleware returns an HTTP handler that applies rate limiting
// based on per-endpoint rules. If no endpoint matches, the default limiter is used.
// The rate limit key is constructed from the client IP and request path.
func RateLimitMiddleware(
	endpoints []EndpointLimiter,
	defaultLimiter limiter.RateLimiter,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := extractClientIP(r)
		path := r.URL.Path

		// Find matching endpoint limiter.
		rl := defaultLimiter
		for _, ep := range endpoints {
			if strings.HasPrefix(path, ep.Path) {
				rl = ep.Limiter
				break
			}
		}

		// Construct rate limit key from client IP and path.
		key := clientIP + ":" + path

		allowed, retryAfter := rl.Allow(key)
		if !allowed {
			retrySeconds := retryAfter.Seconds()
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retrySeconds))
			w.WriteHeader(http.StatusTooManyRequests)

			resp := rateLimitResponse{
				Error:      "rate limit exceeded",
				RetryAfter: retrySeconds,
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// extractClientIP returns the client's IP address, preferring
// the X-Forwarded-For header for proxied requests.
func extractClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the chain (original client).
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		if ip != "" {
			return ip
		}
	}

	// Fall back to RemoteAddr.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
