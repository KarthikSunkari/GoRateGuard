// Package limiter defines the RateLimiter interface and provides
// three implementations: token bucket, sliding window, and fixed window.
package limiter

import "time"

// RateLimiter is the common interface for all rate limiting strategies.
// Implementations must be safe for concurrent use.
type RateLimiter interface {
	// Allow checks whether a request identified by key should be allowed.
	// If the request is denied, retryAfter indicates how long the caller
	// should wait before retrying.
	Allow(key string) (allowed bool, retryAfter time.Duration)
}
