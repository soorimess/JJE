package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// These integration tests run against a live API gateway.
// Set API_BASE_URL env var or default to http://localhost:8080.
// Requires all services + infra to be running.
//
// Run with: go test ./tests/integration/ -v -count=1 -timeout=120s

var baseURL string

func TestMain(m *testing.M) {
	baseURL = os.Getenv("API_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	for i := 0; i < 10; i++ {
		resp, err := http.Get(baseURL + "/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			break
		}
		if i == 9 {
			fmt.Println("WARNING: API gateway not reachable, integration tests will fail")
		}
		time.Sleep(time.Second)
	}

	os.Exit(m.Run())
}

// ── HTTP Helpers ────────────────────────────────────────────

func postJSON(t *testing.T, path string, body interface{}, token string) (*http.Response, map[string]interface{}) {
	t.Helper()
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp, readBody(t, resp)
}

func getJSON(t *testing.T, path string, token string) (*http.Response, map[string]interface{}) {
	t.Helper()
	req, _ := http.NewRequest("GET", baseURL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp, readBody(t, resp)
}

func putJSON(t *testing.T, path string, body interface{}, token string) (*http.Response, map[string]interface{}) {
	t.Helper()
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("PUT", baseURL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT %s: %v", path, err)
	}
	return resp, readBody(t, resp)
}

func deleteJSON(t *testing.T, path string, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("DELETE", baseURL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s: %v", path, err)
	}
	return resp
}

func readBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	return result
}

// ── Auth Tests ──────────────────────────────────────────────

func TestHealthEndpoint(t *testing.T) {
	resp, body := getJSON(t, "/health", "")
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %v, want ok", body["status"])
	}
}

func TestAuthFlow(t *testing.T) {
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())

	resp, body := postJSON(t, "/api/auth/register", map[string]string{
		"email": email, "password": "testpass123", "name": "Test User",
	}, "")
	if resp.StatusCode != 201 {
		t.Fatalf("register status = %d, body = %v", resp.StatusCode, body)
	}
	token := body["token"].(string)
	userID := body["user_id"].(string)
	if token == "" || userID == "" {
		t.Fatal("missing token or user_id in register response")
	}

	resp, body = postJSON(t, "/api/auth/login", map[string]string{
		"email": email, "password": "testpass123",
	}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("login status = %d, body = %v", resp.StatusCode, body)
	}
	if body["token"].(string) == "" {
		t.Fatal("missing token in login response")
	}

	resp, _ = postJSON(t, "/api/auth/login", map[string]string{
		"email": email, "password": "wrongpass",
	}, "")
	if resp.StatusCode != 401 {
		t.Errorf("wrong password status = %d, want 401", resp.StatusCode)
	}

	resp, _ = postJSON(t, "/api/auth/register", map[string]string{
		"email": email, "password": "testpass123", "name": "Dup",
	}, "")
	if resp.StatusCode != 409 {
		t.Errorf("duplicate register status = %d, want 409", resp.StatusCode)
	}
}

