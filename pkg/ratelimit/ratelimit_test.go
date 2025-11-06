package ratelimit

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	limiter := New(10, 20, time.Minute)
	if limiter == nil {
		t.Fatal("New() returned nil")
	}
	defer limiter.Stop()

	if limiter.rps != 10 {
		t.Errorf("rps = %d, want 10", limiter.rps)
	}
	if limiter.burst != 20 {
		t.Errorf("burst = %d, want 20", limiter.burst)
	}
}

func TestGetLimiter(t *testing.T) {
	limiter := New(10, 20, time.Minute)
	defer limiter.Stop()

	key := "test-key"
	l1 := limiter.GetLimiter(key)
	if l1 == nil {
		t.Fatal("GetLimiter() returned nil")
	}

	// Should return the same limiter for the same key
	l2 := limiter.GetLimiter(key)
	if l1 != l2 {
		t.Error("GetLimiter() returned different limiter for same key")
	}
}

func TestAllow(t *testing.T) {
	limiter := New(2, 2, time.Minute) // 2 requests per second, burst of 2
	defer limiter.Stop()

	key := "test-key"

	// First two requests should be allowed (burst)
	if !limiter.Allow(key) {
		t.Error("First request should be allowed")
	}
	if !limiter.Allow(key) {
		t.Error("Second request should be allowed")
	}

	// Third request should be denied (burst exhausted)
	if limiter.Allow(key) {
		t.Error("Third request should be denied")
	}

	// Wait for rate limit to replenish
	time.Sleep(time.Second)

	// Should be allowed again
	if !limiter.Allow(key) {
		t.Error("Request after wait should be allowed")
	}
}

func TestReset(t *testing.T) {
	limiter := New(10, 20, time.Minute)
	defer limiter.Stop()

	limiter.GetLimiter("key1")
	limiter.GetLimiter("key2")

	if limiter.Count() != 2 {
		t.Errorf("Count() = %d, want 2", limiter.Count())
	}

	limiter.Reset()

	if limiter.Count() != 0 {
		t.Errorf("Count() after Reset() = %d, want 0", limiter.Count())
	}
}

func TestCount(t *testing.T) {
	limiter := New(10, 20, time.Minute)
	defer limiter.Stop()

	if limiter.Count() != 0 {
		t.Errorf("Initial Count() = %d, want 0", limiter.Count())
	}

	limiter.GetLimiter("key1")
	if limiter.Count() != 1 {
		t.Errorf("Count() = %d, want 1", limiter.Count())
	}

	limiter.GetLimiter("key2")
	limiter.GetLimiter("key3")
	if limiter.Count() != 3 {
		t.Errorf("Count() = %d, want 3", limiter.Count())
	}

	// Getting same key shouldn't increase count
	limiter.GetLimiter("key1")
	if limiter.Count() != 3 {
		t.Errorf("Count() = %d, want 3", limiter.Count())
	}
}

func TestMultipleKeys(t *testing.T) {
	limiter := New(2, 2, time.Minute)
	defer limiter.Stop()

	key1 := "user1"
	key2 := "user2"

	// Exhaust key1's limit
	limiter.Allow(key1)
	limiter.Allow(key1)

	// key1 should be rate limited
	if limiter.Allow(key1) {
		t.Error("key1 should be rate limited")
	}

	// key2 should still be allowed
	if !limiter.Allow(key2) {
		t.Error("key2 should be allowed")
	}
}

func TestStop(t *testing.T) {
	limiter := New(10, 20, time.Minute)

	// Should not panic
	limiter.Stop()

	// Calling Stop again should not panic
	limiter.Stop()
}

func BenchmarkAllow(b *testing.B) {
	limiter := New(1000, 2000, time.Minute)
	defer limiter.Stop()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow("benchmark-key")
	}
}

func BenchmarkGetLimiter(b *testing.B) {
	limiter := New(1000, 2000, time.Minute)
	defer limiter.Stop()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.GetLimiter("benchmark-key")
	}
}
