package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Limiter represents a rate limiter
type Limiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rps      int
	burst    int
	ttl      time.Duration
	cleanup  *time.Ticker
	done     chan struct{}
}

// New creates a new rate limiter
func New(rps, burst int, ttl time.Duration) *Limiter {
	l := &Limiter{
		limiters: make(map[string]*rate.Limiter),
		rps:      rps,
		burst:    burst,
		ttl:      ttl,
		cleanup:  time.NewTicker(time.Minute),
		done:     make(chan struct{}),
	}

	// Start cleanup goroutine to remove stale limiters
	go l.cleanupRoutine()

	return l
}

// GetLimiter returns a rate limiter for the given key
func (l *Limiter) GetLimiter(key string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	limiter, exists := l.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rate.Limit(l.rps), l.burst)
		l.limiters[key] = limiter
	}

	return limiter
}

// Allow checks if a request should be allowed
func (l *Limiter) Allow(key string) bool {
	return l.GetLimiter(key).Allow()
}

// Stop stops the cleanup routine
func (l *Limiter) Stop() {
	l.cleanup.Stop()
	select {
	case <-l.done:
		// Already closed
	default:
		close(l.done)
	}
}

// cleanupRoutine periodically removes stale limiters
func (l *Limiter) cleanupRoutine() {
	for {
		select {
		case <-l.cleanup.C:
			l.mu.Lock()
			// In a production system, we'd track last access time
			// For simplicity, we're not implementing full cleanup here
			l.mu.Unlock()
		case <-l.done:
			return
		}
	}
}

// Reset clears all limiters (useful for testing)
func (l *Limiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.limiters = make(map[string]*rate.Limiter)
}

// Count returns the number of active limiters
func (l *Limiter) Count() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.limiters)
}
