package handler

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperr "github.com/soorimess/JJE/pkg/errors"
	pb "github.com/soorimess/JJE/proto/llm_provider"
	"github.com/soorimess/JJE/services/agent-service/internal/model"
	"github.com/soorimess/JJE/services/agent-service/internal/repository"
)

type LLMProviderGRPCHandler struct {
	pb.UnimplementedLLMProviderServiceServer
	repo *repository.LLMProviderRepository
}

func NewLLMProviderGRPCHandler(repo *repository.LLMProviderRepository) *LLMProviderGRPCHandler {
	return &LLMProviderGRPCHandler{repo: repo}
}

func (h *LLMProviderGRPCHandler) CreateProvider(ctx context.Context, req *pb.CreateProviderRequest) (*pb.ProviderResponse, error) {
	p := &model.LLMProvider{
		UserID:                   req.GetUserId(),
		Name:                     req.GetName(),
		BaseURL:                  req.GetBaseUrl(),
		APIToken:                 req.GetApiToken(),
		OpenAICompatible:         req.GetOpenaiCompatible(),
		TimeoutSeconds:           int(req.GetTimeoutSeconds()),
		DefaultTemperature:       req.GetDefaultTemperature(),
		DefaultTopP:              req.GetDefaultTopP(),
		DefaultMaxTokens:         int(req.GetDefaultMaxTokens()),
		DefaultFrequencyPenalty:  req.GetDefaultFrequencyPenalty(),
		DefaultTopK:              int(req.GetDefaultTopK()),
		DefaultRepetitionPenalty: req.GetDefaultRepetitionPenalty(),
		DefaultPresencePenalty:   req.GetDefaultPresencePenalty(),
	}
	created, err := h.repo.Create(ctx, p)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create llm provider", err))
	}
	return providerToProto(created), nil
}

func (h *LLMProviderGRPCHandler) GetProvider(ctx context.Context, req *pb.GetProviderRequest) (*pb.ProviderResponse, error) {
	p, err := h.repo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get llm provider", err))
	}
	if p == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("llm_provider", req.GetId()))
	}
	return providerToProto(p), nil
}

func (h *LLMProviderGRPCHandler) ListProviders(ctx context.Context, req *pb.ListProvidersRequest) (*pb.ListProvidersResponse, error) {
	providers, total, err := h.repo.List(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetLimit()))
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list llm providers", err))
	}
	resp := &pb.ListProvidersResponse{Total: int32(total)}
	for _, p := range providers {
		resp.Providers = append(resp.Providers, providerToProto(p))
	}
	return resp, nil
}

func (h *LLMProviderGRPCHandler) UpdateProvider(ctx context.Context, req *pb.UpdateProviderRequest) (*pb.ProviderResponse, error) {
	p := &model.LLMProvider{
		ID:                       req.GetId(),
		UserID:                   req.GetUserId(),
		Name:                     req.GetName(),
		BaseURL:                  req.GetBaseUrl(),
		APIToken:                 req.GetApiToken(),
		OpenAICompatible:         req.GetOpenaiCompatible(),
		TimeoutSeconds:           int(req.GetTimeoutSeconds()),
		DefaultTemperature:       req.GetDefaultTemperature(),
		DefaultTopP:              req.GetDefaultTopP(),
		DefaultMaxTokens:         int(req.GetDefaultMaxTokens()),
		DefaultFrequencyPenalty:  req.GetDefaultFrequencyPenalty(),
		DefaultTopK:              int(req.GetDefaultTopK()),
		DefaultRepetitionPenalty: req.GetDefaultRepetitionPenalty(),
		DefaultPresencePenalty:   req.GetDefaultPresencePenalty(),
	}
	updated, err := h.repo.Update(ctx, p)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update llm provider", err))
	}
	if updated == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("llm_provider", req.GetId()))
	}
	return providerToProto(updated), nil
}

func (h *LLMProviderGRPCHandler) DeleteProvider(ctx context.Context, req *pb.DeleteProviderRequest) (*pb.DeleteProviderResponse, error) {
	if err := h.repo.Delete(ctx, req.GetId(), req.GetUserId()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("llm_provider", req.GetId()))
	}
	return &pb.DeleteProviderResponse{Success: true}, nil
}

func providerToProto(p *model.LLMProvider) *pb.ProviderResponse {
	return &pb.ProviderResponse{
		Id:                       p.ID,
		UserId:                   p.UserID,
		Name:                     p.Name,
		BaseUrl:                  p.BaseURL,
		ApiToken:                 p.APIToken,
		OpenaiCompatible:         p.OpenAICompatible,
		TimeoutSeconds:           int32(p.TimeoutSeconds),
		DefaultTemperature:       p.DefaultTemperature,
		DefaultTopP:              p.DefaultTopP,
		DefaultMaxTokens:         int32(p.DefaultMaxTokens),
		DefaultFrequencyPenalty:  p.DefaultFrequencyPenalty,
		DefaultTopK:              int32(p.DefaultTopK),
		DefaultRepetitionPenalty: p.DefaultRepetitionPenalty,
		DefaultPresencePenalty:   p.DefaultPresencePenalty,
		CreatedAt:                timestamppb.New(p.CreatedAt),
		UpdatedAt:                timestamppb.New(p.UpdatedAt),
	}
}
