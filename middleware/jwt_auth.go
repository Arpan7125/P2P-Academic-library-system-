package middleware

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"p2p-library/models"
)

// JWTSecret is the secret key used for signing tokens
// In production, this should always be loaded from environment variables
var JWTSecret = []byte(getEnvOrDefault("JWT_SECRET", "super-secret-academic-p2p-key"))

func getEnvOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Claims represents the JWT payload
type Claims struct {
	UserID   models.UserID `json:"user_id"`
	Username string        `json:"username"`
	Role     string        `json:"role"`
	jwt.RegisteredClaims
}

// ContextKey is used for type-safe context value storage
type ContextKey string

const UserContextKey ContextKey = "user_claims"

// ============================================================================
// GO CONCEPT 6: ADVANCED STRING MANIPULATION
// ============================================================================

// ExtractBearerToken parses the Authorization header and safely extracts the token
// Demonstrates advanced Go string manipulation techniques
func ExtractBearerToken(authHeader string) (string, error) {
	// 1. Trim leading and trailing whitespace
	authHeader = strings.TrimSpace(authHeader)
	if authHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	// 2. Safely cut the prefix using strings.CutPrefix (Go 1.20+)
	// This avoids slice out-of-bounds panics if the string is too short
	tokenString, found := strings.CutPrefix(authHeader, "Bearer ")
	if !found {
		// Fallback check: maybe it's lowercase "bearer "
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			tokenString = authHeader[7:]
		} else {
			return "", errors.New("invalid authorization format, expected 'Bearer <token>'")
		}
	}

	// 3. Clean up the extracted token
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return "", errors.New("token is empty")
	}

	// 4. Validate token structure (JWT has 3 parts separated by dots)
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed JWT structure")
	}

	return tokenString, nil
}

// FormatUsername applies formatting rules to a username
// Capitalizes the first letter, ensures no spaces
func FormatUsername(username string) string {
	username = strings.TrimSpace(username)
	if username == "" {
		return ""
	}
	
	// Replace any spaces with hyphens
	username = strings.ReplaceAll(username, " ", "-")
	
	// Capitalize first letter
	first := strings.ToUpper(string(username[0]))
	if len(username) > 1 {
		return first + username[1:]
	}
	return first
}

// ============================================================================
// JWT OPERATIONS
// ============================================================================

// GenerateToken creates a new signed JWT for a user
func GenerateToken(userID models.UserID, username, role string) (string, error) {
	// Enhance the username before embedding in token
	formattedUsername := FormatUsername(username)

	claims := Claims{
		UserID:   userID,
		Username: formattedUsername,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "p2p-library-auth",
			Subject:   string(userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecret)
}

// ValidateToken parses and validates a JWT string
func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return JWTSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// ============================================================================
// HTTP MIDDLEWARE
// ============================================================================

// RequireAuth is a middleware that enforces JWT authentication
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		// Extract token using our advanced string manipulation function
		tokenString, err := ExtractBearerToken(authHeader)
		if err != nil {
			http.Error(w, `{"success":false,"error":"unauthorized: `+err.Error()+`"}`, http.StatusUnauthorized)
			return
		}

		// Validate the token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			http.Error(w, `{"success":false,"error":"unauthorized: invalid or expired token"}`, http.StatusUnauthorized)
			return
		}

		// Add claims to request context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		
		// Also set headers for downstream handlers that expect them
		r.Header.Set("X-User-ID", string(claims.UserID))
		r.Header.Set("X-User-Role", claims.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
