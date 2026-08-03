package handler

import (
	"encoding/base64"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	testpb "github.com/soorimess/JJE/proto/test"
)

type ScenarioHandler struct {
	client testpb.TestServiceClient
}

func NewScenarioHandler(client testpb.TestServiceClient) *ScenarioHandler {
	return &ScenarioHandler{client: client}
}

type createScenarioReq struct {
	Name        string `json:"name" binding:"required"`
	FileContent string `json:"file_content" binding:"required"`
}

type updateScenarioReq struct {
	Name        string `json:"name" binding:"required"`
	FileContent string `json:"file_content"`
}

func (h *ScenarioHandler) Create(c *gin.Context) {
	var req createScenarioReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	decoded, err := base64.StdEncoding.DecodeString(req.FileContent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base64 content"})
		return
	}
	resp, err := h.client.CreateScenario(c.Request.Context(), &testpb.CreateScenarioRequest{
		UserId: getUserID(c), Name: req.Name, FileContent: decoded,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoScenarioToRest(resp))
}

func (h *ScenarioHandler) Get(c *gin.Context) {
	resp, err := h.client.GetScenario(c.Request.Context(), &testpb.GetScenarioRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoScenarioDetailToRest(resp))
}

func (h *ScenarioHandler) List(c *gin.Context) {
	resp, err := h.client.ListScenarios(c.Request.Context(), &testpb.ListScenariosRequest{
		UserId: getUserID(c), Page: 1, Limit: 100,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	scenarios := make([]gin.H, 0, len(resp.GetScenarios()))
	for _, s := range resp.GetScenarios() {
		scenarios = append(scenarios, protoScenarioToRest(s))
	}
	c.JSON(http.StatusOK, gin.H{"scenarios": scenarios, "total": resp.GetTotal()})
}

func (h *ScenarioHandler) Update(c *gin.Context) {
	var req updateScenarioReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var decoded []byte
	if req.FileContent != "" {
		var err error
		decoded, err = base64.StdEncoding.DecodeString(req.FileContent)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base64 content"})
			return
		}
	}
	resp, err := h.client.UpdateScenario(c.Request.Context(), &testpb.UpdateScenarioRequest{
		Id: c.Param("id"), UserId: getUserID(c), Name: req.Name, FileContent: decoded,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoScenarioToRest(resp))
}

func (h *ScenarioHandler) Delete(c *gin.Context) {
	_, err := h.client.DeleteScenario(c.Request.Context(), &testpb.DeleteScenarioRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func protoScenarioToRest(s *testpb.ScenarioResponse) gin.H {
	r := gin.H{
		"id":      s.GetId(),
		"user_id": s.GetUserId(),
		"name":    s.GetName(),
	}
	if t := s.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime().Format(time.RFC3339)
	}
	if t := s.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime().Format(time.RFC3339)
	}
	return r
}

func protoScenarioDetailToRest(s *testpb.ScenarioDetailResponse) gin.H {
	questions := make([]gin.H, 0, len(s.GetQuestions()))
	for _, q := range s.GetQuestions() {
		eis := make([]gin.H, 0, len(q.GetExpectedInfo()))
		for _, ei := range q.GetExpectedInfo() {
			eis = append(eis, gin.H{"info": ei.GetInfo(), "score": ei.GetScore()})
		}
		questions = append(questions, gin.H{"input": q.GetInput(), "expected_info": eis})
	}
	r := gin.H{
		"id":        s.GetId(),
		"user_id":   s.GetUserId(),
		"name":      s.GetName(),
		"questions": questions,
	}
	if t := s.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime().Format(time.RFC3339)
	}
	if t := s.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime().Format(time.RFC3339)
	}
	return r
}
