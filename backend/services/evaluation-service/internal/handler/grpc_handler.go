package handler

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperr "github.com/soorimess/JJE/pkg/errors"
	pb "github.com/soorimess/JJE/proto/evaluation"
	testpb "github.com/soorimess/JJE/proto/test"
	"github.com/soorimess/JJE/services/evaluation-service/internal/model"
	"github.com/soorimess/JJE/services/evaluation-service/internal/repository"
	"github.com/soorimess/JJE/services/evaluation-service/internal/service"
)

type EvalGRPCHandler struct {
	pb.UnimplementedEvaluationServiceServer
	repo       *repository.EvalRepository
	queue      *service.QueueProducer
	testClient testpb.TestServiceClient
}

func NewEvalGRPCHandler(repo *repository.EvalRepository, queue *service.QueueProducer, testClient testpb.TestServiceClient) *EvalGRPCHandler {
	return &EvalGRPCHandler{repo: repo, queue: queue, testClient: testClient}
}

func protoTypeToString(t pb.EvaluationType) string {
	switch t {
	case pb.EvaluationType_CHAIN:
		return "chain"
	default:
		return "single_agent"
	}
}

func (h *EvalGRPCHandler) CreateEvaluation(ctx context.Context, req *pb.CreateEvaluationRequest) (*pb.EvaluationResponse, error) {
	if req.GetJudgePanelId() == "" {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create evaluation", fmt.Errorf("judge_panel_id is required: please select a judge panel")))
	}

	evalType := protoTypeToString(req.GetType())

	e := &model.Evaluation{
		UserID:       req.GetUserId(),
		AgentID:      req.GetAgentId(),
		ChainID:      req.GetChainId(),
		Type:         evalType,
		Status:       "pending",
		JudgePanelID: req.GetJudgePanelId(),
		ScenarioID:   req.GetScenarioId(),
	}

	created, err := h.repo.Create(ctx, e)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create evaluation", err))
	}

	if len(req.GetScenarioFile()) > 0 && h.testClient != nil {
		_, err := h.testClient.ParseScenarioFile(ctx, &testpb.ParseScenarioFileRequest{
			EvaluationId: created.ID,
			FileContent:  req.GetScenarioFile(),
			FileFormat:   req.GetScenarioFormat(),
		})
		if err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("parse scenario file", err))
		}
	} else if req.GetScenarioId() != "" && h.testClient != nil {
		scenario, err := h.testClient.GetScenario(ctx, &testpb.GetScenarioRequest{
			Id:     req.GetScenarioId(),
			UserId: req.GetUserId(),
		})
		if err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("load saved scenario", err))
		}
		var tcInputs []*testpb.TestCaseInput
		for i, q := range scenario.GetQuestions() {
			tc := &testpb.TestCaseInput{
				InputPrompt:   q.GetInput(),
				SequenceOrder: int32(i + 1),
			}
			for _, ei := range q.GetExpectedInfo() {
				tc.ExpectedInfo = append(tc.ExpectedInfo, &testpb.ExpectedInfoItem{
					InfoDescription: ei.GetInfo(),
					MaxScore:        ei.GetScore(),
				})
			}
			tcInputs = append(tcInputs, tc)
		}
		if len(tcInputs) > 0 {
			_, err = h.testClient.CreateTestCases(ctx, &testpb.CreateTestCasesRequest{
				EvaluationId: created.ID,
				TestCases:    tcInputs,
			})
			if err != nil {
				return nil, apperr.ToGRPCError(apperr.NewInternal("create test cases from scenario", err))
			}
		}
	}

	if err := h.queue.Publish(created.ID, evalType); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("enqueue task", err))
	}

	_ = h.repo.UpdateStatus(ctx, created.ID, "running")
	created.Status = "running"

	return evalToProto(created), nil
}

func (h *EvalGRPCHandler) GetEvaluation(ctx context.Context, req *pb.GetEvaluationRequest) (*pb.EvaluationResponse, error) {
	e, err := h.repo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get evaluation", err))
	}
	if e == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("evaluation", req.GetId()))
	}
	return evalToProto(e), nil
}

func (h *EvalGRPCHandler) ListEvaluations(ctx context.Context, req *pb.ListEvaluationsRequest) (*pb.ListEvaluationsResponse, error) {
	evals, total, err := h.repo.List(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetLimit()))
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list evaluations", err))
	}
	resp := &pb.ListEvaluationsResponse{Total: int32(total)}
	for _, e := range evals {
		resp.Evaluations = append(resp.Evaluations, evalToProto(e))
	}
	return resp, nil
}

func protoStatusToDBString(s pb.EvaluationStatus) string {
	switch s {
	case pb.EvaluationStatus_RUNNING:
		return "running"
	case pb.EvaluationStatus_COMPLETED:
		return "completed"
	case pb.EvaluationStatus_FAILED:
		return "failed"
	default:
		return "pending"
	}
}

func (h *EvalGRPCHandler) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.EvaluationResponse, error) {
	status := protoStatusToDBString(req.GetStatus())
	if err := h.repo.UpdateStatus(ctx, req.GetId(), status); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update status", err))
	}
	return &pb.EvaluationResponse{Id: req.GetId()}, nil
}

func evalToProto(e *model.Evaluation) *pb.EvaluationResponse {
	resp := &pb.EvaluationResponse{
		Id: e.ID, UserId: e.UserID, AgentId: e.AgentID, ChainId: e.ChainID,
		JudgePanelId: e.JudgePanelID, ScenarioId: e.ScenarioID,
		CreatedAt: timestamppb.New(e.CreatedAt), UpdatedAt: timestamppb.New(e.UpdatedAt),
	}
	switch e.Type {
	case "chain", "chain_end_only":
		resp.Type = pb.EvaluationType_CHAIN
	default:
		resp.Type = pb.EvaluationType_SINGLE_AGENT
	}
	switch e.Status {
	case "running":
		resp.Status = pb.EvaluationStatus_RUNNING
	case "completed":
		resp.Status = pb.EvaluationStatus_COMPLETED
	case "failed":
		resp.Status = pb.EvaluationStatus_FAILED
	default:
		resp.Status = pb.EvaluationStatus_PENDING
	}
	if e.CompletedAt != nil {
		resp.CompletedAt = timestamppb.New(*e.CompletedAt)
	}
	return resp
}
