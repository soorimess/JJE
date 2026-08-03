package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	judgepb "github.com/soorimess/JJE/proto/judge"
)

type PanelHandler struct {
	client judgepb.JudgeServiceClient
}

func NewPanelHandler(client judgepb.JudgeServiceClient) *PanelHandler {
	return &PanelHandler{client: client}
}

type createPanelReq struct {
	Name         string   `json:"name" binding:"required"`
	FinalJudgeID string   `json:"final_judge_id" binding:"required"`
	JuryJudgeIDs []string `json:"jury_judge_ids" binding:"required,min=1"`
}

type updatePanelReq struct {
	Name         string   `json:"name" binding:"required"`
	FinalJudgeID string   `json:"final_judge_id" binding:"required"`
	JuryJudgeIDs []string `json:"jury_judge_ids" binding:"required,min=1"`
}

func (h *PanelHandler) Create(c *gin.Context) {
	var req createPanelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.client.CreatePanel(c.Request.Context(), &judgepb.CreatePanelRequest{
		UserId: getUserID(c), Name: req.Name, FinalJudgeId: req.FinalJudgeID, JuryJudgeIds: req.JuryJudgeIDs,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoPanelToRest(resp))
}

func (h *PanelHandler) Get(c *gin.Context) {
	resp, err := h.client.GetPanel(c.Request.Context(), &judgepb.GetPanelRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoPanelToRest(resp))
}

func (h *PanelHandler) List(c *gin.Context) {
	resp, err := h.client.ListPanels(c.Request.Context(), &judgepb.ListPanelsRequest{
		UserId: getUserID(c), Page: 1, Limit: 100,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	panels := make([]gin.H, 0, len(resp.GetPanels()))
	for _, p := range resp.GetPanels() {
		panels = append(panels, protoPanelToRest(p))
	}
	c.JSON(http.StatusOK, gin.H{"panels": panels, "total": resp.GetTotal()})
}

func (h *PanelHandler) Update(c *gin.Context) {
	var req updatePanelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.client.UpdatePanel(c.Request.Context(), &judgepb.UpdatePanelRequest{
		Id: c.Param("id"), UserId: getUserID(c), Name: req.Name,
		FinalJudgeId: req.FinalJudgeID, JuryJudgeIds: req.JuryJudgeIDs,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoPanelToRest(resp))
}

func (h *PanelHandler) Delete(c *gin.Context) {
	_, err := h.client.DeletePanel(c.Request.Context(), &judgepb.DeletePanelRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func protoPanelToRest(p *judgepb.PanelResponse) gin.H {
	juries := make([]gin.H, 0, len(p.GetJuryMembers()))
	for _, m := range p.GetJuryMembers() {
		juries = append(juries, gin.H{"judge_id": m.GetJudgeId(), "judge_name": m.GetJudgeName()})
	}
	r := gin.H{
		"id":               p.GetId(),
		"user_id":          p.GetUserId(),
		"name":             p.GetName(),
		"final_judge_id":   p.GetFinalJudgeId(),
		"final_judge_name": p.GetFinalJudgeName(),
		"jury_members":     juries,
	}
	if t := p.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime().Format(time.RFC3339)
	}
	if t := p.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime().Format(time.RFC3339)
	}
	return r
}
