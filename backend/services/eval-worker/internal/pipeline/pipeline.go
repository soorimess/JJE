package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/soorimess/JJE/pkg/llmclient"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/pkg/retry"
	"github.com/soorimess/JJE/pkg/workerpool"
	agentpb "github.com/soorimess/JJE/proto/agent"
	evalpb "github.com/soorimess/JJE/proto/evaluation"
	judgepb "github.com/soorimess/JJE/proto/judge"
	resultpb "github.com/soorimess/JJE/proto/result"
	testpb "github.com/soorimess/JJE/proto/test"
)

type Clients struct {
	Test   testpb.TestServiceClient
	Judge  judgepb.JudgeServiceClient
	Result resultpb.ResultServiceClient
	Eval   evalpb.EvaluationServiceClient
	Agent  agentpb.AgentServiceClient
	LLM    *llmclient.Client
}

type Pipeline struct {
	clients  Clients
	pool     *workerpool.Pool
	retryCfg retry.Config
}

func New(clients Clients, concurrency int) *Pipeline {
	return &Pipeline{
		clients:  clients,
		pool:     workerpool.New(concurrency),
		retryCfg: retry.DefaultConfig(),
	}
}

type testCaseResult struct {
	totalScore int
	maxScore   int
	details    []*resultpb.ScoreDetailInput
}

func (p *Pipeline) RunSingleAgent(ctx context.Context, evaluationID string) error {
	logger.Log.Infow("starting single agent evaluation", "evaluation_id", evaluationID)

	testCases, err := p.clients.Test.ListByEvaluation(ctx, &testpb.ListByEvaluationRequest{
		EvaluationId: evaluationID,
	})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("list test cases: %w", err))
	}

	eval, err := p.clients.Eval.GetEvaluation(ctx, &evalpb.GetEvaluationRequest{Id: evaluationID})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("get evaluation: %w", err))
	}

	agent, err := p.clients.Agent.GetAgent(ctx, &agentpb.GetAgentRequest{
		Id: eval.GetAgentId(), UserId: eval.GetUserId(),
	})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("get agent: %w", err))
	}

	tcList := testCases.GetTestCases()
	userID := eval.GetUserId()
	panelID := eval.GetJudgePanelId()
	tasks := workerpool.Map(ctx, p.pool, tcList, func(ctx context.Context, tc *testpb.TestCaseResponse) (testCaseResult, error) {
		return p.processSingleTestCase(ctx, agent, tc, userID, panelID)
	})

	var totalScore, maxScore int
	var allDetails []*resultpb.ScoreDetailInput
	for _, t := range tasks {
		if t.Err != nil {
			return p.failEval(ctx, evaluationID, fmt.Errorf("test case processing: %w", t.Err))
		}
		totalScore += t.Result.totalScore
		maxScore += t.Result.maxScore
		allDetails = append(allDetails, t.Result.details...)
	}

	summaryJSON, _ := json.Marshal(map[string]interface{}{
		"total_score": totalScore, "max_score": maxScore,
		"test_cases_count": len(tcList),
	})

	_, err = p.clients.Result.StoreResult(ctx, &resultpb.StoreResultRequest{
		EvaluationId: evaluationID, AgentId: eval.GetAgentId(),
		TotalScore: int32(totalScore), MaxPossibleScore: int32(maxScore),
		SummaryJson: string(summaryJSON), ScoreDetails: allDetails,
	})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("store result: %w", err))
	}

	if _, err := p.clients.Eval.UpdateStatus(ctx, &evalpb.UpdateStatusRequest{
		Id: evaluationID, Status: evalpb.EvaluationStatus_COMPLETED,
	}); err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("update status to completed: %w", err))
	}
	logger.Log.Infow("single agent evaluation completed", "evaluation_id", evaluationID,
		"score", fmt.Sprintf("%d/%d", totalScore, maxScore))
	return nil
}

