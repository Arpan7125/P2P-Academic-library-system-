package middleware

import (
	"sync"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	// Create limiter with very tight limits for testing
	// Rate: 10 per second, Burst: 3 tokens
	rl := NewRateLimiter(10, 3)
	ip := "192.168.1.100"

	// Request 1: Should succeed (tokens: 2)
	if !rl.Allow(ip) {
		t.Error("First request should be allowed")
	}

	// Request 2: Should succeed (tokens: 1)
	if !rl.Allow(ip) {
		t.Error("Second request should be allowed")
	}

	// Request 3: Should succeed (tokens: 0)
	if !rl.Allow(ip) {
		t.Error("Third request should be allowed")
	}

	// Request 4: Should FAIL (bucket empty)
	if rl.Allow(ip) {
		t.Error("Fourth request should fail (rate limit exceeded)")
	}

	// Wait for 200ms (10 tokens/sec * 0.2s = 2 tokens refilled)
	time.Sleep(200 * time.Millisecond)

	// Post-wait Request 1: Should succeed
	if !rl.Allow(ip) {
		t.Error("Request after wait should be allowed")
	}
}

func TestRateLimiterConcurrency(t *testing.T) {
	// Test if it's thread-safe
	rl := NewRateLimiter(100, 50)
	ip := "10.0.0.1"

	var wg sync.WaitGroup
	var allowedCount int
	var mu sync.Mutex

	// Fire 100 concurrent requests at it
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rl.Allow(ip) {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// Given burst is 50, strictly 50 should have succeeded immediately
	// (plus maybe 1 more if the scheduler paused long enough for a refill, but unlikely with 100/s)
	if allowedCount > 55 || allowedCount < 45 {
		t.Errorf("Expected around 50 allowed requests, got %d", allowedCount)
	}
}
