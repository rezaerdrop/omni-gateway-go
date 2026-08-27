package limiter

import (
	"sync"
	"time"
)

// TokenBucket represents an in-memory thread-safe rate limiter.
type TokenBucket struct {
	rate       float64 // tokens added per second
	capacity   float64 // max token capacity (burst)
	tokens     float64
	lastRefill time.Time
	mu         sync.Mutex
}

// NewTokenBucket creates a new TokenBucket limiter.
func NewTokenBucket(rate float64, capacity float64) *TokenBucket {
	return &TokenBucket{
		rate:       rate,
		capacity:   capacity,
		tokens:     capacity,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed and consumes 1 token.
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.lastRefill = now

	// Refill tokens
	tb.tokens += elapsed * tb.rate
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}

	if tb.tokens >= 1.0 {
		tb.tokens -= 1.0
		return true
	}

	return false
}

// IPRateLimiter manages per-IP rate limiting buckets with automatic cleanup.
type IPRateLimiter struct {
	mu       sync.RWMutex
	limiters map[string]*TokenBucket
	rate     float64
	capacity float64
}

func NewIPRateLimiter(rate float64, capacity float64) *IPRateLimiter {
	limiter := &IPRateLimiter{
		limiters: make(map[string]*TokenBucket),
		rate:     rate,
		capacity: capacity,
	}

	// Periodic cleanup every 10 minutes
	go limiter.cleanupRoutine()
	return limiter
}

func (i *IPRateLimiter) GetLimiter(ip string) *TokenBucket {
	i.mu.RLock()
	limiter, exists := i.limiters[ip]
	i.mu.RUnlock()

	if exists {
		return limiter
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	// Double check
	if limiter, exists := i.limiters[ip]; exists {
		return limiter
	}

	limiter = NewTokenBucket(i.rate, i.capacity)
	i.limiters[ip] = limiter
	return limiter
}

func (i *IPRateLimiter) cleanupRoutine() {
	ticker := time.NewTicker(10 * time.Minute)
	for range ticker.C {
		i.mu.Lock()
		// Reset if map gets too large
		if len(i.limiters) > 100000 {
			i.limiters = make(map[string]*TokenBucket)
		}
		i.mu.Unlock()
	}
}
