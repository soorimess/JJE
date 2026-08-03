package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/soorimess/JJE/pkg/llmclient"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/services/judge-service/internal/config"
	"github.com/soorimess/JJE/services/judge-service/internal/repository"
)

type Vote struct {
	JudgeID    string  `json:"judge_id"`
	JudgeName  string  `json:"judge_name"`
	VotePass   bool    `json:"vote"`
	Confidence float64 `json:"confidence"`
	Reasoning  string  `json:"reasoning"`
}

type FinalDecision struct {
	Passed    bool   `json:"passed"`
	Reasoning string `json:"reasoning"`
}

type JudgeResult struct {
	Passed         bool
	ScoreAwarded   int
	Reasoning      string
	Votes          []Vote
	FinalJudgeName string
}

type judgeAgent struct {
	ID                string
	Name              string
	Endpoint          string
	Model             string
	Token             string
	Prompt            string
	Temperature       float64
	TopP              float64
	MaxTokens         int
	TopK              int
	FrequencyPenalty  float64
	RepetitionPenalty float64
	PresencePenalty   float64
	TimeoutSec        int
}

type JudgeService struct {
	llm       *llmclient.Client
	repo      *repository.JudgeRepository
	panelRepo *repository.PanelRepository
}

func NewJudgeService(llm *llmclient.Client, cfg config.Config, repo *repository.JudgeRepository, panelRepo *repository.PanelRepository) *JudgeService {
	return &JudgeService{
		llm:       llm,
		repo:      repo,
		panelRepo: panelRepo,
	}
}

func repoJudgeToAgent(r *repository.Judge, defaultPromptFn func() string) judgeAgent {
	prompt := r.SystemPrompt
	if prompt == "" {
		prompt = defaultPromptFn()
	}
	ts := r.TimeoutSeconds
	if ts <= 0 {
		ts = 120
	}
	return judgeAgent{
		ID: r.ID, Name: r.Name, Endpoint: r.LLMEndpoint, Model: r.LLMModel,
		Token: r.LLMToken, Prompt: prompt, Temperature: r.Temperature, TimeoutSec: ts,
		TopP: r.TopP, MaxTokens: r.MaxTokens, TopK: r.TopK,
		FrequencyPenalty: r.FrequencyPenalty, RepetitionPenalty: r.RepetitionPenalty, PresencePenalty: r.PresencePenalty,
	}
}

func (s *JudgeService) resolveJudgeProvider(ctx context.Context, j *judgeAgent, providerID string) {
	if providerID == "" || s.panelRepo == nil {
		return
	}
	provider, err := s.panelRepo.GetProviderByID(ctx, providerID)
	if err != nil || provider == nil {
		logger.Log.Warnw("failed to resolve llm provider for judge", "judge_id", j.ID, "provider_id", providerID, "error", err)
		return
	}
	if j.Endpoint == "" {
		j.Endpoint = provider.BaseURL
	}
	if j.Token == "" {
		j.Token = provider.APIToken
	}
	if j.TimeoutSec <= 0 && provider.TimeoutSeconds > 0 {
		j.TimeoutSec = provider.TimeoutSeconds
	}
	if j.Temperature == 0 && provider.DefaultTemperature != 0 {
		j.Temperature = provider.DefaultTemperature
	}
	if j.TopP == 0 && provider.DefaultTopP != 0 {
		j.TopP = provider.DefaultTopP
	}
	if j.MaxTokens == 0 && provider.DefaultMaxTokens != 0 {
		j.MaxTokens = provider.DefaultMaxTokens
	}
	if j.FrequencyPenalty == 0 && provider.DefaultFrequencyPenalty != 0 {
		j.FrequencyPenalty = provider.DefaultFrequencyPenalty
	}
	if j.TopK == 0 && provider.DefaultTopK != 0 {
		j.TopK = provider.DefaultTopK
	}
	if j.RepetitionPenalty == 0 && provider.DefaultRepetitionPenalty != 0 {
		j.RepetitionPenalty = provider.DefaultRepetitionPenalty
	}
	if j.PresencePenalty == 0 && provider.DefaultPresencePenalty != 0 {
		j.PresencePenalty = provider.DefaultPresencePenalty
	}
}

func (s *JudgeService) resolveJudges(ctx context.Context, panelID string) (jury []judgeAgent, final judgeAgent, err error) {
	if panelID == "" {
		return nil, judgeAgent{}, fmt.Errorf("judge panel is required: no panel ID provided")
	}
	if s.panelRepo == nil {
		return nil, judgeAgent{}, fmt.Errorf("judge panel repository not configured")
	}

	juryRows, finalRow, err := s.panelRepo.GetJudgesByPanelID(ctx, panelID)
	if err != nil {
		return nil, judgeAgent{}, fmt.Errorf("load judge panel %s: %w", panelID, err)
	}

	for _, r := range juryRows {
		j := repoJudgeToAgent(r, JudgeSystemPrompt)
		s.resolveJudgeProvider(ctx, &j, r.LLMProviderID)
		jury = append(jury, j)
	}

	if finalRow == nil {
		return nil, judgeAgent{}, fmt.Errorf("judge panel %s has no final judge", panelID)
	}
	final = repoJudgeToAgent(finalRow, FinalJudgeSystemPrompt)
	s.resolveJudgeProvider(ctx, &final, finalRow.LLMProviderID)

	if len(jury) == 0 {
		return nil, judgeAgent{}, fmt.Errorf("judge panel %s has no jury members", panelID)
	}

	logger.Log.Infow("resolved judge panel", "panel_id", panelID, "jury_count", len(jury), "final_judge", final.Name)
	return jury, final, nil
}