func (p *Pipeline) processSingleTestCase(ctx context.Context, agent *agentpb.AgentResponse, tc *testpb.TestCaseResponse, userID, panelID string) (testCaseResult, error) {
	ac := extractAgentConfig(agent)
	inputPrompt := tc.GetInputPrompt()
	var errorLog string

	agentResp, err := p.callLLMWithRetry(ctx, agent.GetLlmAddress(), ac.LLMToken, ac.LLMModelName, agent.GetSystemPrompt(), inputPrompt, ac.TimeoutSeconds,
		extractLLMParams(agent))
	if err != nil {
		logger.Log.Warnw("agent call failed after retries", "test_case_id", tc.GetId(), "error", err)
		errorLog = fmt.Sprintf("agent call failed: %v", err)
		agentResp = "[ERROR: agent did not respond]"
	}

	descMap := map[string]string{}
	maxScoreMap := map[string]int32{}
	var expectedItems []*judgepb.ExpectedInfoInput
	for _, ei := range tc.GetExpectedInfo() {
		descMap[ei.GetId()] = ei.GetInfoDescription()
		maxScoreMap[ei.GetId()] = ei.GetMaxScore()
		expectedItems = append(expectedItems, &judgepb.ExpectedInfoInput{
			Id: ei.GetId(), InfoDescription: ei.GetInfoDescription(), MaxScore: ei.GetMaxScore(),
		})
	}

	batchResult, err := p.clients.Judge.JudgeBatch(ctx, &judgepb.JudgeBatchRequest{
		AgentResponse: agentResp, OriginalInput: inputPrompt, ExpectedItems: expectedItems,
		UserId: userID, JudgePanelId: panelID,
	})
	if err != nil {
		return testCaseResult{}, fmt.Errorf("judge batch: %w", err)
	}

	var details []*resultpb.ScoreDetailInput
	for _, item := range batchResult.GetResults() {
		votesJSON, _ := json.Marshal(item.GetVotes())
		details = append(details, &resultpb.ScoreDetailInput{
			ExpectedInfoId:          item.GetExpectedInfoId(),
			ExpectedInfoDescription: descMap[item.GetExpectedInfoId()],
			Passed:                  item.GetPassed(),
			ScoreAwarded:            item.GetScoreAwarded(),
			MaxScore:                maxScoreMap[item.GetExpectedInfoId()],
			JudgeReasoning:          item.GetReasoning(),
			VoteBreakdownJson:       string(votesJSON),
			InputPrompt:             inputPrompt,
			AgentResponse:           agentResp,
			ErrorLog:                errorLog,
		})
	}

	return testCaseResult{
		totalScore: int(batchResult.GetTotalScore()),
		maxScore:   int(batchResult.GetMaxPossibleScore()),
		details:    details,
	}, nil
}

