package handler

import (
	"context"
	"fmt"

	apperr "github.com/soorimess/JJE/pkg/errors"
	pb "github.com/soorimess/JJE/proto/judge"
	"github.com/soorimess/JJE/services/judge-service/internal/repository"
	"github.com/soorimess/JJE/services/judge-service/internal/service"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type JudgeGRPCHandler struct {
	pb.UnimplementedJudgeServiceServer
	judgeSvc  *service.JudgeService
	repo      *repository.JudgeRepository
	panelRepo *repository.PanelRepository
}

func NewJudgeGRPCHandler(judgeSvc *service.JudgeService, repo *repository.JudgeRepository, panelRepo *repository.PanelRepository) *JudgeGRPCHandler {
	return &JudgeGRPCHandler{judgeSvc: judgeSvc, repo: repo, panelRepo: panelRepo}
}

// ── CRUD ────────────────────────────────────────────────────

func (h *JudgeGRPCHandler) CreateJudge(ctx context.Context, req *pb.CreateJudgeRequest) (*pb.JudgeResponse, error) {
	j := &repository.Judge{
		UserID:            req.GetUserId(),
		Name:              req.GetName(),
		Role:              protoRoleToString(req.GetRole()),
		LLMEndpoint:       req.GetLlmEndpoint(),
		LLMModel:          req.GetLlmModel(),
		LLMToken:          req.GetLlmToken(),
		SystemPrompt:      req.GetSystemPrompt(),
		Temperature:       req.GetTemperature(),
		OpenAICompatible:  req.GetOpenaiCompatible(),
		TimeoutSeconds:    int(req.GetTimeoutSeconds()),
		LLMProviderID:     req.GetLlmProviderId(),
		TopP:              req.GetTopP(),
		MaxTokens:         int(req.GetMaxTokens()),
		FrequencyPenalty:  req.GetFrequencyPenalty(),
		TopK:              int(req.GetTopK()),
		RepetitionPenalty: req.GetRepetitionPenalty(),
		PresencePenalty:   req.GetPresencePenalty(),
	}
	created, err := h.repo.Create(ctx, j)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create judge", err))
	}
	return judgeToProto(created), nil
}

func (h *JudgeGRPCHandler) GetJudge(ctx context.Context, req *pb.GetJudgeRequest) (*pb.JudgeResponse, error) {
	j, err := h.repo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("judge", req.GetId()))
	}
	return judgeToProto(j), nil
}

func (h *JudgeGRPCHandler) ListJudges(ctx context.Context, req *pb.ListJudgesRequest) (*pb.ListJudgesResponse, error) {
	page := int(req.GetPage())
	limit := int(req.GetLimit())
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	judges, total, err := h.repo.ListByUser(ctx, req.GetUserId(), limit, offset)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list judges", err))
	}
	resp := &pb.ListJudgesResponse{Total: int32(total)}
	for _, j := range judges {
		resp.Judges = append(resp.Judges, judgeToProto(j))
	}
	return resp, nil
}

func (h *JudgeGRPCHandler) UpdateJudge(ctx context.Context, req *pb.UpdateJudgeRequest) (*pb.JudgeResponse, error) {
	j := &repository.Judge{
		ID:                req.GetId(),
		UserID:            req.GetUserId(),
		Name:              req.GetName(),
		Role:              protoRoleToString(req.GetRole()),
		LLMEndpoint:       req.GetLlmEndpoint(),
		LLMModel:          req.GetLlmModel(),
		LLMToken:          req.GetLlmToken(),
		SystemPrompt:      req.GetSystemPrompt(),
		Temperature:       req.GetTemperature(),
		OpenAICompatible:  req.GetOpenaiCompatible(),
		TimeoutSeconds:    int(req.GetTimeoutSeconds()),
		LLMProviderID:     req.GetLlmProviderId(),
		TopP:              req.GetTopP(),
		MaxTokens:         int(req.GetMaxTokens()),
		FrequencyPenalty:  req.GetFrequencyPenalty(),
		TopK:              int(req.GetTopK()),
		RepetitionPenalty: req.GetRepetitionPenalty(),
		PresencePenalty:   req.GetPresencePenalty(),
	}
	updated, err := h.repo.Update(ctx, j)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update judge", err))
	}
	return judgeToProto(updated), nil
}

