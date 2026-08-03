package service

import (
	"context"
	"testing"

	"github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/jwt"
	"github.com/soorimess/JJE/services/auth-service/internal/model"
	"github.com/soorimess/JJE/services/auth-service/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// mockDB implements a minimal in-memory user store for testing.
type mockDB struct {
	users map[string]*model.User
}

func newMockService() (*AuthService, *mockDB) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})
	db := &mockDB{users: make(map[string]*model.User)}
	// We can't use the real repository (needs pgxpool), so we test
	// the exported AuthService methods end-to-end using a real
	// repository connected to testcontainers in integration tests.
	// Here we test the logic at the service layer boundary.
	_ = db
	_ = jwtMgr
	return nil, db
}

// Instead, we test the auth logic directly with a helper that
// mimics what the service does, to validate bcrypt + jwt flow.

func TestPasswordHashAndCompare(t *testing.T) {
	password := "mysecretpassword"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil {
		t.Error("password should match")
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("wrong")); err == nil {
		t.Error("wrong password should not match")
	}
}

func TestRegisterLoginFlow(t *testing.T) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &model.User{
		ID: "user-1", Email: "test@example.com",
		PasswordHash: string(hash), Name: "Test",
	}

	// Simulate login: compare password, generate token
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("password123")); err != nil {
		t.Fatal("password should match")
	}

	token, err := jwtMgr.Generate(user.ID, user.Email)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := jwtMgr.Validate(token)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", claims.UserID, "user-1")
	}
}

func TestRegisterValidation(t *testing.T) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})
	// Pass nil repo — we expect the validation to fail before repo is used
	svc := NewAuthService(&repository.UserRepository{}, jwtMgr, nil)

	tests := []struct {
		name     string
		email    string
		password string
		userName string
	}{
		{"empty email", "", "pass123", "Test"},
		{"empty password", "a@b.com", "", "Test"},
		{"empty name", "a@b.com", "pass123", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := svc.Register(context.Background(), tt.email, tt.password, tt.userName)
			if err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestValidateTokenEmpty(t *testing.T) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})
	svc := NewAuthService(&repository.UserRepository{}, jwtMgr, nil)

	_, _, err := svc.ValidateToken("")
	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})
	svc := NewAuthService(&repository.UserRepository{}, jwtMgr, nil)

	_, _, err := svc.ValidateToken("invalid.jwt.token")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestValidateTokenValid(t *testing.T) {
	jwtMgr := jwt.NewManager(config.JWTConfig{
		Secret: "test-secret", Issuer: "test", ExpireHours: 1,
	})
	svc := NewAuthService(&repository.UserRepository{}, jwtMgr, nil)

	token, _ := jwtMgr.Generate("user-42", "x@y.com")
	userID, email, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if userID != "user-42" {
		t.Errorf("userID = %q, want %q", userID, "user-42")
	}
	if email != "x@y.com" {
		t.Errorf("email = %q, want %q", email, "x@y.com")
	}
}