func (s *JudgeService) JudgeItem(ctx context.Context, originalInput, agentResponse, expectedInfo string, maxScore int, panelID string) (*JudgeResult, error) {
	jury, final, err := s.resolveJudges(ctx, panelID)
	if err != nil {
		return nil, fmt.Errorf("resolve judges: %w", err)
	}

	votes := s.collectVotes(ctx, jury, originalInput, agentResponse, expectedInfo)

	voteSummary := formatVotes(votes)
	decision, err := s.callFinalJudge(ctx, final, originalInput, agentResponse, expectedInfo, voteSummary)
	if err != nil {
		decision = majorityDecision(votes)
	}

	score := 0
	if decision.Passed {
		score = maxScore
	}

	return &JudgeResult{
		Passed: decision.Passed, ScoreAwarded: score,
		Reasoning: decision.Reasoning, Votes: votes,
		FinalJudgeName: final.Name,
	}, nil
}

func (s *JudgeService) collectVotes(ctx context.Context, jury []judgeAgent, originalInput, agentResponse, expectedInfo string) []Vote {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var votes []Vote

	for _, j := range jury {
		wg.Add(1)
		go func(agent judgeAgent) {
			defer wg.Done()
			vote := s.callJudge(ctx, agent, originalInput, agentResponse, expectedInfo)
			mu.Lock()
			votes = append(votes, vote)
			mu.Unlock()
		}(j)
	}
	wg.Wait()
	return votes
}

func (s *JudgeService) callJudge(ctx context.Context, j judgeAgent, originalInput, agentResponse, expectedInfo string) Vote {
	if j.TimeoutSec > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(j.TimeoutSec)*time.Second)
		defer cancel()
	}
	req := llmclient.ChatRequest{
		Model: j.Model,
		Messages: []llmclient.ChatMessage{
			{Role: "system", Content: j.Prompt},
			{Role: "user", Content: JudgeUserPrompt(originalInput, agentResponse, expectedInfo)},
		},
		Temperature:       j.Temperature,
		TopP:              j.TopP,
		MaxTokens:         j.MaxTokens,
		TopK:              j.TopK,
		FrequencyPenalty:  j.FrequencyPenalty,
		RepetitionPenalty: j.RepetitionPenalty,
		PresencePenalty:   j.PresencePenalty,
	}

	resp, err := s.llm.CallWithToken(ctx, j.Endpoint, j.Token, req)
	if err != nil {
		logger.Log.Warnw("judge call failed, defaulting to fail", "judge", j.ID, "error", err)
		return Vote{JudgeID: j.ID, JudgeName: j.Name, VotePass: false, Confidence: 0, Reasoning: "judge call failed"}
	}

	if len(resp.Choices) == 0 {
		return Vote{JudgeID: j.ID, JudgeName: j.Name, VotePass: false, Confidence: 0, Reasoning: "no response from judge"}
	}

	var vote Vote
	vote.JudgeID = j.ID
	vote.JudgeName = j.Name
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &vote); err != nil {
		logger.Log.Warnw("failed to parse judge response", "judge", j.ID, "raw", resp.Choices[0].Message.Content)
		return Vote{JudgeID: j.ID, JudgeName: j.Name, VotePass: false, Confidence: 0, Reasoning: "unparseable response"}
	}
	vote.JudgeID = j.ID
	vote.JudgeName = j.Name
	return vote
}

func (s *JudgeService) callFinalJudge(ctx context.Context, final judgeAgent, originalInput, agentResponse, expectedInfo, voteSummary string) (*FinalDecision, error) {
	if final.TimeoutSec > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(final.TimeoutSec)*time.Second)
		defer cancel()
	}
	req := llmclient.ChatRequest{
		Model: final.Model,
		Messages: []llmclient.ChatMessage{
			{Role: "system", Content: final.Prompt},
			{Role: "user", Content: FinalJudgeUserPrompt(originalInput, agentResponse, expectedInfo, voteSummary)},
		},
		Temperature:       final.Temperature,
		TopP:              final.TopP,
		MaxTokens:         final.MaxTokens,
		TopK:              final.TopK,
		FrequencyPenalty:  final.FrequencyPenalty,
		RepetitionPenalty: final.RepetitionPenalty,
		PresencePenalty:   final.PresencePenalty,
	}

	resp, err := s.llm.CallWithToken(ctx, final.Endpoint, final.Token, req)
	if err != nil {
		return nil, fmt.Errorf("final judge call: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from final judge")
	}

	var decision FinalDecision
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &decision); err != nil {
		return nil, fmt.Errorf("parse final judge response: %w", err)
	}
	return &decision, nil
}

func formatVotes(votes []Vote) string {
	data, _ := json.MarshalIndent(votes, "", "  ")
	return string(data)
}

func majorityDecision(votes []Vote) *FinalDecision {
	pass := 0
	for _, v := range votes {
		if v.VotePass {
			pass++
		}
	}
	return &FinalDecision{
		Passed:    pass > len(votes)/2,
		Reasoning: fmt.Sprintf("majority vote: %d/%d passed", pass, len(votes)),
	}
}
