package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/ir1keren/restful-api/internal/user"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrInvalidCredentials is returned when credentials are invalid
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidToken is returned when token is invalid
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired is returned when token is expired
	ErrTokenExpired = errors.New("token expired")
)

// TokenPair represents an access and refresh token pair
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds until access token expires
}

// Claims represents JWT claims
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Service handles authentication operations
type Service struct {
	userStorage    user.Storage
	refreshStorage RefreshTokenStorage
	jwtSecret      string
	accessTTL      time.Duration
	refreshTTL     time.Duration
	bcryptCost     int
}

// NewService creates a new auth service
func NewService(
	userStorage user.Storage,
	refreshStorage RefreshTokenStorage,
	jwtSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	bcryptCost int,
) *Service {
	return &Service{
		userStorage:    userStorage,
		refreshStorage: refreshStorage,
		jwtSecret:      jwtSecret,
		accessTTL:      accessTTL,
		refreshTTL:     refreshTTL,
		bcryptCost:     bcryptCost,
	}
}

// Register creates a new user
func (s *Service) Register(email, password string, role user.Role) (*user.User, error) {
	// Validate role
	if !user.ValidateRole(string(role)) {
		return nil, user.ErrInvalidRole
	}

	// Hash password
	passwordHash, err := s.hashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create user
	now := time.Now()
	newUser := &user.User{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userStorage.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// Login authenticates a user and returns tokens
func (s *Service) Login(email, password string) (*TokenPair, error) {
	// Get user by email
	u, err := s.userStorage.GetByEmail(email)
	if err != nil {
		if err == user.ErrUserNotFound {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Verify password
	if !s.verifyPassword(password, u.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Generate tokens
	return s.generateTokenPair(u)
}

// Refresh generates a new access token from a refresh token
func (s *Service) Refresh(refreshToken string) (*TokenPair, error) {
	// Parse refresh token
	token, err := jwt.ParseWithClaims(refreshToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Check if token is revoked
	jti := claims.ID
	if !s.refreshStorage.IsValid(jti) {
		return nil, ErrInvalidToken
	}

	// Get user
	u, err := s.userStorage.GetByID(claims.UserID)
	if err != nil {
		return nil, err
	}

	// Generate new token pair
	return s.generateTokenPair(u)
}

// Logout revokes a refresh token
func (s *Service) Logout(refreshToken string) error {
	// Parse refresh token to get JTI
	token, err := jwt.ParseWithClaims(refreshToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return ErrInvalidToken
	}

	// Revoke token
	return s.refreshStorage.Revoke(claims.ID)
}

// generateTokenPair generates an access and refresh token pair
func (s *Service) generateTokenPair(u *user.User) (*TokenPair, error) {
	now := time.Now()

	// Generate access token
	accessClaims := &Claims{
		UserID: u.ID,
		Email:  u.Email,
		Role:   string(u.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	// Generate refresh token with JTI for revocation
	jti := uuid.New().String()
	refreshClaims := &Claims{
		UserID: u.ID,
		Email:  u.Email,
		Role:   string(u.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	// Store refresh token
	if err := s.refreshStorage.Store(jti, u.ID, s.refreshTTL); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, nil
}

// hashPassword hashes a password using bcrypt
func (s *Service) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// verifyPassword verifies a password against a hash
func (s *Service) verifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// HashPassword is a helper function to hash passwords (exported for testing)
func HashPassword(password string, cost int) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword is a helper function to verify passwords (exported for testing)
func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
