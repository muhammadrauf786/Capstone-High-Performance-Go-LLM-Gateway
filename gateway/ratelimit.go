package gateway

import (
	"sync"
	"time"
)

// TokenBucket represents a simple thread-safe rate limiter.
type TokenBucket struct {
	capacity  int
	tokens    int
	rate      time.Duration
	lastCheck time.Time
	mu        sync.Mutex
}

// NewTokenBucket creates a new token bucket.
func NewTokenBucket(capacity int, rate time.Duration) *TokenBucket {
	return &TokenBucket{
		capacity:  capacity,
		tokens:    capacity,
		rate:      rate,
		lastCheck: time.Now(),
	}
}

// Allow checks if a request is allowed by the rate limiter.
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastCheck)

	// Refill tokens based on elapsed time and rate
	tokensToAdd := int(elapsed / tb.rate)
	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastCheck = now
	}

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}

// IPRateLimiter manages rate limiters for different IP addresses.
type IPRateLimiter struct {
	limiters map[string]*TokenBucket
	capacity int
	rate     time.Duration
	mu       sync.RWMutex
}

// NewIPRateLimiter creates a new IP rate limiter manager.
func NewIPRateLimiter(capacity int, rate time.Duration) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*TokenBucket),
		capacity: capacity,
		rate:     rate,
	}
}

// GetLimiter returns the rate limiter for the given IP address.
func (i *IPRateLimiter) GetLimiter(ip string) *TokenBucket {
	i.mu.RLock()
	limiter, exists := i.limiters[ip]
	i.mu.RUnlock()

	if !exists {
		i.mu.Lock()
		limiter, exists = i.limiters[ip]
		if !exists {
			limiter = NewTokenBucket(i.capacity, i.rate)
			i.limiters[ip] = limiter
		}
		i.mu.Unlock()
	}

	return limiter
}
