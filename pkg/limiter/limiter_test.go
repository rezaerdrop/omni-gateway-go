package limiter

import (
	"testing"
	"time"
)

func TestTokenBucketAllow(t *testing.T) {
	tb := NewTokenBucket(10, 5) // 10 tokens/sec, burst 5

	// First 5 requests should pass immediately
	for i := 0; i < 5; i++ {
		if !tb.Allow() {
			t.Fatalf("Expected token %d to be allowed", i+1)
		}
	}

	// 6th request should fail
	if tb.Allow() {
		t.Fatalf("Expected 6th request to be blocked")
	}

	// Wait 200ms -> should refill ~2 tokens
	time.Sleep(250 * time.Millisecond)
	if !tb.Allow() {
		t.Fatalf("Expected request to be allowed after refill")
	}
}

func BenchmarkTokenBucketAllow(b *testing.B) {
	tb := NewTokenBucket(100000, 100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tb.Allow()
	}
}

func BenchmarkIPRateLimiter(b *testing.B) {
	limiter := NewIPRateLimiter(100000, 100000)
	ip := "192.168.1.100"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tb := limiter.GetLimiter(ip)
		_ = tb.Allow()
	}
}
