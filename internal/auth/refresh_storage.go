package auth

import (
	"sync"
	"time"
)

// RefreshTokenStorage defines the interface for refresh token storage
type RefreshTokenStorage interface {
	// Store stores a refresh token
	Store(jti, userID string, ttl time.Duration) error
	// IsValid checks if a refresh token is valid (not revoked)
	IsValid(jti string) bool
	// Revoke revokes a refresh token
	Revoke(jti string) error
	// Cleanup removes expired tokens
	Cleanup()
}

// MemoryRefreshTokenStorage implements RefreshTokenStorage using in-memory map
type MemoryRefreshTokenStorage struct {
	tokens  map[string]*refreshToken
	mu      sync.RWMutex
	cleanup *time.Ticker
	done    chan struct{}
}

type refreshToken struct {
	UserID    string
	ExpiresAt time.Time
	Revoked   bool
}

// NewMemoryRefreshTokenStorage creates a new in-memory refresh token storage
func NewMemoryRefreshTokenStorage() *MemoryRefreshTokenStorage {
	s := &MemoryRefreshTokenStorage{
		tokens:  make(map[string]*refreshToken),
		cleanup: time.NewTicker(time.Hour),
		done:    make(chan struct{}),
	}

	// Start cleanup goroutine
	go s.cleanupRoutine()

	return s
}

// Store stores a refresh token
func (s *MemoryRefreshTokenStorage) Store(jti, userID string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens[jti] = &refreshToken{
		UserID:    userID,
		ExpiresAt: time.Now().Add(ttl),
		Revoked:   false,
	}

	return nil
}

// IsValid checks if a refresh token is valid (not revoked and not expired)
func (s *MemoryRefreshTokenStorage) IsValid(jti string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	token, exists := s.tokens[jti]
	if !exists {
		return false
	}

	if token.Revoked {
		return false
	}

	if time.Now().After(token.ExpiresAt) {
		return false
	}

	return true
}

// Revoke revokes a refresh token
func (s *MemoryRefreshTokenStorage) Revoke(jti string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	token, exists := s.tokens[jti]
	if exists {
		token.Revoked = true
	}

	return nil
}

// Cleanup removes expired and revoked tokens
func (s *MemoryRefreshTokenStorage) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for jti, token := range s.tokens {
		if token.Revoked || now.After(token.ExpiresAt) {
			delete(s.tokens, jti)
		}
	}
}

// cleanupRoutine periodically cleans up expired tokens
func (s *MemoryRefreshTokenStorage) cleanupRoutine() {
	for {
		select {
		case <-s.cleanup.C:
			s.Cleanup()
		case <-s.done:
			return
		}
	}
}

// Stop stops the cleanup routine
func (s *MemoryRefreshTokenStorage) Stop() {
	s.cleanup.Stop()
	close(s.done)
}
