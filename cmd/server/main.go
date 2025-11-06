package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ir1keren/restful-api/internal/auth"
	"github.com/ir1keren/restful-api/internal/config"
	"github.com/ir1keren/restful-api/internal/server"
	"github.com/ir1keren/restful-api/internal/user"
	"github.com/ir1keren/restful-api/pkg/logging"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger := logging.New(logging.Config{
		Level:       cfg.Logging.Level,
		Environment: cfg.Server.Env,
	})

	logger.Info("Starting RESTful API server...")
	logger.Infof("Environment: %s", cfg.Server.Env)
	logger.Infof("Port: %s", cfg.Server.Port)

	// Initialize storage
	userStorage := user.NewMemoryStorage()
	refreshTokenStorage := auth.NewMemoryRefreshTokenStorage()

	// Create default admin user for demo purposes
	createDefaultUsers(userStorage, cfg.Security.BcryptCost, logger)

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

	// Channel to listen for errors coming from the listener.
	serverErrors := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		logger.Infof("Server listening on :%s", cfg.Server.Port)
		serverErrors <- srv.Start()
	}()

	// Channel to listen for interrupt signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		logger.Fatalf("Server error: %v", err)

	case sig := <-shutdown:
		logger.Infof("Received signal: %v. Starting shutdown...", sig)

		// Give outstanding requests a deadline for completion
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Attempt graceful shutdown
		if err := srv.Shutdown(ctx); err != nil {
			logger.Errorf("Graceful shutdown failed: %v", err)
			logger.Info("Forcing shutdown...")
		}

		// Stop refresh token storage cleanup
		refreshTokenStorage.Stop()

		logger.Info("Server stopped")
	}
}

// createDefaultUsers creates default users for demo purposes
func createDefaultUsers(storage user.Storage, bcryptCost int, logger *logging.Logger) {
	// Create admin user
	adminPassword, _ := auth.HashPassword("admin123", bcryptCost)
	adminUser := &user.User{
		ID:           "admin-001",
		Email:        "admin@example.com",
		PasswordHash: adminPassword,
		Role:         user.RoleAdmin,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := storage.Create(adminUser); err != nil {
		logger.Warnf("Failed to create admin user: %v", err)
	} else {
		logger.Info("Created default admin user (email: admin@example.com, password: admin123)")
	}

	// Create regular user
	userPassword, _ := auth.HashPassword("user123", bcryptCost)
	regularUser := &user.User{
		ID:           "user-001",
		Email:        "user@example.com",
		PasswordHash: userPassword,
		Role:         user.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := storage.Create(regularUser); err != nil {
		logger.Warnf("Failed to create regular user: %v", err)
	} else {
		logger.Info("Created default user (email: user@example.com, password: user123)")
	}
}
