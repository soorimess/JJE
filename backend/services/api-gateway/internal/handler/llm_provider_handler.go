package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	llmpb "github.com/soorimess/JJE/proto/llm_provider"
)

type LLMProviderHandler struct {
	client llmpb.LLMProviderServiceClient
}

func NewLLMProviderHandler(client llmpb.LLMProviderServiceClient) *LLMProviderHandler {
	return &LLMProviderHandler{client: client}
}

type createProviderReq struct {
	Name                     string  `json:"name" binding:"required"`
	BaseURL                  string  `json:"base_url" binding:"required"`
	APIToken                 string  `json:"api_token"`
	OpenAICompatible         bool    `json:"openai_compatible"`
	TimeoutSeconds           int32   `json:"timeout_seconds"`
	DefaultTemperature       float64 `json:"default_temperature"`
	DefaultTopP              float64 `json:"default_top_p"`
	DefaultMaxTokens         int32   `json:"default_max_tokens"`
	DefaultFrequencyPenalty  float64 `json:"default_frequency_penalty"`
	DefaultTopK              int32   `json:"default_top_k"`
	DefaultRepetitionPenalty float64 `json:"default_repetition_penalty"`
	DefaultPresencePenalty   float64 `json:"default_presence_penalty"`
}

type updateProviderReq struct {
	Name                     string  `json:"name" binding:"required"`
	BaseURL                  string  `json:"base_url" binding:"required"`
	APIToken                 string  `json:"api_token"`
	OpenAICompatible         bool    `json:"openai_compatible"`
	TimeoutSeconds           int32   `json:"timeout_seconds"`
	DefaultTemperature       float64 `json:"default_temperature"`
	DefaultTopP              float64 `json:"default_top_p"`
	DefaultMaxTokens         int32   `json:"default_max_tokens"`
	DefaultFrequencyPenalty  float64 `json:"default_frequency_penalty"`
	DefaultTopK              int32   `json:"default_top_k"`
	DefaultRepetitionPenalty float64 `json:"default_repetition_penalty"`
	DefaultPresencePenalty   float64 `json:"default_presence_penalty"`
}

func protoProviderToRest(p *llmpb.ProviderResponse) gin.H {
	r := gin.H{
		"id":                         p.GetId(),
		"user_id":                    p.GetUserId(),
		"name":                       p.GetName(),
		"base_url":                   p.GetBaseUrl(),
		"api_token":                  p.GetApiToken(),
		"openai_compatible":          p.GetOpenaiCompatible(),
		"timeout_seconds":            p.GetTimeoutSeconds(),
		"default_temperature":        p.GetDefaultTemperature(),
		"default_top_p":              p.GetDefaultTopP(),
		"default_max_tokens":         p.GetDefaultMaxTokens(),
		"default_frequency_penalty":  p.GetDefaultFrequencyPenalty(),
		"default_top_k":              p.GetDefaultTopK(),
		"default_repetition_penalty": p.GetDefaultRepetitionPenalty(),
		"default_presence_penalty":   p.GetDefaultPresencePenalty(),
	}
	if t := p.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime().Format(time.RFC3339)
	}
	if t := p.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime().Format(time.RFC3339)
	}
	return r
}

func (h *LLMProviderHandler) Create(c *gin.Context) {
	var req createProviderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts := req.TimeoutSeconds
	if ts <= 0 {
		ts = 120
	}
	resp, err := h.client.CreateProvider(c.Request.Context(), &llmpb.CreateProviderRequest{
		UserId:                   getUserID(c),
		Name:                     req.Name,
		BaseUrl:                  req.BaseURL,
		ApiToken:                 req.APIToken,
		OpenaiCompatible:         req.OpenAICompatible,
		TimeoutSeconds:           ts,
		DefaultTemperature:       req.DefaultTemperature,
		DefaultTopP:              req.DefaultTopP,
		DefaultMaxTokens:         req.DefaultMaxTokens,
		DefaultFrequencyPenalty:  req.DefaultFrequencyPenalty,
		DefaultTopK:              req.DefaultTopK,
		DefaultRepetitionPenalty: req.DefaultRepetitionPenalty,
		DefaultPresencePenalty:   req.DefaultPresencePenalty,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoProviderToRest(resp))
}

func (h *LLMProviderHandler) Get(c *gin.Context) {
	resp, err := h.client.GetProvider(c.Request.Context(), &llmpb.GetProviderRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoProviderToRest(resp))
}

func (h *LLMProviderHandler) List(c *gin.Context) {
	resp, err := h.client.ListProviders(c.Request.Context(), &llmpb.ListProvidersRequest{
		UserId: getUserID(c), Page: 1, Limit: 100,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	providers := make([]gin.H, 0, len(resp.GetProviders()))
	for _, p := range resp.GetProviders() {
		providers = append(providers, protoProviderToRest(p))
	}
	c.JSON(http.StatusOK, gin.H{"providers": providers, "total": resp.GetTotal()})
}

func (h *LLMProviderHandler) Update(c *gin.Context) {
	var req updateProviderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts := req.TimeoutSeconds
	if ts <= 0 {
		ts = 120
	}
	resp, err := h.client.UpdateProvider(c.Request.Context(), &llmpb.UpdateProviderRequest{
		Id:                       c.Param("id"),
		UserId:                   getUserID(c),
		Name:                     req.Name,
		BaseUrl:                  req.BaseURL,
		ApiToken:                 req.APIToken,
		OpenaiCompatible:         req.OpenAICompatible,
		TimeoutSeconds:           ts,
		DefaultTemperature:       req.DefaultTemperature,
		DefaultTopP:              req.DefaultTopP,
		DefaultMaxTokens:         req.DefaultMaxTokens,
		DefaultFrequencyPenalty:  req.DefaultFrequencyPenalty,
		DefaultTopK:              req.DefaultTopK,
		DefaultRepetitionPenalty: req.DefaultRepetitionPenalty,
		DefaultPresencePenalty:   req.DefaultPresencePenalty,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoProviderToRest(resp))
}

func (h *LLMProviderHandler) Delete(c *gin.Context) {
	_, err := h.client.DeleteProvider(c.Request.Context(), &llmpb.DeleteProviderRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
