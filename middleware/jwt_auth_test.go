package middleware

import (
	"testing"

	"p2p-library/models"
)

// ============================================================================
// GO CONCEPT: UNIT TESTING AND ERROR HANDLING
// ============================================================================

func TestExtractBearerToken(t *testing.T) {
	// Table-driven tests for string parsing function
	tests := []struct {
		name        string
		header      string
		expectToken string
		expectError bool
	}{
		{
			name:        "Valid Token",
			header:      "Bearer eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectToken: "eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectError: false,
		},
		{
			name:        "Valid Token with weird spacing",
			header:      "  Bearer   eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123   ",
			expectToken: "eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectError: false,
		},
		{
			name:        "Lowercase bearer",
			header:      "bearer eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectToken: "eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectError: false,
		},
		{
			name:        "Missing prefix",
			header:      "eyJhbGciOiJIUzI1Ni.eyJ1c2VyaWQiOiJhbGljZSJ9.signature123",
			expectToken: "",
			expectError: true,
		},
		{
			name:        "Malformed JWT (no dots)",
			header:      "Bearer just-a-random-string",
			expectToken: "",
			expectError: true,
		},
		{
			name:        "Empty header",
			header:      "",
			expectToken: "",
			expectError: true,
		},
		{
			name:        "Only prefix",
			header:      "Bearer ",
			expectToken: "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := ExtractBearerToken(tt.header)
			
			if tt.expectError && err == nil {
				t.Errorf("Expected an error but got nil")
			}
			
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
			
			if token != tt.expectToken {
				t.Errorf("Expected token %q, got %q", tt.expectToken, token)
			}
		})
	}
}

func TestFormatUsername(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"alice", "Alice"},
		{"bob smith", "Bob-smith"},
		{"   charlie   ", "Charlie"},
		{"diana-marie", "Diana-marie"},
		{"e", "E"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := FormatUsername(tt.input); got != tt.expected {
				t.Errorf("FormatUsername(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestGenerateAndValidateToken(t *testing.T) {
	// Temporarily override secret for testing
	originalSecret := JWTSecret
	JWTSecret = []byte("test-secret-key-123456789")
	defer func() { JWTSecret = originalSecret }()

	userID := models.UserID("test-user-001")
	username := "john doe"
	role := "admin"

	// 1. Generate Token
	tokenString, err := GenerateToken(userID, username, role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}
	
	if tokenString == "" {
		t.Fatal("Generated token is empty")
	}

	// 2. Validate the generated token
	claims, err := ValidateToken(tokenString)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	// 3. Verify assertions
	if claims.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
	}
	
	if claims.Role != role {
		t.Errorf("Expected Role %s, got %s", role, claims.Role)
	}
	
	// FormatUsername should have transformed "john doe" into "John-doe"
	if claims.Username != "John-doe" {
		t.Errorf("Expected Username %s, got %s", "John-doe", claims.Username)
	}
}

func TestValidateTamperedToken(t *testing.T) {
	// A valid structure but signed with different key
	tokenString := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoidGVzdC11c2VyLTAwMSIsInVzZXJuYW1lIjoiSm9obi1kb2UiLCJyb2xlIjoiYWRtaW4iLCJpc3MiOiJwMnAtbGlicmFyeS1hdXRoIiwic3ViIjoidGVzdC11c2VyLTAwMSIsImF1ZCI6bnVsbCwiZXhwIjoxNzI4NTU0MzU3LCJuYmYiOjE3MjUyODIzNTcsImlhdCI6MTcyNTI4MjM1N30.randomInvalidSignature"
	
	_, err := ValidateToken(tokenString)
	if err == nil {
		t.Fatal("Expected error when validating tampered token, got nil")
	}
}