func (p *Pipeline) RunChainEndOnly(ctx context.Context, evaluationID string) error {
	logger.Log.Infow("starting chain (end-only) evaluation", "evaluation_id", evaluationID)

	eval, err := p.clients.Eval.GetEvaluation(ctx, &evalpb.GetEvaluationRequest{Id: evaluationID})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("get evaluation: %w", err))
	}

	chain, err := p.clients.Agent.GetChain(ctx, &agentpb.GetChainRequest{
		Id: eval.GetChainId(), UserId: eval.GetUserId(),
	})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("get chain: %w", err))
	}

	testCases, err := p.clients.Test.ListByEvaluation(ctx, &testpb.ListByEvaluationRequest{
		EvaluationId: evaluationID,
	})
	if err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("list test cases: %w", err))
	}

	tcList := testCases.GetTestCases()
	chainPanelID := eval.GetJudgePanelId()
	tasks := workerpool.Map(ctx, p.pool, tcList, func(ctx context.Context, tc *testpb.TestCaseResponse) (testCaseResult, error) {
		return p.processChainEndOnlyTestCase(ctx, eval, chain, tc, chainPanelID)
	})

	var totalScore, maxScore int
	var allDetails []*resultpb.ScoreDetailInput
	for _, t := range tasks {
		if t.Err != nil {
			return p.failEval(ctx, evaluationID, fmt.Errorf("chain test case: %w", t.Err))
		}
		totalScore += t.Result.totalScore
		maxScore += t.Result.maxScore
		allDetails = append(allDetails, t.Result.details...)
	}

	summaryJSON, _ := json.Marshal(map[string]interface{}{
		"total_score": totalScore, "max_score": maxScore, "mode": "chain",
	})
	if _, err := p.clients.Result.StoreResult(ctx, &resultpb.StoreResultRequest{
		EvaluationId: evaluationID, TotalScore: int32(totalScore),
		MaxPossibleScore: int32(maxScore), SummaryJson: string(summaryJSON), ScoreDetails: allDetails,
	}); err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("store result: %w", err))
	}

	if _, err := p.clients.Eval.UpdateStatus(ctx, &evalpb.UpdateStatusRequest{
		Id: evaluationID, Status: evalpb.EvaluationStatus_COMPLETED,
	}); err != nil {
		return p.failEval(ctx, evaluationID, fmt.Errorf("update status to completed: %w", err))
	}
	logger.Log.Infow("chain (end-only) evaluation completed", "evaluation_id", evaluationID)
	return nil
}

type chainAgentResponse struct {
	AgentID   string `json:"agent_id"`
	AgentName string `json:"agent_name"`
	Response  string `json:"response"`
}

func (p *Pipeline) processChainEndOnlyTestCase(ctx context.Context, eval *evalpb.EvaluationResponse, chain *agentpb.ChainResponse, tc *testpb.TestCaseResponse, panelID string) (testCaseResult, error) {
	originalInput := tc.GetInputPrompt()
	currentInput := originalInput
	var errorLog string
	var chainResponses []chainAgentResponse

	for _, chainAgent := range chain.GetAgents() {
		agent, err := p.clients.Agent.GetAgent(ctx, &agentpb.GetAgentRequest{
			Id: chainAgent.GetAgentId(), UserId: eval.GetUserId(),
		})
		if err != nil {
			return testCaseResult{}, fmt.Errorf("get chain agent: %w", err)
		}

		ac := extractAgentConfig(agent)
		resp, err := p.callLLMWithRetry(ctx, agent.GetLlmAddress(), ac.LLMToken, ac.LLMModelName, agent.GetSystemPrompt(), currentInput, ac.TimeoutSeconds,
			extractLLMParams(agent))
		if err != nil {
			logger.Log.Warnw("chain agent call failed", "agent_id", chainAgent.GetAgentId(), "error", err)
			errorLog += fmt.Sprintf("agent %s call failed: %v\n", chainAgent.GetAgentId(), err)
			resp = "[ERROR: agent did not respond]"
		}
		chainResponses = append(chainResponses, chainAgentResponse{
			AgentID: chainAgent.GetAgentId(), AgentName: agent.GetName(), Response: resp,
		})
		currentInput = resp
	}

	chainRespJSON, _ := json.Marshal(chainResponses)

	descMap := map[string]string{}
	maxScoreMap := map[string]int32{}
	var expectedItems []*judgepb.ExpectedInfoInput
	for _, ei := range tc.GetExpectedInfo() {
		descMap[ei.GetId()] = ei.GetInfoDescription()
		maxScoreMap[ei.GetId()] = ei.GetMaxScore()
		expectedItems = append(expectedItems, &judgepb.ExpectedInfoInput{
			Id: ei.GetId(), InfoDescription: ei.GetInfoDescription(), MaxScore: ei.GetMaxScore(),
		})
	}

	batchResult, err := p.clients.Judge.JudgeBatch(ctx, &judgepb.JudgeBatchRequest{
		AgentResponse: currentInput, OriginalInput: originalInput, ExpectedItems: expectedItems,
		UserId: eval.GetUserId(), JudgePanelId: panelID,
	})
	if err != nil {
		return testCaseResult{}, fmt.Errorf("judge batch: %w", err)
	}

	agentResponseField := currentInput
	if len(chainResponses) > 0 {
		agentResponseField = string(chainRespJSON)
	}

	var details []*resultpb.ScoreDetailInput
	for _, item := range batchResult.GetResults() {
		votesJSON, _ := json.Marshal(item.GetVotes())
		details = append(details, &resultpb.ScoreDetailInput{
			ExpectedInfoId:          item.GetExpectedInfoId(),
			ExpectedInfoDescription: descMap[item.GetExpectedInfoId()],
			Passed:                  item.GetPassed(),
			ScoreAwarded:            item.GetScoreAwarded(),
			MaxScore:                maxScoreMap[item.GetExpectedInfoId()],
			JudgeReasoning:          item.GetReasoning(),
			VoteBreakdownJson:       string(votesJSON),
			InputPrompt:             originalInput,
			AgentResponse:           agentResponseField,
			ErrorLog:                errorLog,
		})
	}

	return testCaseResult{
		totalScore: int(batchResult.GetTotalScore()),
		maxScore:   int(batchResult.GetMaxPossibleScore()),
		details:    details,
	}, nil
}