func TestProtectedRouteWithoutToken(t *testing.T) {
	resp, _ := getJSON(t, "/api/agents", "")
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestInvalidAuthHeader(t *testing.T) {
	resp, _ := getJSON(t, "/api/agents", "not-a-real-token")
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name       string
		body       map[string]string
		wantStatus int
	}{
		{"missing email", map[string]string{"password": "123456", "name": "A"}, 400},
		{"missing password", map[string]string{"email": "a@b.com", "name": "A"}, 400},
		{"missing name", map[string]string{"email": "a@b.com", "password": "123456"}, 400},
		{"short password", map[string]string{"email": "a@b.com", "password": "12345", "name": "A"}, 400},
		{"invalid email", map[string]string{"email": "notanemail", "password": "123456", "name": "A"}, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, _ := postJSON(t, "/api/auth/register", tt.body, "")
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

// ── LLM Provider Tests ──────────────────────────────────────

func TestLLMProviderCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	// Create
	resp, body := postJSON(t, "/api/llm-providers", map[string]interface{}{
		"name": "Test Provider", "base_url": "http://localhost:11434/v1",
		"api_token": "tok-123", "openai_compatible": true, "timeout_seconds": 60,
		"default_temperature": 0.7, "default_top_p": 0.9, "default_max_tokens": 1024,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create provider status = %d, body = %v", resp.StatusCode, body)
	}
	providerID, ok := body["id"].(string)
	if !ok || providerID == "" {
		t.Fatal("missing provider id")
	}

	// List
	resp, body = getJSON(t, "/api/llm-providers", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list providers status = %d", resp.StatusCode)
	}
	providers := body["providers"]
	if providers == nil {
		t.Fatal("providers list is nil")
	}

	// Get
	resp, body = getJSON(t, "/api/llm-providers/"+providerID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get provider status = %d", resp.StatusCode)
	}
	if body["name"] != "Test Provider" {
		t.Errorf("name = %v, want 'Test Provider'", body["name"])
	}

	// Update
	resp, body = putJSON(t, "/api/llm-providers/"+providerID, map[string]interface{}{
		"name": "Updated Provider", "base_url": "http://localhost:11434/v1",
		"timeout_seconds": 90,
	}, token)
	if resp.StatusCode != 200 {
		t.Fatalf("update provider status = %d, body = %v", resp.StatusCode, body)
	}

	// Delete
	delResp := deleteJSON(t, "/api/llm-providers/"+providerID, token)
	if delResp.StatusCode != 200 {
		t.Errorf("delete provider status = %d, want 200", delResp.StatusCode)
	}
}

// ── Agent Tests ─────────────────────────────────────────────

func TestAgentCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	// Create
	resp, body := postJSON(t, "/api/agents", map[string]string{
		"name": "Test Agent", "llm_address": "http://localhost:11434/v1/chat/completions",
		"system_prompt": "You are a test agent", "config_json": `{"model":"test"}`,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create agent status = %d, body = %v", resp.StatusCode, body)
	}
	agentID := body["id"].(string)
	if agentID == "" {
		t.Fatal("missing agent id")
	}

	// List
	resp, body = getJSON(t, "/api/agents", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list agents status = %d", resp.StatusCode)
	}
	if body["agents"] == nil {
		t.Fatal("agents list is nil")
	}

	// Get
	resp, body = getJSON(t, "/api/agents/"+agentID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get agent status = %d", resp.StatusCode)
	}
	if body["name"] != "Test Agent" {
		t.Errorf("name = %v, want 'Test Agent'", body["name"])
	}

	// Update
	resp, body = putJSON(t, "/api/agents/"+agentID, map[string]interface{}{
		"name": "Updated Agent", "llm_address": "http://localhost:11434/v1/chat/completions",
	}, token)
	if resp.StatusCode != 200 {
		t.Fatalf("update agent status = %d, body = %v", resp.StatusCode, body)
	}

	// Delete
	delResp := deleteJSON(t, "/api/agents/"+agentID, token)
	if delResp.StatusCode != 200 {
		t.Errorf("delete status = %d, want 200", delResp.StatusCode)
	}
}

func TestAgentWithProvider(t *testing.T) {
	token := registerAndGetToken(t)

	// Create provider
	_, provBody := postJSON(t, "/api/llm-providers", map[string]interface{}{
		"name": "Agent Provider", "base_url": "http://localhost:11434/v1",
		"openai_compatible": true, "timeout_seconds": 60,
		"default_temperature": 0.5,
	}, token)
	providerID := provBody["id"].(string)

	// Create agent with provider
	resp, body := postJSON(t, "/api/agents", map[string]interface{}{
		"name": "Provider Agent", "llm_provider_id": providerID,
		"system_prompt": "test", "temperature": 0.8,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create agent with provider status = %d, body = %v", resp.StatusCode, body)
	}
	agentID := body["id"].(string)

	// Get should resolve provider
	resp, body = getJSON(t, "/api/agents/"+agentID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get agent status = %d", resp.StatusCode)
	}

	// Cleanup
	deleteJSON(t, "/api/agents/"+agentID, token)
	deleteJSON(t, "/api/llm-providers/"+providerID, token)
}

// ── Chain Tests ─────────────────────────────────────────────

func TestChainCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	_, body1 := postJSON(t, "/api/agents", map[string]string{
		"name": "Agent A", "llm_address": "http://localhost:11434/v1/chat/completions",
	}, token)
	_, body2 := postJSON(t, "/api/agents", map[string]string{
		"name": "Agent B", "llm_address": "http://localhost:11434/v1/chat/completions",
	}, token)
	agentA := body1["id"].(string)
	agentB := body2["id"].(string)

	// Create chain
	resp, body := postJSON(t, "/api/chains", map[string]interface{}{
		"name":      "Test Chain",
		"agent_ids": []string{agentA, agentB},
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create chain status = %d, body = %v", resp.StatusCode, body)
	}
	chainID := body["id"].(string)

	// Get
	resp, body = getJSON(t, "/api/chains/"+chainID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get chain status = %d", resp.StatusCode)
	}
	if body["name"] != "Test Chain" {
		t.Errorf("name = %v, want 'Test Chain'", body["name"])
	}

	// List
	resp, _ = getJSON(t, "/api/chains", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list chains status = %d", resp.StatusCode)
	}

	// Delete
	delResp := deleteJSON(t, "/api/chains/"+chainID, token)
	if delResp.StatusCode != 200 {
		t.Errorf("delete chain status = %d", delResp.StatusCode)
	}

	// Cleanup agents
	deleteJSON(t, "/api/agents/"+agentA, token)
	deleteJSON(t, "/api/agents/"+agentB, token)
}

// ── Judge Tests ─────────────────────────────────────────────

func TestJudgeCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	// Create jury judge
	resp, body := postJSON(t, "/api/judges", map[string]interface{}{
		"name": "Test Jury", "role": "jury",
		"endpoint":      "http://localhost:11434/v1/chat/completions",
		"system_prompt": "You are a fair jury judge.", "openai_compatible": true,
		"timeout_seconds": 60,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create jury status = %d, body = %v", resp.StatusCode, body)
	}
	juryID := body["id"].(string)
	if juryID == "" {
		t.Fatal("missing jury id")
	}

	// Create final judge
	resp, body = postJSON(t, "/api/judges", map[string]interface{}{
		"name": "Test Final", "role": "final",
		"endpoint":      "http://localhost:11434/v1/chat/completions",
		"system_prompt": "You are the final judge.", "openai_compatible": true,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create final judge status = %d, body = %v", resp.StatusCode, body)
	}
	finalID := body["id"].(string)

	// List
	resp, body = getJSON(t, "/api/judges", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list judges status = %d", resp.StatusCode)
	}

	// Get
	resp, body = getJSON(t, "/api/judges/"+juryID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get jury status = %d", resp.StatusCode)
	}
	if body["name"] != "Test Jury" {
		t.Errorf("name = %v, want 'Test Jury'", body["name"])
	}

	// Update
	resp, _ = putJSON(t, "/api/judges/"+juryID, map[string]interface{}{
		"name": "Updated Jury", "role": "jury",
		"endpoint": "http://localhost:11434/v1/chat/completions",
	}, token)
	if resp.StatusCode != 200 {
		t.Fatalf("update jury status = %d", resp.StatusCode)
	}

	// Delete
	deleteJSON(t, "/api/judges/"+juryID, token)
	deleteJSON(t, "/api/judges/"+finalID, token)
}

// ── Judge Panel Tests ───────────────────────────────────────

func TestJudgePanelCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	// Create judges first
	_, juryBody := postJSON(t, "/api/judges", map[string]interface{}{
		"name": "Panel Jury 1", "role": "jury",
		"endpoint":      "http://localhost:11434/v1/chat/completions",
		"system_prompt": "test jury",
	}, token)
	juryID := juryBody["id"].(string)

	_, finalBody := postJSON(t, "/api/judges", map[string]interface{}{
		"name": "Panel Final", "role": "final",
		"endpoint":      "http://localhost:11434/v1/chat/completions",
		"system_prompt": "test final",
	}, token)
	finalID := finalBody["id"].(string)

	// Create panel
	resp, body := postJSON(t, "/api/judge-panels", map[string]interface{}{
		"name":           "Test Panel",
		"final_judge_id": finalID,
		"jury_judge_ids": []string{juryID},
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create panel status = %d, body = %v", resp.StatusCode, body)
	}
	panelID, ok := body["id"].(string)
	if !ok || panelID == "" {
		t.Fatal("missing panel id")
	}

	// List
	resp, body = getJSON(t, "/api/judge-panels", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list panels status = %d", resp.StatusCode)
	}

	// Get
	resp, body = getJSON(t, "/api/judge-panels/"+panelID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get panel status = %d", resp.StatusCode)
	}
	if body["name"] != "Test Panel" {
		t.Errorf("name = %v, want 'Test Panel'", body["name"])
	}

	// Delete
	delResp := deleteJSON(t, "/api/judge-panels/"+panelID, token)
	if delResp.StatusCode != 200 {
		t.Errorf("delete panel status = %d", delResp.StatusCode)
	}

	// Cleanup
	deleteJSON(t, "/api/judges/"+juryID, token)
	deleteJSON(t, "/api/judges/"+finalID, token)
}

// ── Scenario Tests ──────────────────────────────────────────

func TestScenarioCRUD(t *testing.T) {
	token := registerAndGetToken(t)

	scenarioJSON := `[{"input":"What is 2+2?","expected_info_with_score":[{"info":"The answer is 4","score":10}]}]`
	b64Content := base64.StdEncoding.EncodeToString([]byte(scenarioJSON))

	// Create
	resp, body := postJSON(t, "/api/scenarios", map[string]string{
		"name": "Math Test", "file_content": b64Content,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create scenario status = %d, body = %v", resp.StatusCode, body)
	}
	scenarioID, ok := body["id"].(string)
	if !ok || scenarioID == "" {
		t.Fatal("missing scenario id")
	}

	// List
	resp, body = getJSON(t, "/api/scenarios", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list scenarios status = %d", resp.StatusCode)
	}

	// Get (should include parsed questions)
	resp, body = getJSON(t, "/api/scenarios/"+scenarioID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get scenario status = %d", resp.StatusCode)
	}
	if body["name"] != "Math Test" {
		t.Errorf("name = %v, want 'Math Test'", body["name"])
	}
	questions, ok := body["questions"].([]interface{})
	if !ok || len(questions) == 0 {
		t.Error("expected at least 1 question in scenario detail")
	}

	// Update
	updatedJSON := `[{"input":"What is 3+3?","expected_info_with_score":[{"info":"The answer is 6","score":15}]}]`
	updatedB64 := base64.StdEncoding.EncodeToString([]byte(updatedJSON))
	resp, _ = putJSON(t, "/api/scenarios/"+scenarioID, map[string]string{
		"name": "Math Test v2", "file_content": updatedB64,
	}, token)
	if resp.StatusCode != 200 {
		t.Fatalf("update scenario status = %d", resp.StatusCode)
	}

	// Delete
	delResp := deleteJSON(t, "/api/scenarios/"+scenarioID, token)
	if delResp.StatusCode != 200 {
		t.Errorf("delete scenario status = %d", delResp.StatusCode)
	}
}

func TestScenarioUTF8(t *testing.T) {
	token := registerAndGetToken(t)

	scenarioJSON := `[{"input":"سلام، حالت چطوره؟","expected_info_with_score":[{"info":"پاسخ مناسب","score":10}]}]`
	b64Content := base64.StdEncoding.EncodeToString([]byte(scenarioJSON))

	resp, body := postJSON(t, "/api/scenarios", map[string]string{
		"name": "Persian Test", "file_content": b64Content,
	}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("create persian scenario status = %d, body = %v", resp.StatusCode, body)
	}
	scenarioID := body["id"].(string)

	// Verify content round-trips correctly
	resp, body = getJSON(t, "/api/scenarios/"+scenarioID, token)
	if resp.StatusCode != 200 {
		t.Fatalf("get scenario status = %d", resp.StatusCode)
	}
	questions := body["questions"].([]interface{})
	q := questions[0].(map[string]interface{})
	if q["input"] != "سلام، حالت چطوره؟" {
		t.Errorf("Persian input not preserved: %v", q["input"])
	}

	deleteJSON(t, "/api/scenarios/"+scenarioID, token)
}

// ── Evaluation Tests ────────────────────────────────────────

func TestEvaluationRequiresPanel(t *testing.T) {
	token := registerAndGetToken(t)

	_, agentBody := postJSON(t, "/api/agents", map[string]string{
		"name": "Eval Agent", "llm_address": "http://localhost:11434/v1/chat/completions",
	}, token)
	agentID := agentBody["id"].(string)

	scenarioJSON := `[{"input":"test","expected_info_with_score":[{"info":"info","score":5}]}]`
	b64 := base64.StdEncoding.EncodeToString([]byte(scenarioJSON))
	_, scenBody := postJSON(t, "/api/scenarios", map[string]string{
		"name": "Eval Scenario", "file_content": b64,
	}, token)
	scenarioID := scenBody["id"].(string)

	// Create evaluation without judge panel — should fail
	resp, _ := postJSON(t, "/api/evaluations", map[string]interface{}{
		"agent_id":    agentID,
		"type":        "single_agent",
		"scenario_id": scenarioID,
	}, token)
	if resp.StatusCode == 201 {
		t.Error("evaluation without judge_panel_id should fail")
	}

	// Cleanup
	deleteJSON(t, "/api/scenarios/"+scenarioID, token)
	deleteJSON(t, "/api/agents/"+agentID, token)
}

func TestEvaluationList(t *testing.T) {
	token := registerAndGetToken(t)

	resp, _ := getJSON(t, "/api/evaluations", token)
	if resp.StatusCode != 200 {
		t.Fatalf("list evaluations status = %d", resp.StatusCode)
	}
}

// ── Result Tests ────────────────────────────────────────────

func TestResultList(t *testing.T) {
	token := registerAndGetToken(t)

	resp, _ := getJSON(t, "/api/results/evaluation/00000000-0000-0000-0000-000000000000", token)
	// A non-existent evaluation should return 200 with empty results or 404
	if resp.StatusCode != 200 && resp.StatusCode != 404 {
		t.Errorf("result for missing eval status = %d", resp.StatusCode)
	}
}

// ── Test Helpers ────────────────────────────────────────────

func registerAndGetToken(t *testing.T) string {
	t.Helper()
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	_, body := postJSON(t, "/api/auth/register", map[string]string{
		"email": email, "password": "testpass123", "name": "Test",
	}, "")
	token, ok := body["token"].(string)
	if !ok || token == "" {
		t.Fatal("failed to register test user")
	}
	return token
}
