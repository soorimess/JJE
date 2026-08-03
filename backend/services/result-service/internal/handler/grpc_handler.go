package handler

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperr "github.com/soorimess/JJE/pkg/errors"
	pb "github.com/soorimess/JJE/proto/result"
	"github.com/soorimess/JJE/services/result-service/internal/model"
	"github.com/soorimess/JJE/services/result-service/internal/repository"
)

type ResultGRPCHandler struct {
	pb.UnimplementedResultServiceServer
	repo *repository.ResultRepository
}

func NewResultGRPCHandler(repo *repository.ResultRepository) *ResultGRPCHandler {
	return &ResultGRPCHandler{repo: repo}
}

func (h *ResultGRPCHandler) StoreResult(ctx context.Context, req *pb.StoreResultRequest) (*pb.ResultResponse, error) {
	res := &model.EvaluationResult{
		EvaluationID:     req.GetEvaluationId(),
		AgentID:          req.GetAgentId(),
		TotalScore:       int(req.GetTotalScore()),
		MaxPossibleScore: int(req.GetMaxPossibleScore()),
		SummaryJSON:      req.GetSummaryJson(),
	}
	if res.SummaryJSON == "" {
		res.SummaryJSON = "{}"
	}

	for _, sd := range req.GetScoreDetails() {
		vbJSON := sd.GetVoteBreakdownJson()
		if vbJSON == "" {
			vbJSON = "[]"
		}
		res.ScoreDetails = append(res.ScoreDetails, model.ScoreDetail{
			ExpectedInfoID:          sd.GetExpectedInfoId(),
			ExpectedInfoDescription: sd.GetExpectedInfoDescription(),
			Passed:                  sd.GetPassed(),
			ScoreAwarded:            int(sd.GetScoreAwarded()),
			MaxScore:                int(sd.GetMaxScore()),
			JudgeReasoning:          sd.GetJudgeReasoning(),
			VoteBreakdownJSON:       vbJSON,
			InputPrompt:             sd.GetInputPrompt(),
			AgentResponse:           sd.GetAgentResponse(),
			ErrorLog:                sd.GetErrorLog(),
		})
	}

	stored, err := h.repo.Store(ctx, res)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("store result", err))
	}
	return resultToProto(stored), nil
}

func (h *ResultGRPCHandler) GetResult(ctx context.Context, req *pb.GetResultRequest) (*pb.ResultResponse, error) {
	res, err := h.repo.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get result", err))
	}
	if res == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("result", req.GetId()))
	}
	return resultToProto(res), nil
}

func (h *ResultGRPCHandler) GetByEvaluation(ctx context.Context, req *pb.GetByEvaluationRequest) (*pb.EvaluationResultsResponse, error) {
	results, err := h.repo.GetByEvaluation(ctx, req.GetEvaluationId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get results by eval", err))
	}

	var totalScore, maxScore int
	resp := &pb.EvaluationResultsResponse{}
	for _, r := range results {
		totalScore += r.TotalScore
		maxScore += r.MaxPossibleScore
		resp.Results = append(resp.Results, resultToProto(r))
	}
	resp.OverallTotalScore = int32(totalScore)
	resp.OverallMaxScore = int32(maxScore)
	return resp, nil
}

func resultToProto(r *model.EvaluationResult) *pb.ResultResponse {
	resp := &pb.ResultResponse{
		Id: r.ID, EvaluationId: r.EvaluationID, AgentId: r.AgentID,
		TotalScore: int32(r.TotalScore), MaxPossibleScore: int32(r.MaxPossibleScore),
		SummaryJson: r.SummaryJSON, CreatedAt: timestamppb.New(r.CreatedAt),
	}
	for _, sd := range r.ScoreDetails {
		resp.ScoreDetails = append(resp.ScoreDetails, &pb.ScoreDetailResponse{
			Id: sd.ID, ExpectedInfoId: sd.ExpectedInfoID,
			ExpectedInfoDescription: sd.ExpectedInfoDescription,
			Passed:                  sd.Passed, ScoreAwarded: int32(sd.ScoreAwarded),
			MaxScore:       int32(sd.MaxScore),
			JudgeReasoning: sd.JudgeReasoning, VoteBreakdownJson: sd.VoteBreakdownJSON,
			InputPrompt: sd.InputPrompt, AgentResponse: sd.AgentResponse, ErrorLog: sd.ErrorLog,
			CreatedAt: timestamppb.New(sd.CreatedAt),
		})
	}
	return resp
}
