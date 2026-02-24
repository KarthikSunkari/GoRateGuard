package limiter

import (
	"sync"
	"time"
)

// bucket holds per-key token bucket state.
type bucket struct {
	tokens   float64
	lastTime time.Time
}

// TokenBucket implements a token bucket rate limiter.
// Each key gets its own bucket with a configurable fill rate and burst size.
// Tokens are refilled lazily on each Allow() call — no background goroutine.
type TokenBucket struct {
	rate    float64 // tokens added per second
	burst   float64 // maximum tokens (burst capacity)
	mu      sync.Mutex
	buckets map[string]*bucket
}

// NewTokenBucket creates a new TokenBucket rate limiter.
// rate is tokens per second, burst is the maximum token capacity.
func NewTokenBucket(rate float64, burst int) *TokenBucket {
	return &TokenBucket{
		rate:    rate,
		burst:   float64(burst),
		buckets: make(map[string]*bucket),
	}
}

// Allow checks whether a request for the given key is allowed.
// It lazily refills tokens based on elapsed time since the last request.
func (tb *TokenBucket) Allow(key string) (bool, time.Duration) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	b, exists := tb.buckets[key]
	if !exists {
		b = &bucket{
			tokens:   tb.burst,
			lastTime: now,
		}
		tb.buckets[key] = b
	}

	// Lazily refill tokens based on elapsed time.
	elapsed := now.Sub(b.lastTime).Seconds()
	b.tokens += elapsed * tb.rate
	if b.tokens > tb.burst {
		b.tokens = tb.burst
	}
	b.lastTime = now

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true, 0
	}

	// Calculate how long until one token is available.
	deficit := 1.0 - b.tokens
	retryAfter := time.Duration(deficit / tb.rate * float64(time.Second))
	return false, retryAfter
}
