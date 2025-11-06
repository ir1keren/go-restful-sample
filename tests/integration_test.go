//go:build integration
// +build integration

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ir1keren/restful-api/internal/auth"
	"github.com/ir1keren/restful-api/internal/config"
	"github.com/ir1keren/restful-api/internal/server"
	"github.com/ir1keren/restful-api/internal/user"
	"github.com/ir1keren/restful-api/pkg/logging"
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role,omitempty"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func setupTestServer(t *testing.T) *httptest.Server {
	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: "8080",
			Env:  "test",
		},
		JWT: config.JWTConfig{
			Secret:     "test-secret-key",
			AccessTTL:  15 * time.Minute,
			RefreshTTL: 24 * time.Hour,
		},
		Security: config.SecurityConfig{
			BcryptCost: 4, // Lower cost for faster tests
		},
		RateLimit: config.RateLimitConfig{
			IP:   100,
			User: 200,
			Auth: 50,
		},
		CORS: config.CORSConfig{
			AllowedOrigins: []string{"*"},
		},
		Logging: config.LoggingConfig{
			Level: "debug",
		},
	}

	// Create logger
	logger := logging.New(logging.Config{
		Level:       cfg.Logging.Level,
		Environment: cfg.Server.Env,
	})

	// Initialize storage
	userStorage := user.NewMemoryStorage()
	refreshTokenStorage := auth.NewMemoryRefreshTokenStorage()

	// Initialize auth service
	authService := auth.NewService(
		userStorage,
		refreshTokenStorage,
		cfg.JWT.Secret,
		cfg.JWT.AccessTTL,
		cfg.JWT.RefreshTTL,
		cfg.Security.BcryptCost,
	)

	// Create server
	srv := server.New(cfg, logger)
	srv.SetupRouter(authService, userStorage)

	// Create test server
	ts := httptest.NewServer(srv.Router())

	t.Cleanup(func() {
		ts.Close()
		refreshTokenStorage.Stop()
	})

	return ts
}

func TestAuthFlow(t *testing.T) {
	ts := setupTestServer(t)

	t.Run("Register User", func(t *testing.T) {
		payload := registerRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		body, _ := json.Marshal(payload)
		resp, err := http.Post(ts.URL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to register: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	t.Run("Login", func(t *testing.T) {
		payload := loginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		body, _ := json.Marshal(payload)
		resp, err := http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to login: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var tokens tokenResponse
		if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if tokens.AccessToken == "" {
			t.Error("Access token is empty")
		}
		if tokens.RefreshToken == "" {
			t.Error("Refresh token is empty")
		}
	})

	t.Run("Access Protected Endpoint", func(t *testing.T) {
		// First login to get token
		loginPayload := loginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		body, _ := json.Marshal(loginPayload)
		resp, err := http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to login: %v", err)
		}
		defer resp.Body.Close()

		var tokens tokenResponse
		json.NewDecoder(resp.Body).Decode(&tokens)

		// Access protected endpoint
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/users/me", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokens.AccessToken))

		client := &http.Client{}
		resp, err = client.Do(req)
		if err != nil {
			t.Fatalf("Failed to access protected endpoint: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	t.Run("Admin Access", func(t *testing.T) {
		// Register admin user
		adminPayload := registerRequest{
			Email:    "admin@example.com",
			Password: "admin123",
			Role:     "admin",
		}

		body, _ := json.Marshal(adminPayload)
		resp, err := http.Post(ts.URL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to register admin: %v", err)
		}
		defer resp.Body.Close()

		// Login as admin
		loginPayload := loginRequest{
			Email:    "admin@example.com",
			Password: "admin123",
		}

		body, _ = json.Marshal(loginPayload)
		resp, err = http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to login as admin: %v", err)
		}
		defer resp.Body.Close()

		var tokens tokenResponse
		json.NewDecoder(resp.Body).Decode(&tokens)

		// Access admin endpoint
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/admin/users", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokens.AccessToken))

		client := &http.Client{}
		resp, err = client.Do(req)
		if err != nil {
			t.Fatalf("Failed to access admin endpoint: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	t.Run("Non-Admin Access to Admin Endpoint", func(t *testing.T) {
		// Login as regular user
		loginPayload := loginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		body, _ := json.Marshal(loginPayload)
		resp, err := http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to login: %v", err)
		}
		defer resp.Body.Close()

		var tokens tokenResponse
		json.NewDecoder(resp.Body).Decode(&tokens)

		// Try to access admin endpoint
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/admin/users", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokens.AccessToken))

		client := &http.Client{}
		resp, err = client.Do(req)
		if err != nil {
			t.Fatalf("Failed to access admin endpoint: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("Expected status 403, got %d", resp.StatusCode)
		}
	})
}

func TestHealthCheck(t *testing.T) {
	ts := setupTestServer(t)

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("Failed to check health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
