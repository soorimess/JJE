package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	resultpb "github.com/soorimess/JJE/proto/result"
)

type ResultHandler struct {
	client resultpb.ResultServiceClient
}

func NewResultHandler(client resultpb.ResultServiceClient) *ResultHandler {
	return &ResultHandler{client: client}
}

func protoDetailToRest(d *resultpb.ScoreDetailResponse) gin.H {
	r := gin.H{
		"id":                        d.GetId(),
		"expected_info_id":          d.GetExpectedInfoId(),
		"expected_info_description": d.GetExpectedInfoDescription(),
		"passed":                    d.GetPassed(),
		"score_awarded":             d.GetScoreAwarded(),
		"max_score":                 d.GetMaxScore(),
		"judge_reasoning":           d.GetJudgeReasoning(),
		"vote_breakdown_json":       d.GetVoteBreakdownJson(),
		"input_prompt":              d.GetInputPrompt(),
		"agent_response":            d.GetAgentResponse(),
		"error_log":                 d.GetErrorLog(),
	}
	if t := d.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime()
	}
	return r
}

func protoResultToRest(res *resultpb.ResultResponse) gin.H {
	details := make([]gin.H, 0, len(res.GetScoreDetails()))
	for _, d := range res.GetScoreDetails() {
		details = append(details, protoDetailToRest(d))
	}
	r := gin.H{
		"id":                 res.GetId(),
		"evaluation_id":      res.GetEvaluationId(),
		"agent_id":           res.GetAgentId(),
		"total_score":        res.GetTotalScore(),
		"max_possible_score": res.GetMaxPossibleScore(),
		"summary_json":       res.GetSummaryJson(),
		"score_details":      details,
	}
	if t := res.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime()
	}
	return r
}

func (h *ResultHandler) Get(c *gin.Context) {
	resp, err := h.client.GetResult(c.Request.Context(), &resultpb.GetResultRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoResultToRest(resp))
}

func (h *ResultHandler) GetByEvaluation(c *gin.Context) {
	resp, err := h.client.GetByEvaluation(c.Request.Context(), &resultpb.GetByEvaluationRequest{
		EvaluationId: c.Param("evalId"),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	results := make([]gin.H, 0, len(resp.GetResults()))
	for _, r := range resp.GetResults() {
		results = append(results, protoResultToRest(r))
	}
	c.JSON(http.StatusOK, gin.H{
		"results":             results,
		"overall_total_score": resp.GetOverallTotalScore(),
		"overall_max_score":   resp.GetOverallMaxScore(),
	})
}
