package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"path"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperr "github.com/soorimess/JJE/pkg/errors"
	"github.com/soorimess/JJE/pkg/storage"
	pb "github.com/soorimess/JJE/proto/test"
	"github.com/soorimess/JJE/services/test-service/internal/model"
	"github.com/soorimess/JJE/services/test-service/internal/repository"
	"github.com/soorimess/JJE/services/test-service/internal/service"
)

type TestGRPCHandler struct {
	pb.UnimplementedTestServiceServer
	repo         *repository.TestRepository
	scenarioRepo *repository.ScenarioRepository
	storage      *storage.MinioStorage
}

func NewTestGRPCHandler(repo *repository.TestRepository, scenarioRepo *repository.ScenarioRepository, store *storage.MinioStorage) *TestGRPCHandler {
	return &TestGRPCHandler{repo: repo, scenarioRepo: scenarioRepo, storage: store}
}

func (h *TestGRPCHandler) CreateTestCases(ctx context.Context, req *pb.CreateTestCasesRequest) (*pb.CreateTestCasesResponse, error) {
	var ids []string
	for _, tcReq := range req.GetTestCases() {
		tc := &model.TestCase{
			EvaluationID:  req.GetEvaluationId(),
			InputPrompt:   tcReq.GetInputPrompt(),
			SequenceOrder: int(tcReq.GetSequenceOrder()),
		}
		for _, ei := range tcReq.GetExpectedInfo() {
			tc.ExpectedInfo = append(tc.ExpectedInfo, model.ExpectedInfo{
				InfoDescription: ei.GetInfoDescription(),
				MaxScore:        int(ei.GetMaxScore()),
				AgentID:         ei.GetAgentId(),
			})
		}
		created, err := h.repo.CreateTestCase(ctx, tc)
		if err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("create test case", err))
		}
		ids = append(ids, created.ID)
	}
	return &pb.CreateTestCasesResponse{TestCaseIds: ids, Count: int32(len(ids))}, nil
}

func (h *TestGRPCHandler) GetTestCase(ctx context.Context, req *pb.GetTestCaseRequest) (*pb.TestCaseResponse, error) {
	tc, err := h.repo.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get test case", err))
	}
	if tc == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("test_case", req.GetId()))
	}
	return testCaseToProto(tc), nil
}

func (h *TestGRPCHandler) ListByEvaluation(ctx context.Context, req *pb.ListByEvaluationRequest) (*pb.ListTestCasesResponse, error) {
	cases, err := h.repo.ListByEvaluation(ctx, req.GetEvaluationId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list test cases", err))
	}
	resp := &pb.ListTestCasesResponse{Total: int32(len(cases))}
	for _, tc := range cases {
		resp.TestCases = append(resp.TestCases, testCaseToProto(tc))
	}
	return resp, nil
}

func (h *TestGRPCHandler) ParseScenarioFile(ctx context.Context, req *pb.ParseScenarioFileRequest) (*pb.CreateTestCasesResponse, error) {
	if h.storage != nil {
		filename := fmt.Sprintf("scenario_%s.json", req.GetEvaluationId())
		if _, err := h.storage.Upload(ctx, req.GetEvaluationId(), filename, req.GetFileContent()); err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("upload scenario file", err))
		}
	}

	cases, err := service.ParseJSONScenario(req.GetFileContent(), req.GetEvaluationId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewBadRequest(err.Error()))
	}
	var ids []string
	for _, tc := range cases {
		created, err := h.repo.CreateTestCase(ctx, tc)
		if err != nil {
			return nil, apperr.ToGRPCError(apperr.NewInternal("create parsed test case", err))
		}
		ids = append(ids, created.ID)
	}
	return &pb.CreateTestCasesResponse{TestCaseIds: ids, Count: int32(len(ids))}, nil
}

// ── Scenario CRUD ───────────────────────────────────────────

func (h *TestGRPCHandler) CreateScenario(ctx context.Context, req *pb.CreateScenarioRequest) (*pb.ScenarioResponse, error) {
	if h.storage == nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("minio not available", fmt.Errorf("storage disabled")))
	}

	if err := validateScenarioJSON(req.GetFileContent()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewBadRequest(err.Error()))
	}

	s := &repository.Scenario{
		UserID: req.GetUserId(),
		Name:   req.GetName(),
	}

	tempID := fmt.Sprintf("tmp-%d", timestamppb.Now().GetSeconds())
	objectKey := path.Join("user-scenarios", req.GetUserId(), tempID+".json")
	if _, err := h.storage.Upload(ctx, "", objectKey, req.GetFileContent()); err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("upload scenario", err))
	}
	s.MinioObjectKey = objectKey

	created, err := h.scenarioRepo.Create(ctx, s)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("create scenario", err))
	}

	finalKey := path.Join("user-scenarios", req.GetUserId(), created.ID+".json")
	if finalKey != objectKey {
		data, _ := h.storage.Download(ctx, objectKey)
		if data != nil {
			h.storage.Upload(ctx, "", finalKey, data)
			h.storage.Delete(ctx, objectKey)
			created.MinioObjectKey = finalKey
			h.scenarioRepo.Update(ctx, created)
		}
	}

	return scenarioToProto(created), nil
}

