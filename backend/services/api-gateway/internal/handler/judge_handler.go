package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	judgepb "github.com/soorimess/JJE/proto/judge"
)

type JudgeHandler struct {
	client judgepb.JudgeServiceClient
}

func NewJudgeHandler(client judgepb.JudgeServiceClient) *JudgeHandler {
	return &JudgeHandler{client: client}
}

type createJudgeReq struct {
	Name              string   `json:"name" binding:"required"`
	Role              string   `json:"role" binding:"required,oneof=jury final"`
	LLMEndpoint       string   `json:"llm_endpoint"`
	LLMModel          string   `json:"llm_model"`
	LLMToken          string   `json:"llm_token"`
	OpenAICompat      bool     `json:"openai_compatible"`
	SystemPrompt      string   `json:"system_prompt"`
	Temperature       float64  `json:"temperature"`
	TimeoutSeconds    int32    `json:"timeout_seconds"`
	LLMProviderID     string   `json:"llm_provider_id"`
	TopP              *float64 `json:"top_p"`
	MaxTokens         *int32   `json:"max_tokens"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	TopK              *int32   `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	PresencePenalty   *float64 `json:"presence_penalty"`
}

type updateJudgeReq struct {
	Name              string   `json:"name" binding:"required"`
	Role              string   `json:"role" binding:"required,oneof=jury final"`
	LLMEndpoint       string   `json:"llm_endpoint"`
	LLMModel          string   `json:"llm_model"`
	LLMToken          string   `json:"llm_token"`
	OpenAICompat      bool     `json:"openai_compatible"`
	SystemPrompt      string   `json:"system_prompt"`
	Temperature       float64  `json:"temperature"`
	TimeoutSeconds    int32    `json:"timeout_seconds"`
	LLMProviderID     string   `json:"llm_provider_id"`
	TopP              *float64 `json:"top_p"`
	MaxTokens         *int32   `json:"max_tokens"`
	FrequencyPenalty  *float64 `json:"frequency_penalty"`
	TopK              *int32   `json:"top_k"`
	RepetitionPenalty *float64 `json:"repetition_penalty"`
	PresencePenalty   *float64 `json:"presence_penalty"`
}

func (h *JudgeHandler) Create(c *gin.Context) {
	var req createJudgeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts := req.TimeoutSeconds
	if ts <= 0 {
		ts = 120
	}
	pbReq := &judgepb.CreateJudgeRequest{
		UserId:           getUserID(c),
		Name:             req.Name,
		Role:             stringToProtoRole(req.Role),
		LlmEndpoint:      req.LLMEndpoint,
		LlmModel:         req.LLMModel,
		LlmToken:         req.LLMToken,
		OpenaiCompatible: req.OpenAICompat,
		SystemPrompt:     req.SystemPrompt,
		Temperature:      req.Temperature,
		TimeoutSeconds:   ts,
		LlmProviderId:    req.LLMProviderID,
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
	resp, err := h.client.CreateJudge(c.Request.Context(), pbReq)
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoJudgeToRest(resp))
}

func (h *JudgeHandler) Get(c *gin.Context) {
	resp, err := h.client.GetJudge(c.Request.Context(), &judgepb.GetJudgeRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoJudgeToRest(resp))
}

func (h *JudgeHandler) List(c *gin.Context) {
	resp, err := h.client.ListJudges(c.Request.Context(), &judgepb.ListJudgesRequest{
		UserId: getUserID(c), Page: 1, Limit: 100,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	judges := make([]gin.H, 0, len(resp.GetJudges()))
	for _, j := range resp.GetJudges() {
		judges = append(judges, protoJudgeToRest(j))
	}
	c.JSON(http.StatusOK, gin.H{"judges": judges, "total": resp.GetTotal()})
}

func (h *JudgeHandler) Update(c *gin.Context) {
	var req updateJudgeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uts := req.TimeoutSeconds
	if uts <= 0 {
		uts = 120
	}
	pbReq := &judgepb.UpdateJudgeRequest{
		Id:               c.Param("id"),
		UserId:           getUserID(c),
		Name:             req.Name,
		Role:             stringToProtoRole(req.Role),
		LlmEndpoint:      req.LLMEndpoint,
		LlmModel:         req.LLMModel,
		LlmToken:         req.LLMToken,
		OpenaiCompatible: req.OpenAICompat,
		SystemPrompt:     req.SystemPrompt,
		Temperature:      req.Temperature,
		TimeoutSeconds:   uts,
		LlmProviderId:    req.LLMProviderID,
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
	resp, err := h.client.UpdateJudge(c.Request.Context(), pbReq)
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoJudgeToRest(resp))
}

func (h *JudgeHandler) Delete(c *gin.Context) {
	_, err := h.client.DeleteJudge(c.Request.Context(), &judgepb.DeleteJudgeRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func stringToProtoRole(role string) judgepb.JudgeRole {
	if role == "final" {
		return judgepb.JudgeRole_FINAL
	}
	return judgepb.JudgeRole_JURY
}

func protoJudgeToRest(j *judgepb.JudgeResponse) gin.H {
	role := "jury"
	if j.GetRole() == judgepb.JudgeRole_FINAL {
		role = "final"
	}
	ts := j.GetTimeoutSeconds()
	if ts <= 0 {
		ts = 120
	}
	r := gin.H{
		"id":                 j.GetId(),
		"user_id":            j.GetUserId(),
		"name":               j.GetName(),
		"role":               role,
		"llm_endpoint":       j.GetLlmEndpoint(),
		"llm_model":          j.GetLlmModel(),
		"llm_token":          j.GetLlmToken(),
		"openai_compatible":  j.GetOpenaiCompatible(),
		"system_prompt":      j.GetSystemPrompt(),
		"temperature":        j.GetTemperature(),
		"timeout_seconds":    ts,
		"llm_provider_id":    j.GetLlmProviderId(),
		"top_p":              j.GetTopP(),
		"max_tokens":         j.GetMaxTokens(),
		"frequency_penalty":  j.GetFrequencyPenalty(),
		"top_k":              j.GetTopK(),
		"repetition_penalty": j.GetRepetitionPenalty(),
		"presence_penalty":   j.GetPresencePenalty(),
		"created_at":         j.GetCreatedAt().AsTime(),
		"updated_at":         j.GetUpdatedAt().AsTime(),
	}
	return r
}
