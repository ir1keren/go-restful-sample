package user

import (
	"time"
)

// Role represents a user role
type Role string

const (
	// RoleUser is the default user role
	RoleUser Role = "user"
	// RoleAdmin is the admin role
	RoleAdmin Role = "admin"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never serialize password hash
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IsAdmin returns true if the user is an admin
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// ValidateRole validates if a role string is valid
func ValidateRole(role string) bool {
	return role == string(RoleUser) || role == string(RoleAdmin)
}
