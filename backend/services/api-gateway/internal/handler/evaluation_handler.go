package handler

import (
	"encoding/base64"
	"net/http"

	"github.com/gin-gonic/gin"
	evalpb "github.com/soorimess/JJE/proto/evaluation"
)

type EvaluationHandler struct {
	client evalpb.EvaluationServiceClient
}

func NewEvaluationHandler(client evalpb.EvaluationServiceClient) *EvaluationHandler {
	return &EvaluationHandler{client: client}
}

type createEvalReq struct {
	AgentID      string `json:"agent_id"`
	ChainID      string `json:"chain_id"`
	Type         string `json:"type" binding:"required,oneof=single_agent chain"`
	ScenarioFile string `json:"scenario_file"`
	JudgePanelID string `json:"judge_panel_id"`
	ScenarioID   string `json:"scenario_id"`
}

func evalTypeToProto(t string) evalpb.EvaluationType {
	switch t {
	case "chain", "chain_end_only":
		return evalpb.EvaluationType_CHAIN
	default:
		return evalpb.EvaluationType_SINGLE_AGENT
	}
}

func protoTypeToString(t evalpb.EvaluationType) string {
	switch t {
	case evalpb.EvaluationType_CHAIN:
		return "chain"
	default:
		return "single_agent"
	}
}

func protoStatusToString(s evalpb.EvaluationStatus) string {
	switch s {
	case evalpb.EvaluationStatus_RUNNING:
		return "running"
	case evalpb.EvaluationStatus_COMPLETED:
		return "completed"
	case evalpb.EvaluationStatus_FAILED:
		return "failed"
	default:
		return "pending"
	}
}

func protoEvalToRest(e *evalpb.EvaluationResponse) gin.H {
	r := gin.H{
		"id":             e.GetId(),
		"user_id":        e.GetUserId(),
		"agent_id":       e.GetAgentId(),
		"chain_id":       e.GetChainId(),
		"eval_type":      protoTypeToString(e.GetType()),
		"status":         protoStatusToString(e.GetStatus()),
		"judge_panel_id": e.GetJudgePanelId(),
		"scenario_id":    e.GetScenarioId(),
	}
	if t := e.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime()
	}
	if t := e.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime()
	}
	if t := e.GetCompletedAt(); t != nil && t.GetSeconds() > 0 {
		r["completed_at"] = t.AsTime()
	}
	return r
}

func (h *EvaluationHandler) Create(c *gin.Context) {
	var req createEvalReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var scenarioBytes []byte
	if req.ScenarioFile != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.ScenarioFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base64 scenario file"})
			return
		}
		scenarioBytes = decoded
	}

	pbReq := &evalpb.CreateEvaluationRequest{
		UserId:         getUserID(c),
		AgentId:        req.AgentID,
		ChainId:        req.ChainID,
		Type:           evalTypeToProto(req.Type),
		ScenarioFile:   scenarioBytes,
		ScenarioFormat: "json",
		JudgePanelId:   req.JudgePanelID,
		ScenarioId:     req.ScenarioID,
	}

	resp, err := h.client.CreateEvaluation(c.Request.Context(), pbReq)
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoEvalToRest(resp))
}

func (h *EvaluationHandler) Get(c *gin.Context) {
	resp, err := h.client.GetEvaluation(c.Request.Context(), &evalpb.GetEvaluationRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoEvalToRest(resp))
}

func (h *EvaluationHandler) List(c *gin.Context) {
	resp, err := h.client.ListEvaluations(c.Request.Context(), &evalpb.ListEvaluationsRequest{
		UserId: getUserID(c), Page: 1, Limit: 50,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	evals := make([]gin.H, 0, len(resp.GetEvaluations()))
	for _, e := range resp.GetEvaluations() {
		evals = append(evals, protoEvalToRest(e))
	}
	c.JSON(http.StatusOK, gin.H{"evaluations": evals, "total": resp.GetTotal()})
}
