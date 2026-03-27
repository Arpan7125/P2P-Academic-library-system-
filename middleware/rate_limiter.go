package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// GO CONCEPT: CONCURRENCY AND MUTEXES
// ============================================================================

// client represents a single IP's token bucket
type client struct {
	tokens     int
	lastRefill time.Time
}

// RateLimiter implements a token-bucket rate limiting algorithm
type RateLimiter struct {
	mu         sync.Mutex           // Mutex to protect concurrent access to clients map
	clients    map[string]*client   // Map of IP addresses to their buckets
	rate       int                  // Tokens added per second
	burst      int                  // Maximum token capacity
}

// NewRateLimiter creates a new thread-safe rate limiter
// Example: rate=5, burst=20 means 20 max tokens, refilling 5 per second
func NewRateLimiter(rate, burst int) *RateLimiter {
	rl := &RateLimiter{
		clients: make(map[string]*client),
		rate:    rate,
		burst:   burst,
	}
	
	// Start a background goroutine to clean up inactive clients
	// This prevents memory leaks if we get hits from millions of unique IPs
	go rl.cleanupRoutine()
	
	return rl
}

// cleanupRoutine periodically removes clients that haven't been seen in a while
func (rl *RateLimiter) cleanupRoutine() {
	ticker := time.NewTicker(3 * time.Minute)
	// Typical Go pattern: infinite loop with range over ticker
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, c := range rl.clients {
			// If a client hasn't been refilled in 3 minutes, they are inactive
			if now.Sub(c.lastRefill) > 3*time.Minute {
				delete(rl.clients, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Allow checks if the given IP is allowed to make a request
func (rl *RateLimiter) Allow(ip string) bool {
	// Lock the entire check and update operation
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Extract strict IP without port if present
	if strings.Contains(ip, ":") {
		parts := strings.Split(ip, ":")
		ip = parts[0]
	}

	c, exists := rl.clients[ip]
	now := time.Now()

	if !exists {
		// New client: grant full burst
		rl.clients[ip] = &client{
			tokens:     rl.burst - 1, // Subtract 1 for the current request
			lastRefill: now,
		}
		return true
	}

	// Calculate tokens to add based on time passed since last refill
	elapsed := now.Sub(c.lastRefill).Seconds()
	tokensToAdd := int(elapsed * float64(rl.rate))

	if tokensToAdd > 0 {
		c.tokens += tokensToAdd
		if c.tokens > rl.burst {
			c.tokens = rl.burst
		}
		c.lastRefill = now
	}

	// Check if we have tokens to spend
	if c.tokens > 0 {
		c.tokens--
		return true
	}

	// Out of tokens
	return false
}

// ============================================================================
// HTTP MIDDLEWARE
// ============================================================================

// RateLimitMiddleware applies rate limiting to HTTP requests
func (rl *RateLimiter) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get real client IP (prioritize X-Forwarded-For if behind a proxy)
		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" {
			ip = r.RemoteAddr
		}

		if !rl.Allow(ip) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			
			resp := map[string]interface{}{
				"success": false,
				"error":   "Rate limit exceeded. Please try again later.",
				"code":    429,
			}
			json.NewEncoder(w).Encode(resp)
			return
		}

		next.ServeHTTP(w, r)
	})
}