func (h *TestGRPCHandler) GetScenario(ctx context.Context, req *pb.GetScenarioRequest) (*pb.ScenarioDetailResponse, error) {
	s, err := h.scenarioRepo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("get scenario", err))
	}
	if s == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("scenario", req.GetId()))
	}

	var questions []*pb.ScenarioQuestion
	if h.storage != nil {
		data, err := h.storage.Download(ctx, s.MinioObjectKey)
		if err == nil {
			questions = parseScenarioToProto(data)
		}
	}

	return &pb.ScenarioDetailResponse{
		Id: s.ID, UserId: s.UserID, Name: s.Name,
		Questions: questions,
		CreatedAt: timestamppb.New(s.CreatedAt),
		UpdatedAt: timestamppb.New(s.UpdatedAt),
	}, nil
}

func (h *TestGRPCHandler) ListScenarios(ctx context.Context, req *pb.ListScenariosRequest) (*pb.ListScenariosResponse, error) {
	page := int(req.GetPage())
	limit := int(req.GetLimit())
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	scenarios, total, err := h.scenarioRepo.List(ctx, req.GetUserId(), limit, offset)
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("list scenarios", err))
	}
	resp := &pb.ListScenariosResponse{Total: int32(total)}
	for _, s := range scenarios {
		resp.Scenarios = append(resp.Scenarios, scenarioToProto(s))
	}
	return resp, nil
}

func (h *TestGRPCHandler) UpdateScenario(ctx context.Context, req *pb.UpdateScenarioRequest) (*pb.ScenarioResponse, error) {
	s, err := h.scenarioRepo.GetByID(ctx, req.GetId(), req.GetUserId())
	if err != nil || s == nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("scenario", req.GetId()))
	}

	s.Name = req.GetName()

	if len(req.GetFileContent()) > 0 {
		if err := validateScenarioJSON(req.GetFileContent()); err != nil {
			return nil, apperr.ToGRPCError(apperr.NewBadRequest(err.Error()))
		}
		if h.storage != nil {
			if _, err := h.storage.Upload(ctx, "", s.MinioObjectKey, req.GetFileContent()); err != nil {
				return nil, apperr.ToGRPCError(apperr.NewInternal("upload scenario", err))
			}
		}
	}

	updated, err := h.scenarioRepo.Update(ctx, s)
	if err != nil || updated == nil {
		return nil, apperr.ToGRPCError(apperr.NewInternal("update scenario", err))
	}
	return scenarioToProto(updated), nil
}

func (h *TestGRPCHandler) DeleteScenario(ctx context.Context, req *pb.DeleteScenarioRequest) (*pb.DeleteScenarioResponse, error) {
	objectKey, err := h.scenarioRepo.Delete(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCError(apperr.NewNotFound("scenario", req.GetId()))
	}
	if h.storage != nil && objectKey != "" {
		_ = h.storage.Delete(ctx, objectKey)
	}
	return &pb.DeleteScenarioResponse{Success: true}, nil
}

// ── Helpers ─────────────────────────────────────────────────

func testCaseToProto(tc *model.TestCase) *pb.TestCaseResponse {
	resp := &pb.TestCaseResponse{
		Id: tc.ID, EvaluationId: tc.EvaluationID,
		InputPrompt: tc.InputPrompt, SequenceOrder: int32(tc.SequenceOrder),
		CreatedAt: timestamppb.New(tc.CreatedAt),
	}
	for _, ei := range tc.ExpectedInfo {
		resp.ExpectedInfo = append(resp.ExpectedInfo, &pb.ExpectedInfoResponse{
			Id: ei.ID, TestCaseId: ei.TestCaseID, AgentId: ei.AgentID,
			InfoDescription: ei.InfoDescription, MaxScore: int32(ei.MaxScore),
		})
	}
	return resp
}

func scenarioToProto(s *repository.Scenario) *pb.ScenarioResponse {
	return &pb.ScenarioResponse{
		Id: s.ID, UserId: s.UserID, Name: s.Name,
		CreatedAt: timestamppb.New(s.CreatedAt),
		UpdatedAt: timestamppb.New(s.UpdatedAt),
	}
}

func validateScenarioJSON(data []byte) error {
	var rows []service.ScenarioRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return fmt.Errorf("invalid scenario JSON: %w", err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("scenario must contain at least one question")
	}
	return nil
}

func parseScenarioToProto(data []byte) []*pb.ScenarioQuestion {
	var rows []service.ScenarioRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil
	}
	var questions []*pb.ScenarioQuestion
	for _, row := range rows {
		q := &pb.ScenarioQuestion{Input: row.Input}
		for _, ei := range row.ExpectedInfo {
			q.ExpectedInfo = append(q.ExpectedInfo, &pb.ScenarioExpectedInfo{
				Info: ei.Info, Score: int32(ei.Score),
			})
		}
		questions = append(questions, q)
	}
	return questions
}
