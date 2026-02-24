package limiter

import (
	"sync"
	"time"
)

const defaultSubWindows = 10

// windowSlot holds the count for a single sub-window.
type windowSlot struct {
	start time.Time
	count int
}

// slidingState holds per-key sliding window state.
type slidingState struct {
	slots []windowSlot
}

// SlidingWindow implements a sliding window counter rate limiter.
// The window is divided into N sub-windows (default 10). On each Allow() call,
// expired sub-windows are evicted and the current count is recalculated.
type SlidingWindow struct {
	maxRequests int
	window      time.Duration
	subWindows  int
	slotSize    time.Duration
	mu          sync.Mutex
	state       map[string]*slidingState
}

// NewSlidingWindow creates a new SlidingWindow rate limiter.
// maxRequests is the maximum number of requests allowed in the window duration.
func NewSlidingWindow(maxRequests int, window time.Duration) *SlidingWindow {
	subWindows := defaultSubWindows
	return &SlidingWindow{
		maxRequests: maxRequests,
		window:      window,
		subWindows:  subWindows,
		slotSize:    window / time.Duration(subWindows),
		state:       make(map[string]*slidingState),
	}
}

// Allow checks whether a request for the given key is allowed.
// It evicts expired sub-windows and counts requests in the remaining window.
func (sw *SlidingWindow) Allow(key string) (bool, time.Duration) {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	s, exists := sw.state[key]
	if !exists {
		s = &slidingState{}
		sw.state[key] = s
	}

	// Evict expired slots.
	cutoff := now.Add(-sw.window)
	validStart := 0
	for i, slot := range s.slots {
		if slot.start.Add(sw.slotSize).After(cutoff) {
			validStart = i
			break
		}
		// If we get through all slots and none are valid, drop them all.
		if i == len(s.slots)-1 {
			validStart = len(s.slots)
		}
	}
	if validStart > 0 && len(s.slots) > 0 {
		s.slots = s.slots[validStart:]
	}

	// Count total requests across remaining slots.
	total := 0
	for _, slot := range s.slots {
		total += slot.count
	}

	if total >= sw.maxRequests {
		// Calculate retry-after: time until enough requests expire.
		// The oldest slot will expire at oldest.start + slotSize + window from now.
		var retryAfter time.Duration
		if len(s.slots) > 0 {
			oldest := s.slots[0]
			expiry := oldest.start.Add(sw.slotSize).Sub(cutoff)
			if expiry > 0 {
				retryAfter = expiry
			} else {
				retryAfter = sw.slotSize
			}
		} else {
			retryAfter = sw.slotSize
		}
		// Cap retry-after to avoid returning values larger than the window.
		if retryAfter > sw.window {
			retryAfter = sw.window
		}
		return false, retryAfter
	}

	// Find or create the current slot.
	currentSlotStart := now.Truncate(sw.slotSize)
	if len(s.slots) > 0 {
		last := &s.slots[len(s.slots)-1]
		if last.start.Equal(currentSlotStart) {
			last.count++
			return true, 0
		}
	}

	s.slots = append(s.slots, windowSlot{
		start: currentSlotStart,
		count: 1,
	})
	return true, 0
}
