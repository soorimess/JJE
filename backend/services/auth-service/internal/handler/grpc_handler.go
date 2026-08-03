package handler

import (
	"context"

	apperr "github.com/soorimess/JJE/pkg/errors"
	pb "github.com/soorimess/JJE/proto/auth"
	"github.com/soorimess/JJE/services/auth-service/internal/service"
)

type AuthGRPCHandler struct {
	pb.UnimplementedAuthServiceServer
	authService *service.AuthService
}

func NewAuthGRPCHandler(authService *service.AuthService) *AuthGRPCHandler {
	return &AuthGRPCHandler{authService: authService}
}

func (h *AuthGRPCHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	userID, token, err := h.authService.Register(ctx, req.GetEmail(), req.GetPassword(), req.GetName())
	if err != nil {
		return nil, apperr.ToGRPCError(err)
	}
	return &pb.RegisterResponse{
		UserId: userID,
		Token:  token,
	}, nil
}

func (h *AuthGRPCHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	userID, token, err := h.authService.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, apperr.ToGRPCError(err)
	}
	return &pb.LoginResponse{
		UserId: userID,
		Token:  token,
	}, nil
}

func (h *AuthGRPCHandler) LdapLogin(ctx context.Context, req *pb.LdapLoginRequest) (*pb.LoginResponse, error) {
	userID, token, err := h.authService.LdapLogin(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, apperr.ToGRPCError(err)
	}
	return &pb.LoginResponse{
		UserId: userID,
		Token:  token,
	}, nil
}

func (h *AuthGRPCHandler) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	userID, email, err := h.authService.ValidateToken(req.GetToken())
	if err != nil {
		return &pb.ValidateTokenResponse{Valid: false}, nil
	}
	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: userID,
		Email:  email,
	}, nil
}