type llmParams struct {
	Temperature       float64
	TopP              float64
	MaxTokens         int
	TopK              int
	FrequencyPenalty  float64
	RepetitionPenalty float64
	PresencePenalty   float64
}

func (p *Pipeline) callLLMWithRetry(ctx context.Context, addr, token, model, systemPrompt, userInput string, timeoutSec int, params llmParams) (string, error) {
	if timeoutSec <= 0 {
		timeoutSec = 120
	}
	return retry.DoWithResult(ctx, p.retryCfg, "llm-call", func() (string, error) {
		callCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
		defer cancel()

		req := llmclient.ChatRequest{
			Model: model,
			Messages: []llmclient.ChatMessage{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userInput},
			},
			Temperature:       params.Temperature,
			TopP:              params.TopP,
			MaxTokens:         params.MaxTokens,
			TopK:              params.TopK,
			FrequencyPenalty:  params.FrequencyPenalty,
			RepetitionPenalty: params.RepetitionPenalty,
			PresencePenalty:   params.PresencePenalty,
		}
		resp, err := p.clients.LLM.CallWithToken(callCtx, addr, token, req)
		if err != nil {
			return "", err
		}
		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("no choices in LLM response")
		}
		return resp.Choices[0].Message.Content, nil
	})
}

type agentConfig struct {
	LLMToken       string `json:"llm_token"`
	LLMModelName   string `json:"llm_model_name"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func extractAgentConfig(agent *agentpb.AgentResponse) agentConfig {
	cfg := agent.GetConfigJson()
	if cfg == "" {
		return agentConfig{}
	}
	var ac agentConfig
	json.Unmarshal([]byte(cfg), &ac)
	return ac
}

func extractLLMParams(agent *agentpb.AgentResponse) llmParams {
	return llmParams{
		Temperature:       agent.GetTemperature(),
		TopP:              agent.GetTopP(),
		MaxTokens:         int(agent.GetMaxTokens()),
		TopK:              int(agent.GetTopK()),
		FrequencyPenalty:  agent.GetFrequencyPenalty(),
		RepetitionPenalty: agent.GetRepetitionPenalty(),
		PresencePenalty:   agent.GetPresencePenalty(),
	}
}

func (p *Pipeline) failEval(ctx context.Context, evaluationID string, err error) error {
	logger.Log.Errorw("evaluation failed", "evaluation_id", evaluationID, "error", err)
	if _, statusErr := p.clients.Eval.UpdateStatus(ctx, &evalpb.UpdateStatusRequest{
		Id: evaluationID, Status: evalpb.EvaluationStatus_FAILED,
	}); statusErr != nil {
		logger.Log.Errorw("failed to update evaluation status to FAILED", "evaluation_id", evaluationID, "status_error", statusErr)
	}
	return err
}
