package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	apperr "github.com/soorimess/JJE/pkg/errors"
	"github.com/soorimess/JJE/pkg/jwt"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/services/auth-service/internal/repository"
)

type AuthService struct {
	userRepo   *repository.UserRepository
	jwtManager *jwt.Manager
	ldap       *LDAPClient
}

func NewAuthService(userRepo *repository.UserRepository, jwtManager *jwt.Manager, ldap *LDAPClient) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		ldap:       ldap,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, name string) (userID, token string, err error) {
	if email == "" || password == "" || name == "" {
		return "", "", apperr.NewBadRequest("email, password, and name are required")
	}

	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", apperr.NewInternal("check existing user", err)
	}
	if existing != nil {
		return "", "", apperr.NewConflict("user with this email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", "", apperr.NewInternal("hash password", err)
	}

	user, err := s.userRepo.Create(ctx, email, string(hash), name)
	if err != nil {
		return "", "", apperr.NewInternal("create user", err)
	}

	token, err = s.jwtManager.Generate(user.ID, user.Email)
	if err != nil {
		return "", "", apperr.NewInternal("generate token", err)
	}

	return user.ID, token, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (userID, token string, err error) {
	if email == "" || password == "" {
		return "", "", apperr.NewBadRequest("email and password are required")
	}

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", apperr.NewInternal("find user", err)
	}
	if user == nil {
		return "", "", apperr.NewUnauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", apperr.NewUnauthorized("invalid email or password")
	}

	token, err = s.jwtManager.Generate(user.ID, user.Email)
	if err != nil {
		return "", "", apperr.NewInternal("generate token", err)
	}

	return user.ID, token, nil
}

func (s *AuthService) ValidateToken(tokenStr string) (userID, email string, err error) {
	if tokenStr == "" {
		return "", "", apperr.NewBadRequest("token is required")
	}

	claims, err := s.jwtManager.Validate(tokenStr)
	if err != nil {
		return "", "", apperr.NewUnauthorized(fmt.Sprintf("invalid token: %v", err))
	}

	return claims.UserID, claims.Email, nil
}

func (s *AuthService) LdapLogin(ctx context.Context, username, password string) (userID, token string, err error) {
	if s.ldap == nil || !s.ldap.Enabled() {
		return "", "", apperr.NewBadRequest("LDAP authentication is not enabled")
	}
	if username == "" || password == "" {
		return "", "", apperr.NewBadRequest("username and password are required")
	}

	ldapUser, err := s.ldap.Authenticate(username, password)
	if err != nil {
		logger.Log.Warnw("ldap authentication failed", "username", username, "error", err)
		return "", "", apperr.NewUnauthorized("invalid LDAP credentials")
	}

	user, err := s.userRepo.FindByEmail(ctx, ldapUser.Email)
	if err != nil {
		return "", "", apperr.NewInternal("find user", err)
	}

	if user == nil {
		randomBytes := make([]byte, 32)
		rand.Read(randomBytes)
		placeholderHash, _ := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(randomBytes)), bcrypt.DefaultCost)

		user, err = s.userRepo.Create(ctx, ldapUser.Email, string(placeholderHash), ldapUser.Name)
		if err != nil {
			return "", "", apperr.NewInternal("auto-provision ldap user", err)
		}
		logger.Log.Infow("auto-provisioned LDAP user", "email", ldapUser.Email, "user_id", user.ID)
	}

	token, err = s.jwtManager.Generate(user.ID, user.Email)
	if err != nil {
		return "", "", apperr.NewInternal("generate token", err)
	}

	return user.ID, token, nil
}
