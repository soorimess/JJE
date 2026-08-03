package llmclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSimpleCall_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %q, want application/json", ct)
		}

		var req ChatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) != 2 {
			t.Errorf("expected 2 messages, got %d", len(req.Messages))
		}

		resp := ChatResponse{
			ID: "test-id",
			Choices: []ChatChoice{
				{Index: 0, Message: ChatMessage{Role: "assistant", Content: "Hello from LLM"}},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := New(5 * time.Second)
	result, err := client.SimpleCall(context.Background(), server.URL, "You are a helper", "Say hello")
	if err != nil {
		t.Fatalf("SimpleCall() error = %v", err)
	}
	if result != "Hello from LLM" {
		t.Errorf("SimpleCall() = %q, want %q", result, "Hello from LLM")
	}
}

func TestSimpleCall_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer server.Close()

	client := New(5 * time.Second)
	_, err := client.SimpleCall(context.Background(), server.URL, "sys", "usr")
	if err == nil {
		t.Error("expected error for 500 response")
	}
}

func TestSimpleCall_EmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ChatResponse{ID: "x", Choices: []ChatChoice{}})
	}))
	defer server.Close()

	client := New(5 * time.Second)
	_, err := client.SimpleCall(context.Background(), server.URL, "sys", "usr")
	if err == nil {
		t.Error("expected error for empty choices")
	}
}

func TestCall_InvalidURL(t *testing.T) {
	client := New(2 * time.Second)
	_, err := client.Call(context.Background(), "http://localhost:1", ChatRequest{})
	if err == nil {
		t.Error("expected error for unreachable server")
	}
}

func TestCallWithToken_BearerHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-token-123" {
			t.Errorf("Authorization = %q, want %q", authHeader, "Bearer test-token-123")
		}
		resp := ChatResponse{
			ID:      "tok",
			Choices: []ChatChoice{{Message: ChatMessage{Role: "assistant", Content: "ok"}}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := New(5 * time.Second)
	resp, err := client.CallWithToken(context.Background(), server.URL, "test-token-123", ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("CallWithToken() error = %v", err)
	}
	if resp.Choices[0].Message.Content != "ok" {
		t.Errorf("content = %q, want %q", resp.Choices[0].Message.Content, "ok")
	}
}

func TestCallWithToken_NoToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected no Authorization header, got %q", auth)
		}
		json.NewEncoder(w).Encode(ChatResponse{
			ID:      "no-tok",
			Choices: []ChatChoice{{Message: ChatMessage{Content: "fine"}}},
		})
	}))
	defer server.Close()

	client := New(5 * time.Second)
	_, err := client.CallWithToken(context.Background(), server.URL, "", ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("error = %v", err)
	}
}

func TestChatRequest_OmitsZeroFields(t *testing.T) {
	req := ChatRequest{
		Messages:    []ChatMessage{{Role: "user", Content: "hi"}},
		Temperature: 0.7,
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]interface{}
	json.Unmarshal(data, &m)

	if _, ok := m["top_k"]; ok {
		t.Error("top_k should be omitted when zero")
	}
	if _, ok := m["repetition_penalty"]; ok {
		t.Error("repetition_penalty should be omitted when zero")
	}
	if _, ok := m["presence_penalty"]; ok {
		t.Error("presence_penalty should be omitted when zero")
	}
	if _, ok := m["frequency_penalty"]; ok {
		t.Error("frequency_penalty should be omitted when zero")
	}
	if _, ok := m["max_tokens"]; ok {
		t.Error("max_tokens should be omitted when zero")
	}
	if _, ok := m["temperature"]; !ok {
		t.Error("temperature should be present when non-zero")
	}
}

func TestChatRequest_IncludesAllFields(t *testing.T) {
	req := ChatRequest{
		Model:             "gpt-4",
		Messages:          []ChatMessage{{Role: "user", Content: "test"}},
		Temperature:       0.7,
		MaxTokens:         1024,
		TopP:              0.9,
		TopK:              40,
		FrequencyPenalty:  0.5,
		RepetitionPenalty: 1.15,
		PresencePenalty:   0.6,
	}
	data, _ := json.Marshal(req)
	var m map[string]interface{}
	json.Unmarshal(data, &m)

	expected := []string{"model", "messages", "temperature", "max_tokens", "top_p", "top_k", "frequency_penalty", "repetition_penalty", "presence_penalty"}
	for _, key := range expected {
		if _, ok := m[key]; !ok {
			t.Errorf("expected key %q to be present in serialized JSON", key)
		}
	}
}

func TestSimpleCallWithToken_ModelAndToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "my-model" {
			t.Errorf("Model = %q, want %q", req.Model, "my-model")
		}
		auth := r.Header.Get("Authorization")
		if auth != "Bearer my-token" {
			t.Errorf("Authorization = %q, want %q", auth, "Bearer my-token")
		}
		json.NewEncoder(w).Encode(ChatResponse{
			ID:      "m",
			Choices: []ChatChoice{{Message: ChatMessage{Content: "reply"}}},
		})
	}))
	defer server.Close()

	client := New(5 * time.Second)
	result, err := client.SimpleCallWithToken(context.Background(), server.URL, "my-token", "my-model", "system", "user msg")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if result != "reply" {
		t.Errorf("result = %q, want %q", result, "reply")
	}
}

func TestHealthCheck_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(5 * time.Second)
	if err := client.HealthCheck(context.Background(), server.URL); err != nil {
		t.Errorf("HealthCheck() error = %v", err)
	}
}

func TestHealthCheck_Failure(t *testing.T) {
	client := New(2 * time.Second)
	if err := client.HealthCheck(context.Background(), "http://localhost:1"); err == nil {
		t.Error("expected error for unreachable endpoint")
	}
}

func TestNormalizeChatEndpoint(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"http://llm:8080", "http://llm:8080/chat/completions"},
		{"http://llm:8080/", "http://llm:8080/chat/completions"},
		{"http://llm:8080/v1", "http://llm:8080/v1/chat/completions"},
		{"http://llm:8080/v1/chat/completions", "http://llm:8080/v1/chat/completions"},
		{"http://llm:8080/v1/chat/completions/", "http://llm:8080/v1/chat/completions"},
	}
	for _, tt := range tests {
		got := NormalizeChatEndpoint(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeChatEndpoint(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNormalizeModelsEndpoint(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"http://llm:8080", "http://llm:8080/models"},
		{"http://llm:8080/v1", "http://llm:8080/v1/models"},
		{"http://llm:8080/v1/models", "http://llm:8080/v1/models"},
	}
	for _, tt := range tests {
		got := NormalizeModelsEndpoint(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeModelsEndpoint(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNewDefault(t *testing.T) {
	client := NewDefault()
	if client == nil {
		t.Fatal("NewDefault returned nil")
	}
	if client.httpClient == nil {
		t.Error("httpClient is nil")
	}
}
