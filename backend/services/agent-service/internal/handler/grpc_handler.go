package handler

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperr "github.com/soorimess/JJE/pkg/errors"
	"github.com/soorimess/JJE/pkg/logger"
	pb "github.com/soorimess/JJE/proto/agent"
	"github.com/soorimess/JJE/services/agent-service/internal/model"
	"github.com/soorimess/JJE/services/agent-service/internal/repository"
)

type AgentGRPCHandler struct {
	pb.UnimplementedAgentServiceServer
	agentRepo    *repository.AgentRepository
	chainRepo    *repository.ChainRepository
	providerRepo *repository.LLMProviderRepository
}

func NewAgentGRPCHandler(agentRepo *repository.AgentRepository, chainRepo *repository.ChainRepository, providerRepo *repository.LLMProviderRepository) *AgentGRPCHandler {
	return &AgentGRPCHandler{agentRepo: agentRepo, chainRepo: chainRepo, providerRepo: providerRepo}
}

// ── Agent CRUD ──────────────────────────────────────────────

func (h *AgentGRPCHandler) CreateAgent(ctx context.Context, req *pb.CreateAgentRequest) (*pb.AgentResponse, error) {
	a := &model.Agent{
		UserID:            req.GetUserId(),
		Name:              req.GetName(),
		LLMAddress:        req.GetLlmAddress(),
		SystemPrompt:      req.GetSystemPrompt(),
		ConfigJSON:        req.GetConfigJson(),
		LLMProviderID:     req.GetLlmProviderId(),
		Temperature:       req.GetTemperature(),
		TopP:              req.GetTopP(),
		MaxTokens:         int(req.GetMaxTokens()),
		FrequencyPenalty:  req.GetFrequencyPenalty(),
		TopK:              int(req.GetTopK()),
		RepetitionPenalty: req.GetRepetitionPenalty(),
		PresencePenalty:   req.GetPresencePenalty(),
	}
	if a.ConfigJSON == "" {
		a.ConfigJSON = "{}"
	}
	created, err := h.agentRepo.Create(ctx, a)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create agent", err))
	}
	return agentToProto(created), nil
}

func (h *AgentGRPCHandler) GetAgent(ctx context.Context, req *pb.GetAgentRequest) (*pb.AgentResponse, error) {
	a, err := h.agentRepo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get agent", err))
	}
	if a == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("agent", req.GetId()))
	}
	h.resolveProvider(ctx, a)
	return agentToProto(a), nil
}

func (h *AgentGRPCHandler) ListAgents(ctx context.Context, req *pb.ListAgentsRequest) (*pb.ListAgentsResponse, error) {
	agents, total, err := h.agentRepo.List(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetLimit()))
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list agents", err))
	}
	resp := &pb.ListAgentsResponse{Total: int32(total)}
	for _, a := range agents {
		h.resolveProvider(ctx, a)
		resp.Agents = append(resp.Agents, agentToProto(a))
	}
	return resp, nil
}

func (h *AgentGRPCHandler) UpdateAgent(ctx context.Context, req *pb.UpdateAgentRequest) (*pb.AgentResponse, error) {
	a := &model.Agent{
		ID: req.GetId(), UserID: req.GetUserId(),
		Name: req.GetName(), LLMAddress: req.GetLlmAddress(),
		SystemPrompt: req.GetSystemPrompt(), ConfigJSON: req.GetConfigJson(),
		LLMProviderID: req.GetLlmProviderId(), Temperature: req.GetTemperature(),
		TopP: req.GetTopP(), MaxTokens: int(req.GetMaxTokens()), FrequencyPenalty: req.GetFrequencyPenalty(),
		TopK: int(req.GetTopK()), RepetitionPenalty: req.GetRepetitionPenalty(), PresencePenalty: req.GetPresencePenalty(),
	}
	if a.ConfigJSON == "" {
		a.ConfigJSON = "{}"
	}
	updated, err := h.agentRepo.Update(ctx, a)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update agent", err))
	}
	if updated == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("agent", req.GetId()))
	}
	return agentToProto(updated), nil
}

func (h *AgentGRPCHandler) DeleteAgent(ctx context.Context, req *pb.DeleteAgentRequest) (*pb.DeleteResponse, error) {
	if err := h.agentRepo.Delete(ctx, req.GetId(), req.GetUserId()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("agent", req.GetId()))
	}
	return &pb.DeleteResponse{Success: true}, nil
}

// ── Chain CRUD ──────────────────────────────────────────────

func (h *AgentGRPCHandler) CreateChain(ctx context.Context, req *pb.CreateChainRequest) (*pb.ChainResponse, error) {
	c := &model.Chain{UserID: req.GetUserId(), Name: req.GetName(), Description: req.GetDescription()}
	for _, a := range req.GetAgents() {
		c.Members = append(c.Members, model.ChainMember{AgentID: a.GetAgentId(), Position: int(a.GetPosition())})
	}
	created, err := h.chainRepo.Create(ctx, c)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create chain", err))
	}
	return chainToProto(created), nil
}

