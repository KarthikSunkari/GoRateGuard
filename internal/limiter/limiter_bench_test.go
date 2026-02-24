package limiter

import (
	"fmt"
	"testing"
	"time"
)

// --- Token Bucket Benchmarks ---

func BenchmarkTokenBucket(b *testing.B) {
	tb := NewTokenBucket(1000000, 1000000) // very high limits to avoid blocking
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tb.Allow("client1")
	}
}

func BenchmarkTokenBucket_Parallel(b *testing.B) {
	tb := NewTokenBucket(1000000, 1000000)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			tb.Allow(fmt.Sprintf("client%d", i%100))
			i++
		}
	})
}

// --- Sliding Window Benchmarks ---

func BenchmarkSlidingWindow(b *testing.B) {
	sw := NewSlidingWindow(1000000, 60*time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sw.Allow("client1")
	}
}

func BenchmarkSlidingWindow_Parallel(b *testing.B) {
	sw := NewSlidingWindow(1000000, 60*time.Second)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			sw.Allow(fmt.Sprintf("client%d", i%100))
			i++
		}
	})
}

// --- Fixed Window Benchmarks ---

func BenchmarkFixedWindow(b *testing.B) {
	fw := NewFixedWindow(1000000, 60*time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fw.Allow("client1")
	}
}

func BenchmarkFixedWindow_Parallel(b *testing.B) {
	fw := NewFixedWindow(1000000, 60*time.Second)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			fw.Allow(fmt.Sprintf("client%d", i%100))
			i++
		}
	})
}
