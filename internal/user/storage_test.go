package user

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMemoryStorage_Create(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:           uuid.New().String(),
		Email:        "test@example.com",
		PasswordHash: "hashedpassword",
		Role:         RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err := storage.Create(user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Try to create duplicate
	err = storage.Create(user)
	if err != ErrUserExists {
		t.Errorf("Create() duplicate error = %v, want %v", err, ErrUserExists)
	}
}

func TestMemoryStorage_GetByID(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:    uuid.New().String(),
		Email: "test@example.com",
		Role:  RoleUser,
	}

	storage.Create(user)

	retrieved, err := storage.GetByID(user.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if retrieved.ID != user.ID {
		t.Errorf("GetByID() ID = %v, want %v", retrieved.ID, user.ID)
	}
	if retrieved.Email != user.Email {
		t.Errorf("GetByID() Email = %v, want %v", retrieved.Email, user.Email)
	}

	// Test non-existent user
	_, err = storage.GetByID("non-existent")
	if err != ErrUserNotFound {
		t.Errorf("GetByID() error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestMemoryStorage_GetByEmail(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:    uuid.New().String(),
		Email: "test@example.com",
		Role:  RoleUser,
	}

	storage.Create(user)

	retrieved, err := storage.GetByEmail(user.Email)
	if err != nil {
		t.Fatalf("GetByEmail() error = %v", err)
	}

	if retrieved.Email != user.Email {
		t.Errorf("GetByEmail() Email = %v, want %v", retrieved.Email, user.Email)
	}

	// Test non-existent email
	_, err = storage.GetByEmail("nonexistent@example.com")
	if err != ErrUserNotFound {
		t.Errorf("GetByEmail() error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestMemoryStorage_Update(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:    uuid.New().String(),
		Email: "test@example.com",
		Role:  RoleUser,
	}

	storage.Create(user)

	// Update user
	user.Role = RoleAdmin
	err := storage.Update(user)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	retrieved, _ := storage.GetByID(user.ID)
	if retrieved.Role != RoleAdmin {
		t.Errorf("Update() Role = %v, want %v", retrieved.Role, RoleAdmin)
	}

	// Test update non-existent user
	nonExistent := &User{
		ID:    "non-existent",
		Email: "other@example.com",
	}
	err = storage.Update(nonExistent)
	if err != ErrUserNotFound {
		t.Errorf("Update() error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestMemoryStorage_Delete(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:    uuid.New().String(),
		Email: "test@example.com",
		Role:  RoleUser,
	}

	storage.Create(user)

	err := storage.Delete(user.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	_, err = storage.GetByID(user.ID)
	if err != ErrUserNotFound {
		t.Errorf("After Delete() GetByID() error = %v, want %v", err, ErrUserNotFound)
	}

	// Test delete non-existent user
	err = storage.Delete("non-existent")
	if err != ErrUserNotFound {
		t.Errorf("Delete() error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestMemoryStorage_List(t *testing.T) {
	storage := NewMemoryStorage()

	users := []*User{
		{ID: uuid.New().String(), Email: "user1@example.com", Role: RoleUser},
		{ID: uuid.New().String(), Email: "user2@example.com", Role: RoleUser},
		{ID: uuid.New().String(), Email: "admin@example.com", Role: RoleAdmin},
	}

	for _, user := range users {
		storage.Create(user)
	}

	list, err := storage.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(list) != len(users) {
		t.Errorf("List() length = %v, want %v", len(list), len(users))
	}
}

func TestMemoryStorage_UpdateRole(t *testing.T) {
	storage := NewMemoryStorage()

	user := &User{
		ID:    uuid.New().String(),
		Email: "test@example.com",
		Role:  RoleUser,
	}

	storage.Create(user)

	err := storage.UpdateRole(user.ID, RoleAdmin)
	if err != nil {
		t.Fatalf("UpdateRole() error = %v", err)
	}

	retrieved, _ := storage.GetByID(user.ID)
	if retrieved.Role != RoleAdmin {
		t.Errorf("UpdateRole() Role = %v, want %v", retrieved.Role, RoleAdmin)
	}

	// Test invalid role
	err = storage.UpdateRole(user.ID, Role("invalid"))
	if err != ErrInvalidRole {
		t.Errorf("UpdateRole() error = %v, want %v", err, ErrInvalidRole)
	}

	// Test non-existent user
	err = storage.UpdateRole("non-existent", RoleAdmin)
	if err != ErrUserNotFound {
		t.Errorf("UpdateRole() error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestUser_IsAdmin(t *testing.T) {
	tests := []struct {
		name string
		role Role
		want bool
	}{
		{"admin user", RoleAdmin, true},
		{"regular user", RoleUser, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Role: tt.role}
			if got := user.IsAdmin(); got != tt.want {
				t.Errorf("IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateRole(t *testing.T) {
	tests := []struct {
		name string
		role string
		want bool
	}{
		{"valid user role", "user", true},
		{"valid admin role", "admin", true},
		{"invalid role", "superuser", false},
		{"empty role", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateRole(tt.role); got != tt.want {
				t.Errorf("ValidateRole(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}
