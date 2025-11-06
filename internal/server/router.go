package server

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/ir1keren/restful-api/api/handlers"
	"github.com/ir1keren/restful-api/internal/auth"
	"github.com/ir1keren/restful-api/internal/config"
	"github.com/ir1keren/restful-api/internal/user"
	"github.com/ir1keren/restful-api/pkg/logging"
	"github.com/ir1keren/restful-api/pkg/ratelimit"
)

// Server represents the HTTP server
type Server struct {
	router     *chi.Mux
	config     *config.Config
	logger     *logging.Logger
	httpServer *http.Server
}

// New creates a new server instance
func New(cfg *config.Config, logger *logging.Logger) *Server {
	return &Server{
		config: cfg,
		logger: logger,
	}
}

// SetupRouter sets up all routes and middleware
func (s *Server) SetupRouter(
	authService *auth.Service,
	userStorage user.Storage,
) {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(RequestID) // Our custom request ID middleware
	r.Use(Logger(s.logger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS middleware
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.config.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Rate limiting middleware (per IP)
	ipLimiter := ratelimit.New(s.config.RateLimit.IP, s.config.RateLimit.IP*2, time.Minute)
	r.Use(RateLimitIP(ipLimiter))

	// Health check
	healthHandler := handlers.NewHealthHandler()
	r.Get("/healthz", healthHandler.Health)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Auth endpoints (with stricter rate limiting)
		authLimiter := ratelimit.New(s.config.RateLimit.Auth, s.config.RateLimit.Auth*2, time.Minute)
		r.Group(func(r chi.Router) {
			r.Use(RateLimitIP(authLimiter))

			authHandler := handlers.NewAuthHandler(authService, s.logger)
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
			r.Post("/auth/refresh", authHandler.Refresh)
			r.Post("/auth/logout", authHandler.Logout)
		})

		// Protected routes (require authentication)
		r.Group(func(r chi.Router) {
			r.Use(Auth(s.config.JWT.Secret))

			// User rate limiting
			userLimiter := ratelimit.New(s.config.RateLimit.User, s.config.RateLimit.User*2, time.Minute)
			r.Use(RateLimitUser(userLimiter))

			userHandler := handlers.NewUserHandler(userStorage, s.logger)
			r.Get("/users/me", userHandler.GetMe)

			// Data endpoints
			dataHandler := handlers.NewDataHandler(s.logger)
			r.Get("/data/metrics", dataHandler.GetMetrics)

			// Admin-only routes
			r.Group(func(r chi.Router) {
				r.Use(RequireRole("admin"))

				r.Get("/admin/users", userHandler.ListUsers)
				r.Put("/admin/users/{id}/role", userHandler.UpdateRole)
			})
		})
	})

	s.router = r
}

// Router returns the configured router (useful for testing)
func (s *Server) Router() http.Handler {
	return s.router
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.httpServer = &http.Server{
		Addr:         ":" + s.config.Server.Port,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	s.logger.Infof("Starting server on port %s", s.config.Server.Port)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}

	s.logger.Info("Shutting down server...")
	return s.httpServer.Shutdown(ctx)
}