func (h *JudgeGRPCHandler) DeleteJudge(ctx context.Context, req *pb.DeleteJudgeRequest) (*pb.DeleteJudgeResponse, error) {
	if err := h.repo.Delete(ctx, req.GetId(), req.GetUserId()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("delete judge", err))
	}
	return &pb.DeleteJudgeResponse{Success: true}, nil
}

// ── Panels ──────────────────────────────────────────────────

func (h *JudgeGRPCHandler) CreatePanel(ctx context.Context, req *pb.CreatePanelRequest) (*pb.PanelResponse, error) {
	p := &repository.Panel{
		UserID:       req.GetUserId(),
		Name:         req.GetName(),
		FinalJudgeID: req.GetFinalJudgeId(),
	}
	for _, id := range req.GetJuryJudgeIds() {
		p.JuryMembers = append(p.JuryMembers, repository.PanelJury{JudgeID: id})
	}
	created, err := h.panelRepo.Create(ctx, p)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create panel", err))
	}
	return panelToProto(created), nil
}

func (h *JudgeGRPCHandler) GetPanel(ctx context.Context, req *pb.GetPanelRequest) (*pb.PanelResponse, error) {
	p, err := h.panelRepo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get panel", err))
	}
	if p == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("panel", req.GetId()))
	}
	return panelToProto(p), nil
}

func (h *JudgeGRPCHandler) ListPanels(ctx context.Context, req *pb.ListPanelsRequest) (*pb.ListPanelsResponse, error) {
	page := int(req.GetPage())
	limit := int(req.GetLimit())
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	panels, total, err := h.panelRepo.List(ctx, req.GetUserId(), limit, offset)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list panels", err))
	}
	resp := &pb.ListPanelsResponse{Total: int32(total)}
	for _, p := range panels {
		resp.Panels = append(resp.Panels, panelToProto(p))
	}
	return resp, nil
}

func (h *JudgeGRPCHandler) UpdatePanel(ctx context.Context, req *pb.UpdatePanelRequest) (*pb.PanelResponse, error) {
	p := &repository.Panel{
		ID:           req.GetId(),
		UserID:       req.GetUserId(),
		Name:         req.GetName(),
		FinalJudgeID: req.GetFinalJudgeId(),
	}
	for _, id := range req.GetJuryJudgeIds() {
		p.JuryMembers = append(p.JuryMembers, repository.PanelJury{JudgeID: id})
	}
	updated, err := h.panelRepo.Update(ctx, p)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update panel", err))
	}
	if updated == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("panel", req.GetId()))
	}
	return panelToProto(updated), nil
}

func (h *JudgeGRPCHandler) DeletePanel(ctx context.Context, req *pb.DeletePanelRequest) (*pb.DeleteJudgeResponse, error) {
	if err := h.panelRepo.Delete(ctx, req.GetId(), req.GetUserId()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("delete panel", err))
	}
	return &pb.DeleteJudgeResponse{Success: true}, nil
}

// ── Judging ─────────────────────────────────────────────────

func (h *JudgeGRPCHandler) JudgeItem(ctx context.Context, req *pb.JudgeItemRequest) (*pb.JudgeItemResponse, error) {
	return nil, apperr.ToGRPCError(apperr.NewInternal("judge item", fmt.Errorf("deprecated: use JudgeBatch with a judge_panel_id")))
}

