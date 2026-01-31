package user

import (
	"testing"

	"github.com/faizalnurrozi/mbg-project/pkg/password"
)

func TestIsValidRole(t *testing.T) {
	tests := []struct {
		name  string
		role  string
		valid bool
	}{
		{"Admin role", "admin", true},
		{"Manager role", "manager", true},
		{"User role", "user", true},
		{"Invalid role", "invalid", false},
		{"Empty role", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidRole(tt.role)
			if result != tt.valid {
				t.Errorf("IsValidRole(%s) = %v, want %v", tt.role, result, tt.valid)
			}
		})
	}
}

func TestRefreshToken_IsExpired(t *testing.T) {
	// This would require more complex time mocking
	// Just a simple structure test
	token := &RefreshToken{}
	
	// Token with zero time is expired
	if !token.IsExpired() {
		t.Error("Expected zero-time token to be expired")
	}
}

func TestPasswordValidation(t *testing.T) {
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{"Valid password", "password123", true},
		{"Short password", "pass", false},
		{"Empty password", "", false},
		{"Exactly 8 chars", "12345678", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := password.IsValidPassword(tt.password)
			if result != tt.valid {
				t.Errorf("IsValidPassword(%s) = %v, want %v", tt.password, result, tt.valid)
			}
		})
	}
}

func TestPasswordHashAndVerify(t *testing.T) {
	testPassword := "testpassword123"

	// Test hashing
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Error("Hash should not be empty")
	}

	if hash == testPassword {
		t.Error("Hash should not equal plain password")
	}

	// Test verification with correct password
	err = password.Verify(testPassword, hash)
	if err != nil {
		t.Errorf("Password verification failed: %v", err)
	}

	// Test verification with wrong password
	err = password.Verify("wrongpassword", hash)
	if err == nil {
		t.Error("Expected verification to fail with wrong password")
	}
}
