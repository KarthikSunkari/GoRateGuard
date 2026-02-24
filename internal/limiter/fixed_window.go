package limiter

import (
	"sync"
	"time"
)

// fixedState holds per-key fixed window state.
type fixedState struct {
	count       int
	windowStart time.Time
}

// FixedWindow implements a fixed window counter rate limiter.
// A simple counter resets at the start of each window period.
type FixedWindow struct {
	maxRequests int
	window      time.Duration
	mu          sync.Mutex
	state       map[string]*fixedState
}

// NewFixedWindow creates a new FixedWindow rate limiter.
// maxRequests is the maximum number of requests per window duration.
func NewFixedWindow(maxRequests int, window time.Duration) *FixedWindow {
	return &FixedWindow{
		maxRequests: maxRequests,
		window:      window,
		state:       make(map[string]*fixedState),
	}
}

// Allow checks whether a request for the given key is allowed.
// If the current window has expired, the counter resets.
func (fw *FixedWindow) Allow(key string) (bool, time.Duration) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	s, exists := fw.state[key]
	if !exists {
		s = &fixedState{
			count:       0,
			windowStart: now,
		}
		fw.state[key] = s
	}

	// Reset if the window has expired.
	if now.Sub(s.windowStart) >= fw.window {
		s.count = 0
		s.windowStart = now
	}

	if s.count < fw.maxRequests {
		s.count++
		return true, 0
	}

	// Calculate retry-after: time until window resets.
	retryAfter := fw.window - now.Sub(s.windowStart)
	if retryAfter < 0 {
		retryAfter = 0
	}
	return false, retryAfter
}
