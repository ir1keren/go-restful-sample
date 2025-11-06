package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ir1keren/restful-api/internal/user"
	"github.com/ir1keren/restful-api/pkg/logging"
	"github.com/ir1keren/restful-api/pkg/middleware"
)

// UserHandler handles user-related endpoints
type UserHandler struct {
	userStorage user.Storage
	logger      *logging.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userStorage user.Storage, logger *logging.Logger) *UserHandler {
	return &UserHandler{
		userStorage: userStorage,
		logger:      logger,
	}
}

// GetMe returns the current user's information
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (set by auth middleware)
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get user from storage
	u, err := h.userStorage.GetByID(userID)
	if err != nil {
		if err == user.ErrUserNotFound {
			respondError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.Errorf("GetMe error: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user": UserResponse{
			ID:        u.ID,
			Email:     u.Email,
			Role:      string(u.Role),
			CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		},
	})
}

// ListUsers returns all users (admin only)
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userStorage.List()
	if err != nil {
		h.logger.Errorf("ListUsers error: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list users")
		return
	}

	// Convert to response format
	userResponses := make([]UserResponse, 0, len(users))
	for _, u := range users {
		userResponses = append(userResponses, UserResponse{
			ID:        u.ID,
			Email:     u.Email,
			Role:      string(u.Role),
			CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"users": userResponses,
		"count": len(userResponses),
	})
}

// UpdateRoleRequest represents a role update request
type UpdateRoleRequest struct {
	Role string `json:"role"`
}

// UpdateRole updates a user's role (admin only)
func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	// Get user ID from URL parameter
	userID := chi.URLParam(r, "id")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Parse request
	var req UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate role
	if !user.ValidateRole(req.Role) {
		respondError(w, http.StatusBadRequest, "Invalid role")
		return
	}

	// Update role
	if err := h.userStorage.UpdateRole(userID, user.Role(req.Role)); err != nil {
		if err == user.ErrUserNotFound {
			respondError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.Errorf("UpdateRole error: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to update role")
		return
	}

	// Get updated user
	u, _ := h.userStorage.GetByID(userID)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user": UserResponse{
			ID:        u.ID,
			Email:     u.Email,
			Role:      string(u.Role),
			CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
		},
		"message": "Role updated successfully",
	})
}