func (h *AgentGRPCHandler) GetChain(ctx context.Context, req *pb.GetChainRequest) (*pb.ChainResponse, error) {
	c, err := h.chainRepo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get chain", err))
	}
	if c == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("chain", req.GetId()))
	}
	return chainToProto(c), nil
}

func (h *AgentGRPCHandler) ListChains(ctx context.Context, req *pb.ListChainsRequest) (*pb.ListChainsResponse, error) {
	chains, total, err := h.chainRepo.List(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetLimit()))
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list chains", err))
	}
	resp := &pb.ListChainsResponse{Total: int32(total)}
	for _, c := range chains {
		resp.Chains = append(resp.Chains, chainToProto(c))
	}
	return resp, nil
}

func (h *AgentGRPCHandler) UpdateChain(ctx context.Context, req *pb.UpdateChainRequest) (*pb.ChainResponse, error) {
	c := &model.Chain{ID: req.GetId(), UserID: req.GetUserId(), Name: req.GetName(), Description: req.GetDescription()}
	for _, a := range req.GetAgents() {
		c.Members = append(c.Members, model.ChainMember{AgentID: a.GetAgentId(), Position: int(a.GetPosition())})
	}
	updated, err := h.chainRepo.Update(ctx, c)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update chain", err))
	}
	if updated == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("chain", req.GetId()))
	}
	return chainToProto(updated), nil
}

func (h *AgentGRPCHandler) DeleteChain(ctx context.Context, req *pb.DeleteChainRequest) (*pb.DeleteResponse, error) {
	if err := h.chainRepo.Delete(ctx, req.GetId(), req.GetUserId()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("chain", req.GetId()))
	}
	return &pb.DeleteResponse{Success: true}, nil
}

// ── Provider Resolution ─────────────────────────────────────

func (h *AgentGRPCHandler) resolveProvider(ctx context.Context, a *model.Agent) {
	if a.LLMProviderID == "" || h.providerRepo == nil {
		return
	}
	provider, err := h.providerRepo.GetByID(ctx, a.LLMProviderID, a.UserID)
	if err != nil || provider == nil {
		logger.Log.Warnw("failed to resolve llm provider for agent", "agent_id", a.ID, "provider_id", a.LLMProviderID, "error", err)
		return
	}
	if a.LLMAddress == "" {
		a.LLMAddress = provider.BaseURL
	}

	var cfg map[string]interface{}
	_ = json.Unmarshal([]byte(a.ConfigJSON), &cfg)
	if cfg == nil {
		cfg = map[string]interface{}{}
	}
	if cfg["llm_token"] == nil || cfg["llm_token"] == "" {
		cfg["llm_token"] = provider.APIToken
	}
	if ts, _ := cfg["timeout_seconds"].(float64); ts == 0 && provider.TimeoutSeconds > 0 {
		cfg["timeout_seconds"] = provider.TimeoutSeconds
	}
	data, _ := json.Marshal(cfg)
	a.ConfigJSON = string(data)

	if a.Temperature == 0 && provider.DefaultTemperature != 0 {
		a.Temperature = provider.DefaultTemperature
	}
	if a.TopP == 0 && provider.DefaultTopP != 0 {
		a.TopP = provider.DefaultTopP
	}
	if a.MaxTokens == 0 && provider.DefaultMaxTokens != 0 {
		a.MaxTokens = provider.DefaultMaxTokens
	}
	if a.FrequencyPenalty == 0 && provider.DefaultFrequencyPenalty != 0 {
		a.FrequencyPenalty = provider.DefaultFrequencyPenalty
	}
	if a.TopK == 0 && provider.DefaultTopK != 0 {
		a.TopK = provider.DefaultTopK
	}
	if a.RepetitionPenalty == 0 && provider.DefaultRepetitionPenalty != 0 {
		a.RepetitionPenalty = provider.DefaultRepetitionPenalty
	}
	if a.PresencePenalty == 0 && provider.DefaultPresencePenalty != 0 {
		a.PresencePenalty = provider.DefaultPresencePenalty
	}
}

// ── Converters ──────────────────────────────────────────────

func agentToProto(a *model.Agent) *pb.AgentResponse {
	return &pb.AgentResponse{
		Id: a.ID, UserId: a.UserID, Name: a.Name,
		LlmAddress: a.LLMAddress, SystemPrompt: a.SystemPrompt, ConfigJson: a.ConfigJSON,
		CreatedAt: timestamppb.New(a.CreatedAt), UpdatedAt: timestamppb.New(a.UpdatedAt),
		LlmProviderId: a.LLMProviderID, Temperature: a.Temperature,
		TopP: a.TopP, MaxTokens: int32(a.MaxTokens), FrequencyPenalty: a.FrequencyPenalty,
		TopK: int32(a.TopK), RepetitionPenalty: a.RepetitionPenalty, PresencePenalty: a.PresencePenalty,
	}
}

func chainToProto(c *model.Chain) *pb.ChainResponse {
	resp := &pb.ChainResponse{
		Id: c.ID, UserId: c.UserID, Name: c.Name, Description: c.Description,
		CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt),
	}
	for _, m := range c.Members {
		resp.Agents = append(resp.Agents, &pb.ChainAgent{AgentId: m.AgentID, Position: int32(m.Position)})
	}
	return resp
}
