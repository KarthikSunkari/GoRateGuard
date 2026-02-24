package limiter

import (
	"testing"
	"time"
)

// --- Token Bucket Tests ---

func TestTokenBucket_AllowsBurst(t *testing.T) {
	tb := NewTokenBucket(10, 5) // 10 tokens/sec, burst of 5

	for i := 0; i < 5; i++ {
		allowed, _ := tb.Allow("client1")
		if !allowed {
			t.Fatalf("request %d should have been allowed (burst capacity)", i+1)
		}
	}
}

func TestTokenBucket_DeniesAfterBurst(t *testing.T) {
	tb := NewTokenBucket(10, 5)

	// Exhaust the burst.
	for i := 0; i < 5; i++ {
		tb.Allow("client1")
	}

	allowed, retryAfter := tb.Allow("client1")
	if allowed {
		t.Fatal("request should have been denied after burst is exhausted")
	}
	if retryAfter <= 0 {
		t.Fatal("retryAfter should be positive when denied")
	}
}

func TestTokenBucket_RefillsOverTime(t *testing.T) {
	tb := NewTokenBucket(100, 5) // 100 tokens/sec, burst of 5

	// Exhaust the burst.
	for i := 0; i < 5; i++ {
		tb.Allow("client1")
	}

	// Wait for refill (at 100/sec, 1 token in 10ms).
	time.Sleep(20 * time.Millisecond)

	allowed, _ := tb.Allow("client1")
	if !allowed {
		t.Fatal("request should be allowed after token refill")
	}
}

func TestTokenBucket_RetryAfterIsReasonable(t *testing.T) {
	tb := NewTokenBucket(10, 1) // 10 tokens/sec, burst of 1

	tb.Allow("client1") // consume the only token

	_, retryAfter := tb.Allow("client1")
	// At 10 tokens/sec, should be ~100ms.
	if retryAfter < 50*time.Millisecond || retryAfter > 200*time.Millisecond {
		t.Fatalf("retryAfter should be around 100ms, got %v", retryAfter)
	}
}

func TestTokenBucket_PerKeyIsolation(t *testing.T) {
	tb := NewTokenBucket(10, 1)

	tb.Allow("client1") // exhaust client1

	allowed, _ := tb.Allow("client2")
	if !allowed {
		t.Fatal("client2 should not be affected by client1's usage")
	}
}

// --- Sliding Window Tests ---

func TestSlidingWindow_AllowsUpToLimit(t *testing.T) {
	sw := NewSlidingWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		allowed, _ := sw.Allow("client1")
		if !allowed {
			t.Fatalf("request %d should have been allowed", i+1)
		}
	}
}

func TestSlidingWindow_DeniesOverLimit(t *testing.T) {
	sw := NewSlidingWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		sw.Allow("client1")
	}

	allowed, retryAfter := sw.Allow("client1")
	if allowed {
		t.Fatal("request should be denied when over limit")
	}
	if retryAfter <= 0 {
		t.Fatal("retryAfter should be positive when denied")
	}
}

func TestSlidingWindow_SlidesOverTime(t *testing.T) {
	sw := NewSlidingWindow(5, 200*time.Millisecond)

	// Fill the window.
	for i := 0; i < 5; i++ {
		sw.Allow("client1")
	}

	// Wait for the window to slide past.
	time.Sleep(250 * time.Millisecond)

	allowed, _ := sw.Allow("client1")
	if !allowed {
		t.Fatal("request should be allowed after window slides")
	}
}

func TestSlidingWindow_RetryAfterIsReasonable(t *testing.T) {
	sw := NewSlidingWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		sw.Allow("client1")
	}

	_, retryAfter := sw.Allow("client1")
	// Retry-after should be within the window duration (with small tolerance for slot rounding).
	if retryAfter <= 0 || retryAfter > 1100*time.Millisecond {
		t.Fatalf("retryAfter should be between 0 and ~1s, got %v", retryAfter)
	}
}

// --- Fixed Window Tests ---

func TestFixedWindow_AllowsUpToLimit(t *testing.T) {
	fw := NewFixedWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		allowed, _ := fw.Allow("client1")
		if !allowed {
			t.Fatalf("request %d should have been allowed", i+1)
		}
	}
}

func TestFixedWindow_DeniesOverLimit(t *testing.T) {
	fw := NewFixedWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		fw.Allow("client1")
	}

	allowed, retryAfter := fw.Allow("client1")
	if allowed {
		t.Fatal("request should be denied when over limit")
	}
	if retryAfter <= 0 {
		t.Fatal("retryAfter should be positive when denied")
	}
}

func TestFixedWindow_ResetsAfterWindow(t *testing.T) {
	fw := NewFixedWindow(5, 200*time.Millisecond)

	for i := 0; i < 5; i++ {
		fw.Allow("client1")
	}

	// Wait for the window to reset.
	time.Sleep(250 * time.Millisecond)

	allowed, _ := fw.Allow("client1")
	if !allowed {
		t.Fatal("request should be allowed after window resets")
	}
}

func TestFixedWindow_RetryAfterIsReasonable(t *testing.T) {
	fw := NewFixedWindow(5, 1*time.Second)

	for i := 0; i < 5; i++ {
		fw.Allow("client1")
	}

	_, retryAfter := fw.Allow("client1")
	if retryAfter <= 0 || retryAfter > 1*time.Second {
		t.Fatalf("retryAfter should be between 0 and 1s, got %v", retryAfter)
	}
}

func TestFixedWindow_PerKeyIsolation(t *testing.T) {
	fw := NewFixedWindow(1, 1*time.Second)

	fw.Allow("client1") // exhaust client1

	allowed, _ := fw.Allow("client2")
	if !allowed {
		t.Fatal("client2 should not be affected by client1's usage")
	}
}
