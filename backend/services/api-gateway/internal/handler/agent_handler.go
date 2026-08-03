package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/soorimess/JJE/pkg/llmclient"
	agentpb "github.com/soorimess/JJE/proto/agent"
)

type AgentHandler struct {
	client agentpb.AgentServiceClient
}

func NewAgentHandler(client agentpb.AgentServiceClient) *AgentHandler {
	return &AgentHandler{client: client}
}

type createAgentReq struct {
	Name              string   `json:"name" binding:"required"`
	LLMAddress        string   `json:"llm_address"`
	LLMToken          string   `json:"llm_token"`
	LLMModelName      string   `json:"llm_model_name"`
	OpenAICompat      bool     `json:"openai_compatible"`
	SystemPrompt      string   `json:"system_prompt"`
	Description       string   `json:"description"`
	TimeoutSeconds    int      `json:"timeout_seconds"`
	LLMProviderID     string   `json:"llm_provider_id"`
	Temperature       *float64 `json:"temperature"`
	TopP              *float64 `json:"top_p"`
	MaxTokens         *int32   `json:"max_tokens"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	TopK              *int32   `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	PresencePenalty   *float64 `json:"presence_penalty"`
}

type updateAgentReq struct {
	Name              string   `json:"name" binding:"required"`
	LLMAddress        string   `json:"llm_address"`
	LLMToken          string   `json:"llm_token"`
	LLMModelName      string   `json:"llm_model_name"`
	OpenAICompat      bool     `json:"openai_compatible"`
	SystemPrompt      string   `json:"system_prompt"`
	Description       string   `json:"description"`
	TimeoutSeconds    int      `json:"timeout_seconds"`
	LLMProviderID     string   `json:"llm_provider_id"`
	Temperature       *float64 `json:"temperature"`
	TopP              *float64 `json:"top_p"`
	MaxTokens         *int32   `json:"max_tokens"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	TopK              *int32   `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	PresencePenalty   *float64 `json:"presence_penalty"`
}

type agentRestResponse struct {
	ID                string   `json:"id"`
	UserID            string   `json:"user_id"`
	Name              string   `json:"name"`
	LLMAddress        string   `json:"llm_address"`
	LLMToken          string   `json:"llm_token"`
	LLMModelName      string   `json:"llm_model_name"`
	OpenAICompat      bool     `json:"openai_compatible"`
	SystemPrompt      string   `json:"system_prompt"`
	Description       string   `json:"description"`
	TimeoutSeconds    int      `json:"timeout_seconds"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	LLMProviderID     string   `json:"llm_provider_id"`
	Temperature       *float64 `json:"temperature"`
	TopP              *float64 `json:"top_p"`
	MaxTokens         *int32   `json:"max_tokens"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	TopK              *int32   `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	PresencePenalty   *float64 `json:"presence_penalty"`
}

type agentConfigJSON struct {
	LLMToken       string `json:"llm_token"`
	LLMModelName   string `json:"llm_model_name"`
	OpenAICompat   bool   `json:"openai_compatible"`
	Description    string `json:"description"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func packConfig(token, model, description string, openaiCompat bool, timeoutSeconds int) string {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 120
	}
	cfg := agentConfigJSON{
		LLMToken:       token,
		LLMModelName:   model,
		OpenAICompat:   openaiCompat,
		Description:    description,
		TimeoutSeconds: timeoutSeconds,
	}
	b, _ := json.Marshal(cfg)
	return string(b)
}

func unpackConfig(configJSON string) agentConfigJSON {
	var cfg agentConfigJSON
	cfg.OpenAICompat = true
	cfg.TimeoutSeconds = 120
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return cfg
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 120
	}
	return cfg
}

func protoToRest(resp *agentpb.AgentResponse) agentRestResponse {
	cfg := unpackConfig(resp.GetConfigJson())
	r := agentRestResponse{
		ID: resp.GetId(), UserID: resp.GetUserId(), Name: resp.GetName(),
		LLMAddress: resp.GetLlmAddress(), LLMToken: cfg.LLMToken, LLMModelName: cfg.LLMModelName,
		OpenAICompat: cfg.OpenAICompat, TimeoutSeconds: cfg.TimeoutSeconds,
		SystemPrompt: resp.GetSystemPrompt(), Description: cfg.Description,
		LLMProviderID: resp.GetLlmProviderId(),
	}
	if resp.GetTemperature() != 0 {
		t := resp.GetTemperature()
		r.Temperature = &t
	}
	if resp.GetTopP() != 0 {
		t := resp.GetTopP()
		r.TopP = &t
	}
	if resp.GetMaxTokens() != 0 {
		t := resp.GetMaxTokens()
		r.MaxTokens = &t
	}
	if resp.GetFrequencyPenalty() != 0 {
		t := resp.GetFrequencyPenalty()
		r.FrequencyPenalty = &t
	}
	if resp.GetTopK() != 0 {
		t := resp.GetTopK()
		r.TopK = &t
	}
	if resp.GetRepetitionPenalty() != 0 {
		t := resp.GetRepetitionPenalty()
		r.RepetitionPenalty = &t
	}
	if resp.GetPresencePenalty() != 0 {
		t := resp.GetPresencePenalty()
		r.PresencePenalty = &t
	}
	if t := resp.GetCreatedAt(); t != nil {
		r.CreatedAt = t.AsTime().Format(time.RFC3339)
	}
	if t := resp.GetUpdatedAt(); t != nil {
		r.UpdatedAt = t.AsTime().Format(time.RFC3339)
	}
	return r
}