func (h *JudgeGRPCHandler) JudgeBatch(ctx context.Context, req *pb.JudgeBatchRequest) (*pb.JudgeBatchResponse, error) {
	var totalScore, maxPossible int
	var results []*pb.BatchItemResult

	panelID := req.GetJudgePanelId()
	if panelID == "" {
		return nil, apperr.ToGRPCError(apperr.NewInternal("judge batch", fmt.Errorf("judge_panel_id is required")))
	}

	for _, item := range req.GetExpectedItems() {
		maxPossible += int(item.GetMaxScore())

		result, err := h.judgeSvc.JudgeItem(ctx,
			req.GetOriginalInput(), req.GetAgentResponse(), item.GetInfoDescription(), int(item.GetMaxScore()), panelID)
		if err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("judge batch item", err))
		}

		totalScore += result.ScoreAwarded

		var pbVotes []*pb.JudgeVote
		for _, v := range result.Votes {
			pbVotes = append(pbVotes, &pb.JudgeVote{
				JudgeId: v.JudgeID, JudgeName: v.JudgeName, Vote: v.VotePass, Confidence: v.Confidence, Reasoning: v.Reasoning,
			})
		}

		reasoning := result.Reasoning
		if result.FinalJudgeName != "" {
			reasoning = "[" + result.FinalJudgeName + "] " + reasoning
		}

		results = append(results, &pb.BatchItemResult{
			ExpectedInfoId: item.GetId(), Passed: result.Passed,
			ScoreAwarded: int32(result.ScoreAwarded), Reasoning: reasoning,
			Votes: pbVotes,
		})
	}

	return &pb.JudgeBatchResponse{
		Results: results, TotalScore: int32(totalScore), MaxPossibleScore: int32(maxPossible),
	}, nil
}

// ── Helpers ─────────────────────────────────────────────────

func protoRoleToString(r pb.JudgeRole) string {
	if r == pb.JudgeRole_FINAL {
		return "final"
	}
	return "jury"
}

func stringRoleToProto(r string) pb.JudgeRole {
	if r == "final" {
		return pb.JudgeRole_FINAL
	}
	return pb.JudgeRole_JURY
}

func judgeToProto(j *repository.Judge) *pb.JudgeResponse {
	return &pb.JudgeResponse{
		Id:                j.ID,
		UserId:            j.UserID,
		Name:              j.Name,
		Role:              stringRoleToProto(j.Role),
		LlmEndpoint:       j.LLMEndpoint,
		LlmModel:          j.LLMModel,
		LlmToken:          j.LLMToken,
		SystemPrompt:      j.SystemPrompt,
		Temperature:       j.Temperature,
		OpenaiCompatible:  j.OpenAICompatible,
		TimeoutSeconds:    int32(j.TimeoutSeconds),
		LlmProviderId:     j.LLMProviderID,
		TopP:              j.TopP,
		MaxTokens:         int32(j.MaxTokens),
		FrequencyPenalty:  j.FrequencyPenalty,
		TopK:              int32(j.TopK),
		RepetitionPenalty: j.RepetitionPenalty,
		PresencePenalty:   j.PresencePenalty,
		CreatedAt:         timestamppb.New(j.CreatedAt),
		UpdatedAt:         timestamppb.New(j.UpdatedAt),
	}
}

func panelToProto(p *repository.Panel) *pb.PanelResponse {
	resp := &pb.PanelResponse{
		Id:             p.ID,
		UserId:         p.UserID,
		Name:           p.Name,
		FinalJudgeId:   p.FinalJudgeID,
		FinalJudgeName: p.FinalJudgeName,
		CreatedAt:      timestamppb.New(p.CreatedAt),
		UpdatedAt:      timestamppb.New(p.UpdatedAt),
	}
	for _, m := range p.JuryMembers {
		resp.JuryMembers = append(resp.JuryMembers, &pb.PanelJuryMember{
			JudgeId: m.JudgeID, JudgeName: m.JudgeName,
		})
	}
	return resp
}
