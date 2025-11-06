package user

import (
	"errors"
	"sync"
)

var (
	// ErrUserNotFound is returned when a user is not found
	ErrUserNotFound = errors.New("user not found")
	// ErrUserExists is returned when a user already exists
	ErrUserExists = errors.New("user already exists")
	// ErrInvalidRole is returned when an invalid role is provided
	ErrInvalidRole = errors.New("invalid role")
)

// Storage defines the interface for user storage
type Storage interface {
	// Create creates a new user
	Create(user *User) error
	// GetByID retrieves a user by ID
	GetByID(id string) (*User, error)
	// GetByEmail retrieves a user by email
	GetByEmail(email string) (*User, error)
	// Update updates a user
	Update(user *User) error
	// Delete deletes a user
	Delete(id string) error
	// List returns all users
	List() ([]*User, error)
	// UpdateRole updates a user's role
	UpdateRole(id string, role Role) error
}

// MemoryStorage implements Storage interface using in-memory map
type MemoryStorage struct {
	users      map[string]*User
	emailIndex map[string]string // email -> user ID mapping
	mu         sync.RWMutex
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:      make(map[string]*User),
		emailIndex: make(map[string]string),
	}
}

// Create creates a new user
func (s *MemoryStorage) Create(user *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if user with this email already exists
	if _, exists := s.emailIndex[user.Email]; exists {
		return ErrUserExists
	}

	// Check if user with this ID already exists
	if _, exists := s.users[user.ID]; exists {
		return ErrUserExists
	}

	s.users[user.ID] = user
	s.emailIndex[user.Email] = user.ID

	return nil
}

// GetByID retrieves a user by ID
func (s *MemoryStorage) GetByID(id string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// GetByEmail retrieves a user by email
func (s *MemoryStorage) GetByEmail(email string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.emailIndex[email]
	if !exists {
		return nil, ErrUserNotFound
	}

	user, exists := s.users[userID]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// Update updates a user
func (s *MemoryStorage) Update(user *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.users[user.ID]
	if !exists {
		return ErrUserNotFound
	}

	// If email changed, update email index
	if existing.Email != user.Email {
		delete(s.emailIndex, existing.Email)

		// Check if new email already exists
		if _, exists := s.emailIndex[user.Email]; exists {
			return ErrUserExists
		}

		s.emailIndex[user.Email] = user.ID
	}

	s.users[user.ID] = user

	return nil
}

// Delete deletes a user
func (s *MemoryStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return ErrUserNotFound
	}

	delete(s.users, id)
	delete(s.emailIndex, user.Email)

	return nil
}

// List returns all users
func (s *MemoryStorage) List() ([]*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	return users, nil
}

// UpdateRole updates a user's role
func (s *MemoryStorage) UpdateRole(id string, role Role) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return ErrUserNotFound
	}

	if !ValidateRole(string(role)) {
		return ErrInvalidRole
	}

	user.Role = role

	return nil
}
