package http

import (
	"net/http"

	"anidar-backend/internal/middleware"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AgentHandler struct {
	agentService service.AgentService
}

// NewAgentHandler instantiates a new AgentHandler
func NewAgentHandler(agentService service.AgentService) *AgentHandler {
	return &AgentHandler{agentService: agentService}
}

// GetDashboard retrieves dashboard metrics according to the Blind Tree Policy
// GET /api/v1/agents/dashboard (Protected - Roles: agent, super_admin)
func (h *AgentHandler) GetDashboard(c *gin.Context) {
	userIDVal, exists := c.Get(middleware.CtxUserID)
	if !exists {
		utils.JSONUnauthorized(c, "Sesi tidak teridentifikasi")
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		utils.JSONUnauthorized(c, "Format identitas sesi tidak valid")
		return
	}

	dashboard, err := h.agentService.GetDashboard(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusNotFound, "Data dashboard mitra tidak ditemukan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat ringkasan dashboard mitra", dashboard)
}
