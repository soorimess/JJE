package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/soorimess/JJE/pkg/llmclient"
	"github.com/soorimess/JJE/pkg/logger"
)

func TestMain(m *testing.M) {
	logger.Init("judge-service-test")
	os.Exit(m.Run())
}

func mockLLMServer(response interface{}) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, _ := json.Marshal(response)
		resp := llmclient.ChatResponse{
			ID: "test",
			Choices: []llmclient.ChatChoice{
				{Index: 0, Message: llmclient.ChatMessage{Role: "assistant", Content: string(content)}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
}

func newTestService() *JudgeService {
	return &JudgeService{
		llm:       llmclient.NewDefault(),
		repo:      nil,
		panelRepo: nil,
	}
}

func TestCallJudge_Pass(t *testing.T) {
	voteResp := Vote{VotePass: true, Confidence: 0.9, Reasoning: "looks good"}
	server := mockLLMServer(voteResp)
	defer server.Close()

	svc := newTestService()
	agent := judgeAgent{
		ID: "j1", Name: "Jury 1", Endpoint: server.URL,
		Prompt: JudgeSystemPrompt(), Temperature: 0.1,
	}

	vote := svc.callJudge(context.Background(), agent, "question", "good answer", "has info")
	if !vote.VotePass {
		t.Error("expected vote pass = true")
	}
	if vote.JudgeID != "j1" {
		t.Errorf("JudgeID = %q, want %q", vote.JudgeID, "j1")
	}
	if vote.JudgeName != "Jury 1" {
		t.Errorf("JudgeName = %q, want %q", vote.JudgeName, "Jury 1")
	}
	if vote.Confidence != 0.9 {
		t.Errorf("Confidence = %v, want 0.9", vote.Confidence)
	}
}

func TestCallJudge_Fail(t *testing.T) {
	voteResp := Vote{VotePass: false, Confidence: 0.8, Reasoning: "missing info"}
	server := mockLLMServer(voteResp)
	defer server.Close()

	svc := newTestService()
	agent := judgeAgent{ID: "j2", Name: "Jury 2", Endpoint: server.URL, Prompt: JudgeSystemPrompt()}

	vote := svc.callJudge(context.Background(), agent, "q", "bad answer", "expected X")
	if vote.VotePass {
		t.Error("expected vote pass = false")
	}
}

func TestCallJudge_UnparseableResponse(t *testing.T) {
	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := llmclient.ChatResponse{
			ID: "x",
			Choices: []llmclient.ChatChoice{
				{Message: llmclient.ChatMessage{Content: "this is not json"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer badServer.Close()

	svc := newTestService()
	agent := judgeAgent{ID: "j3", Name: "Jury 3", Endpoint: badServer.URL, Prompt: "test"}

	vote := svc.callJudge(context.Background(), agent, "q", "a", "info")
	if vote.VotePass {
		t.Error("unparseable response should default to fail")
	}
	if vote.JudgeID != "j3" {
		t.Errorf("JudgeID = %q, want %q", vote.JudgeID, "j3")
	}
}

func TestCallJudge_ServerDown(t *testing.T) {
	svc := newTestService()
	agent := judgeAgent{ID: "j4", Name: "Jury 4", Endpoint: "http://localhost:1", Prompt: "test", TimeoutSec: 2}

	vote := svc.callJudge(context.Background(), agent, "q", "a", "info")
	if vote.VotePass {
		t.Error("server-down should default to fail")
	}
}

func TestCallFinalJudge_Pass(t *testing.T) {
	finalResp := FinalDecision{Passed: true, Reasoning: "all judges agree"}
	server := mockLLMServer(finalResp)
	defer server.Close()

	svc := newTestService()
	final := judgeAgent{ID: "fj", Name: "Final Judge", Endpoint: server.URL, Prompt: FinalJudgeSystemPrompt()}

	decision, err := svc.callFinalJudge(context.Background(), final, "q", "good answer", "info", "[votes]")
	if err != nil {
		t.Fatalf("callFinalJudge() error = %v", err)
	}
	if !decision.Passed {
		t.Error("expected passed = true")
	}
	if decision.Reasoning != "all judges agree" {
		t.Errorf("Reasoning = %q", decision.Reasoning)
	}
}

func TestCallFinalJudge_Fail(t *testing.T) {
	finalResp := FinalDecision{Passed: false, Reasoning: "judges disagree"}
	server := mockLLMServer(finalResp)
	defer server.Close()

	svc := newTestService()
	final := judgeAgent{ID: "fj", Name: "Final", Endpoint: server.URL, Prompt: FinalJudgeSystemPrompt()}

	decision, err := svc.callFinalJudge(context.Background(), final, "q", "a", "info", "[votes]")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if decision.Passed {
		t.Error("expected passed = false")
	}
}

func TestCallFinalJudge_UnparseableResponse(t *testing.T) {
	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := llmclient.ChatResponse{
			ID: "x",
			Choices: []llmclient.ChatChoice{
				{Message: llmclient.ChatMessage{Content: "not json"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer badServer.Close()

	svc := newTestService()
	final := judgeAgent{ID: "fj", Name: "Final", Endpoint: badServer.URL, Prompt: "test"}

	_, err := svc.callFinalJudge(context.Background(), final, "q", "a", "info", "[v]")
	if err == nil {
		t.Error("expected error for unparseable response")
	}
}

func TestCollectVotes(t *testing.T) {
	voteResp := Vote{VotePass: true, Confidence: 0.85, Reasoning: "ok"}
	server := mockLLMServer(voteResp)
	defer server.Close()

	svc := newTestService()
	jury := []judgeAgent{
		{ID: "j1", Name: "Jury 1", Endpoint: server.URL, Prompt: "test"},
		{ID: "j2", Name: "Jury 2", Endpoint: server.URL, Prompt: "test"},
		{ID: "j3", Name: "Jury 3", Endpoint: server.URL, Prompt: "test"},
	}

	votes := svc.collectVotes(context.Background(), jury, "q", "a", "info")
	if len(votes) != 3 {
		t.Fatalf("expected 3 votes, got %d", len(votes))
	}
	for _, v := range votes {
		if !v.VotePass {
			t.Errorf("vote from %s should pass", v.JudgeID)
		}
	}
}

func TestMajorityDecision(t *testing.T) {
	tests := []struct {
		name   string
		votes  []Vote
		expect bool
	}{
		{"3 pass 0 fail", []Vote{{VotePass: true}, {VotePass: true}, {VotePass: true}}, true},
		{"2 pass 1 fail", []Vote{{VotePass: true}, {VotePass: true}, {VotePass: false}}, true},
		{"1 pass 2 fail", []Vote{{VotePass: true}, {VotePass: false}, {VotePass: false}}, false},
		{"0 pass 3 fail", []Vote{{VotePass: false}, {VotePass: false}, {VotePass: false}}, false},
		{"1 pass 1 fail", []Vote{{VotePass: true}, {VotePass: false}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := majorityDecision(tt.votes)
			if d.Passed != tt.expect {
				t.Errorf("Passed = %v, want %v", d.Passed, tt.expect)
			}
		})
	}
}

func TestFormatVotes(t *testing.T) {
	votes := []Vote{
		{JudgeID: "j1", JudgeName: "Jury 1", VotePass: true, Confidence: 0.9, Reasoning: "good"},
	}
	formatted := formatVotes(votes)
	if formatted == "" {
		t.Error("formatVotes returned empty string")
	}
	var parsed []Vote
	if err := json.Unmarshal([]byte(formatted), &parsed); err != nil {
		t.Errorf("formatVotes output is not valid JSON: %v", err)
	}
}

func TestPrompts_NotEmpty(t *testing.T) {
	if s := JudgeSystemPrompt(); s == "" {
		t.Error("JudgeSystemPrompt is empty")
	}
	if s := JudgeUserPrompt("a", "b", "c"); s == "" {
		t.Error("JudgeUserPrompt is empty")
	}
	if s := FinalJudgeSystemPrompt(); s == "" {
		t.Error("FinalJudgeSystemPrompt is empty")
	}
	if s := FinalJudgeUserPrompt("a", "b", "c", "d"); s == "" {
		t.Error("FinalJudgeUserPrompt is empty")
	}
}

func TestResolveJudges_NoPanelID(t *testing.T) {
	svc := newTestService()
	_, _, err := svc.resolveJudges(context.Background(), "")
	if err == nil {
		t.Error("expected error when panelID is empty")
	}
}

func TestResolveJudges_NilPanelRepo(t *testing.T) {
	svc := newTestService()
	_, _, err := svc.resolveJudges(context.Background(), "some-panel-id")
	if err == nil {
		t.Error("expected error when panelRepo is nil")
	}
}

func TestJudgeItem_NoPanelID(t *testing.T) {
	svc := newTestService()
	_, err := svc.JudgeItem(context.Background(), "q", "a", "info", 10, "")
	if err == nil {
		t.Error("expected error when panelID is empty")
	}
}
