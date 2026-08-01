package tests

import (
	"testing"
	"time"

	"github.com/ShahzadSial/llm-gateway/gateway"
)

func TestTokenBucket(t *testing.T) {
	// Capacity of 3, refill 1 token every 100ms
	tb := gateway.NewTokenBucket(3, 100*time.Millisecond)

	// Consume 3 tokens immediately
	if !tb.Allow() {
		t.Errorf("Expected first request to be allowed")
	}
	if !tb.Allow() {
		t.Errorf("Expected second request to be allowed")
	}
	if !tb.Allow() {
		t.Errorf("Expected third request to be allowed")
	}

	// 4th request should fail
	if tb.Allow() {
		t.Errorf("Expected fourth request to be rate limited")
	}

	// Wait for 1 token to be refilled
	time.Sleep(150 * time.Millisecond)
	if !tb.Allow() {
		t.Errorf("Expected request to be allowed after refill")
	}

	// Next request should fail again
	if tb.Allow() {
		t.Errorf("Expected request to be rate limited again")
	}
}

func TestIPRateLimiter(t *testing.T) {
	limiter := gateway.NewIPRateLimiter(1, 100*time.Millisecond)

	ip1 := "192.168.1.1"
	ip2 := "10.0.0.1"

	// ip1 consumes its token
	if !limiter.GetLimiter(ip1).Allow() {
		t.Errorf("Expected ip1 to be allowed")
	}
	if limiter.GetLimiter(ip1).Allow() {
		t.Errorf("Expected ip1 to be rate limited")
	}

	// ip2 should still have its token
	if !limiter.GetLimiter(ip2).Allow() {
		t.Errorf("Expected ip2 to be allowed")
	}
}
