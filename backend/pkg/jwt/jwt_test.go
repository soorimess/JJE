package jwt

import (
	"testing"

	"github.com/soorimess/JJE/pkg/config"
)

func newTestManager() *Manager {
	return NewManager(config.JWTConfig{
		Secret:      "test-secret-key-for-testing",
		Issuer:      "test-issuer",
		ExpireHours: 1,
	})
}

func TestGenerate_And_Validate(t *testing.T) {
	m := newTestManager()

	token, err := m.Generate("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if token == "" {
		t.Fatal("Generate() returned empty token")
	}

	claims, err := m.Validate(token)
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if claims.UserID != "user-123" {
		t.Errorf("UserID = %q, want %q", claims.UserID, "user-123")
	}
	if claims.Email != "test@example.com" {
		t.Errorf("Email = %q, want %q", claims.Email, "test@example.com")
	}
}

func TestValidate_InvalidToken(t *testing.T) {
	m := newTestManager()

	_, err := m.Validate("invalid.token.string")
	if err == nil {
		t.Error("Validate() should return error for invalid token")
	}
}

func TestValidate_WrongSecret(t *testing.T) {
	m1 := NewManager(config.JWTConfig{Secret: "secret-1", Issuer: "test", ExpireHours: 1})
	m2 := NewManager(config.JWTConfig{Secret: "secret-2", Issuer: "test", ExpireHours: 1})

	token, _ := m1.Generate("user-1", "a@b.com")
	_, err := m2.Validate(token)
	if err == nil {
		t.Error("Validate() should fail when secret doesn't match")
	}
}

func TestValidate_EmptyToken(t *testing.T) {
	m := newTestManager()
	_, err := m.Validate("")
	if err == nil {
		t.Error("Validate() should return error for empty token")
	}
}