func (h *AgentHandler) Create(c *gin.Context) {
	var req createAgentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pbReq := &agentpb.CreateAgentRequest{
		UserId: getUserID(c), Name: req.Name, LlmAddress: req.LLMAddress,
		SystemPrompt:  req.SystemPrompt,
		ConfigJson:    packConfig(req.LLMToken, req.LLMModelName, req.Description, req.OpenAICompat, req.TimeoutSeconds),
		LlmProviderId: req.LLMProviderID,
	}
	if req.Temperature != nil {
		pbReq.Temperature = *req.Temperature
	}
	if req.TopP != nil {
		pbReq.TopP = *req.TopP
	}
	if req.MaxTokens != nil {
		pbReq.MaxTokens = *req.MaxTokens
	}
	if req.FrequencyPenalty != nil {
		pbReq.FrequencyPenalty = *req.FrequencyPenalty
	}
	if req.TopK != nil {
		pbReq.TopK = *req.TopK
	}
	if req.RepetitionPenalty != nil {
		pbReq.RepetitionPenalty = *req.RepetitionPenalty
	}
	if req.PresencePenalty != nil {
		pbReq.PresencePenalty = *req.PresencePenalty
	}
	resp, err := h.client.CreateAgent(c.Request.Context(), pbReq)
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoToRest(resp))
}

func (h *AgentHandler) Get(c *gin.Context) {
	resp, err := h.client.GetAgent(c.Request.Context(), &agentpb.GetAgentRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoToRest(resp))
}

func (h *AgentHandler) List(c *gin.Context) {
	resp, err := h.client.ListAgents(c.Request.Context(), &agentpb.ListAgentsRequest{
		UserId: getUserID(c), Page: 1, Limit: 50,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	var agents []agentRestResponse
	for _, a := range resp.GetAgents() {
		agents = append(agents, protoToRest(a))
	}
	if agents == nil {
		agents = []agentRestResponse{}
	}
	c.JSON(http.StatusOK, gin.H{"agents": agents, "total": resp.GetTotal()})
}

func (h *AgentHandler) Update(c *gin.Context) {
	var req updateAgentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pbReq := &agentpb.UpdateAgentRequest{
		Id: c.Param("id"), UserId: getUserID(c), Name: req.Name,
		LlmAddress:    req.LLMAddress,
		SystemPrompt:  req.SystemPrompt,
		ConfigJson:    packConfig(req.LLMToken, req.LLMModelName, req.Description, req.OpenAICompat, req.TimeoutSeconds),
		LlmProviderId: req.LLMProviderID,
	}
	if req.Temperature != nil {
		pbReq.Temperature = *req.Temperature
	}
	if req.TopP != nil {
		pbReq.TopP = *req.TopP
	}
	if req.MaxTokens != nil {
		pbReq.MaxTokens = *req.MaxTokens
	}
	if req.FrequencyPenalty != nil {
		pbReq.FrequencyPenalty = *req.FrequencyPenalty
	}
	if req.TopK != nil {
		pbReq.TopK = *req.TopK
	}
	if req.RepetitionPenalty != nil {
		pbReq.RepetitionPenalty = *req.RepetitionPenalty
	}
	if req.PresencePenalty != nil {
		pbReq.PresencePenalty = *req.PresencePenalty
	}
	resp, err := h.client.UpdateAgent(c.Request.Context(), pbReq)
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoToRest(resp))
}

func (h *AgentHandler) Delete(c *gin.Context) {
	resp, err := h.client.DeleteAgent(c.Request.Context(), &agentpb.DeleteAgentRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

type fetchModelsReq struct {
	Address string `json:"address" binding:"required"`
	Token   string `json:"token"`
}

// FetchLLMModels proxies a request to the LLM host's /v1/models endpoint
func (h *AgentHandler) FetchLLMModels(c *gin.Context) {
	var req fetchModelsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	url := llmclient.NormalizeModelsEndpoint(req.Address)
	httpReq, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, url, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid LLM address"})
		return
	}
	if req.Token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.Token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("cannot reach LLM host: %v", err)})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": fmt.Sprintf("LLM host returned %d", resp.StatusCode)})
		return
	}

	c.Data(http.StatusOK, "application/json", body)
}
