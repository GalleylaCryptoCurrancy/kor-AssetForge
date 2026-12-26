package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

type RateLimiter struct {
	requests map[string][]time.Time
	limit    int
	window   time.Duration
	mu       sync.RWMutex
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

func (rl *RateLimiter) Check(clientID string) (bool, int, time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	windowStart := now.Add(-rl.window)
	
	// Clean old requests
	if reqs, exists := rl.requests[clientID]; exists {
		var valid []time.Time
		for _, req := range reqs {
			if req.After(windowStart) {
				valid = append(valid, req)
			}
		}
		rl.requests[clientID] = valid
	}
	
	currentCount := len(rl.requests[clientID])
	remaining := rl.limit - currentCount
	resetTime := now.Add(rl.window)
	
	if currentCount >= rl.limit {
		return false, 0, resetTime
	}
	
	rl.requests[clientID] = append(rl.requests[clientID], now)
	return true, remaining - 1, resetTime
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientID := r.Header.Get("X-Client-ID")
		if clientID == "" {
			clientID = r.RemoteAddr
		}
		
		allowed, remaining, reset := rl.Check(clientID)
		
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rl.limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		
		if !allowed {
			w.Header().Set("Retry-After", strconv.FormatInt(int64(rl.window.Seconds()), 10))
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}
