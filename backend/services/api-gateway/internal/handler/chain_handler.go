package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	agentpb "github.com/soorimess/JJE/proto/agent"
)

type ChainHandler struct {
	client agentpb.AgentServiceClient
}

func NewChainHandler(client agentpb.AgentServiceClient) *ChainHandler {
	return &ChainHandler{client: client}
}

type createChainReq struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	AgentIDs    []string `json:"agent_ids" binding:"required,min=1"`
}

type updateChainReq struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	AgentIDs    []string `json:"agent_ids" binding:"required,min=1"`
}

func agentIDsToPB(ids []string) []*agentpb.ChainAgent {
	agents := make([]*agentpb.ChainAgent, len(ids))
	for i, id := range ids {
		agents[i] = &agentpb.ChainAgent{AgentId: id, Position: int32(i)}
	}
	return agents
}

func protoChainToRest(c *agentpb.ChainResponse) gin.H {
	agents := make([]gin.H, 0, len(c.GetAgents()))
	for _, a := range c.GetAgents() {
		agents = append(agents, gin.H{
			"agent_id":       a.GetAgentId(),
			"sequence_order": a.GetPosition(),
		})
	}
	r := gin.H{
		"id":          c.GetId(),
		"user_id":     c.GetUserId(),
		"name":        c.GetName(),
		"description": c.GetDescription(),
		"agents":      agents,
	}
	if t := c.GetCreatedAt(); t != nil {
		r["created_at"] = t.AsTime()
	}
	if t := c.GetUpdatedAt(); t != nil {
		r["updated_at"] = t.AsTime()
	}
	return r
}

func (h *ChainHandler) Create(c *gin.Context) {
	var req createChainReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pbAgents := agentIDsToPB(req.AgentIDs)
	resp, err := h.client.CreateChain(c.Request.Context(), &agentpb.CreateChainRequest{
		UserId: getUserID(c), Name: req.Name, Agents: pbAgents, Description: req.Description,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, protoChainToRest(resp))
}

func (h *ChainHandler) Get(c *gin.Context) {
	resp, err := h.client.GetChain(c.Request.Context(), &agentpb.GetChainRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoChainToRest(resp))
}

func (h *ChainHandler) List(c *gin.Context) {
	resp, err := h.client.ListChains(c.Request.Context(), &agentpb.ListChainsRequest{
		UserId: getUserID(c), Page: 1, Limit: 50,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	chains := make([]gin.H, 0, len(resp.GetChains()))
	for _, ch := range resp.GetChains() {
		chains = append(chains, protoChainToRest(ch))
	}
	c.JSON(http.StatusOK, gin.H{"chains": chains, "total": resp.GetTotal()})
}

func (h *ChainHandler) Update(c *gin.Context) {
	var req updateChainReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pbAgents := agentIDsToPB(req.AgentIDs)
	resp, err := h.client.UpdateChain(c.Request.Context(), &agentpb.UpdateChainRequest{
		Id: c.Param("id"), UserId: getUserID(c), Name: req.Name, Agents: pbAgents, Description: req.Description,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, protoChainToRest(resp))
}

func (h *ChainHandler) Delete(c *gin.Context) {
	resp, err := h.client.DeleteChain(c.Request.Context(), &agentpb.DeleteChainRequest{
		Id: c.Param("id"), UserId: getUserID(c),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
