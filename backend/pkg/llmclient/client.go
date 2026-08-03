package llmclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func New(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
	}
}

func NewDefault() *Client {
	return New(60 * time.Second)
}

// OpenAI-compatible request/response structures

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model             string        `json:"model,omitempty"`
	Messages          []ChatMessage `json:"messages"`
	Temperature       float64       `json:"temperature,omitempty"`
	MaxTokens         int           `json:"max_tokens,omitempty"`
	TopP              float64       `json:"top_p,omitempty"`
	TopK              int           `json:"top_k,omitempty"`
	FrequencyPenalty  float64       `json:"frequency_penalty,omitempty"`
	RepetitionPenalty float64       `json:"repetition_penalty,omitempty"`
	PresencePenalty   float64       `json:"presence_penalty,omitempty"`
}

type ChatChoice struct {
	Index   int         `json:"index"`
	Message ChatMessage `json:"message"`
}

type ChatResponse struct {
	ID      string       `json:"id"`
	Choices []ChatChoice `json:"choices"`
}

// Call sends a chat completion request to the given LLM endpoint.
func (c *Client) Call(ctx context.Context, endpoint string, req ChatRequest) (*ChatResponse, error) {
	return c.CallWithToken(ctx, endpoint, "", req)
}

// NormalizeChatEndpoint appends /chat/completions to an OpenAI-compatible base URL.
func NormalizeChatEndpoint(endpoint string) string {
	endpoint = strings.TrimRight(endpoint, "/")
	if strings.HasSuffix(endpoint, "/chat/completions") {
		return endpoint
	}
	return endpoint + "/chat/completions"
}

// NormalizeModelsEndpoint appends /models to an OpenAI-compatible base URL.
func NormalizeModelsEndpoint(endpoint string) string {
	endpoint = strings.TrimRight(endpoint, "/")
	if strings.HasSuffix(endpoint, "/models") {
		return endpoint
	}
	return endpoint + "/models"
}

// CallWithToken sends a chat completion request with an optional Bearer token.
func (c *Client) CallWithToken(ctx context.Context, endpoint, token string, req ChatRequest) (*ChatResponse, error) {
	endpoint = NormalizeChatEndpoint(endpoint)
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("LLM returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &chatResp, nil
}

// SimpleCall is a convenience method: send a system prompt + user message, get the reply text.
func (c *Client) SimpleCall(ctx context.Context, endpoint, systemPrompt, userMessage string) (string, error) {
	return c.SimpleCallWithToken(ctx, endpoint, "", "", systemPrompt, userMessage)
}

// SimpleCallWithToken sends a system prompt + user message with an optional Bearer token and model name.
func (c *Client) SimpleCallWithToken(ctx context.Context, endpoint, token, model, systemPrompt, userMessage string) (string, error) {
	req := ChatRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
		Temperature: 0.0,
	}

	resp, err := c.CallWithToken(ctx, endpoint, token, req)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices in LLM response")
	}

	return resp.Choices[0].Message.Content, nil
}

// HealthCheck verifies that an LLM endpoint is reachable.
func (c *Client) HealthCheck(ctx context.Context, endpoint string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create health check request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("LLM endpoint unreachable: %w", err)
	}
	defer resp.Body.Close()

	return nil
}
