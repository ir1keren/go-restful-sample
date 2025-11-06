package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	originalEnv := make(map[string]string)
	envVars := []string{
		"PORT", "ENV", "JWT_SECRET", "JWT_ACCESS_TTL", "JWT_REFRESH_TTL",
		"BCRYPT_COST", "RATE_LIMIT_IP", "RATE_LIMIT_USER", "RATE_LIMIT_AUTH",
		"CORS_ALLOWED_ORIGINS", "LOG_LEVEL", "DB_DSN", "REDIS_ADDR",
		"REDIS_PASSWORD", "REDIS_DB",
	}
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
	}

	// Cleanup function
	defer func() {
		for key, value := range originalEnv {
			if value == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, value)
			}
		}
	}()

	t.Run("default values", func(t *testing.T) {
		// Clear all env vars
		for _, key := range envVars {
			os.Unsetenv(key)
		}

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.Server.Port != "8080" {
			t.Errorf("Server.Port = %v, want 8080", cfg.Server.Port)
		}
		if cfg.Server.Env != "development" {
			t.Errorf("Server.Env = %v, want development", cfg.Server.Env)
		}
		if cfg.JWT.AccessTTL != 15*time.Minute {
			t.Errorf("JWT.AccessTTL = %v, want 15m", cfg.JWT.AccessTTL)
		}
		if cfg.Security.BcryptCost != 10 {
			t.Errorf("Security.BcryptCost = %v, want 10", cfg.Security.BcryptCost)
		}
	})

	t.Run("custom values from env", func(t *testing.T) {
		os.Setenv("PORT", "9090")
		os.Setenv("ENV", "production")
		os.Setenv("JWT_SECRET", "test-secret")
		os.Setenv("JWT_ACCESS_TTL", "30m")
		os.Setenv("BCRYPT_COST", "12")
		os.Setenv("RATE_LIMIT_IP", "20")
		os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com,http://example.org")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.Server.Port != "9090" {
			t.Errorf("Server.Port = %v, want 9090", cfg.Server.Port)
		}
		if cfg.Server.Env != "production" {
			t.Errorf("Server.Env = %v, want production", cfg.Server.Env)
		}
		if cfg.JWT.Secret != "test-secret" {
			t.Errorf("JWT.Secret = %v, want test-secret", cfg.JWT.Secret)
		}
		if cfg.JWT.AccessTTL != 30*time.Minute {
			t.Errorf("JWT.AccessTTL = %v, want 30m", cfg.JWT.AccessTTL)
		}
		if cfg.Security.BcryptCost != 12 {
			t.Errorf("Security.BcryptCost = %v, want 12", cfg.Security.BcryptCost)
		}
		if cfg.RateLimit.IP != 20 {
			t.Errorf("RateLimit.IP = %v, want 20", cfg.RateLimit.IP)
		}
		if len(cfg.CORS.AllowedOrigins) != 2 {
			t.Errorf("CORS.AllowedOrigins length = %v, want 2", len(cfg.CORS.AllowedOrigins))
		}
	})
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		setValue     string
		defaultValue string
		want         string
	}{
		{"existing var", "TEST_VAR", "test-value", "default", "test-value"},
		{"missing var", "MISSING_VAR", "", "default", "default"},
		{"empty var", "EMPTY_VAR", "", "default", "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setValue != "" {
				os.Setenv(tt.key, tt.setValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			got := getEnv(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		setValue     string
		defaultValue int
		want         int
	}{
		{"valid int", "TEST_INT", "42", 10, 42},
		{"invalid int", "TEST_INT", "invalid", 10, 10},
		{"missing var", "MISSING_INT", "", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setValue != "" {
				os.Setenv(tt.key, tt.setValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			got := getInt(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDuration(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		setValue     string
		defaultValue time.Duration
		want         time.Duration
	}{
		{"valid duration", "TEST_DURATION", "5m", 10 * time.Minute, 5 * time.Minute},
		{"invalid duration", "TEST_DURATION", "invalid", 10 * time.Minute, 10 * time.Minute},
		{"missing var", "MISSING_DURATION", "", 10 * time.Minute, 10 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setValue != "" {
				os.Setenv(tt.key, tt.setValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			got := getDuration(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetSlice(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		setValue     string
		defaultValue []string
		want         []string
	}{
		{"single value", "TEST_SLICE", "value1", []string{"default"}, []string{"value1"}},
		{"multiple values", "TEST_SLICE", "value1,value2,value3", []string{"default"}, []string{"value1", "value2", "value3"}},
		{"with spaces", "TEST_SLICE", "value1, value2 , value3", []string{"default"}, []string{"value1", "value2", "value3"}},
		{"empty value", "TEST_SLICE", "", []string{"default"}, []string{"default"}},
		{"missing var", "MISSING_SLICE", "", []string{"default"}, []string{"default"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setValue != "" {
				os.Setenv(tt.key, tt.setValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			got := getSlice(tt.key, tt.defaultValue)
			if len(got) != len(tt.want) {
				t.Errorf("getSlice() length = %v, want %v", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("getSlice()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
