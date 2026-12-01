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

// GetDirectSponsors retrieves G1 partners directly sponsored by the authenticated agent
// GET /api/v1/agents/direct-sponsors (Protected - Roles: agent, super_admin)
func (h *AgentHandler) GetDirectSponsors(c *gin.Context) {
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

	items, err := h.agentService.GetDirectSponsors(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusNotFound, "Gagal memuat daftar sponsor langsung", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar mitra sponsor langsung", items)
}

// GetLeaderboard retrieves top sponsor, leg development, and generation rankings
// GET /api/v1/agents/leaderboard
func (h *AgentHandler) GetLeaderboard(c *gin.Context) {
	board, err := h.agentService.GetLeaderboard(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat leaderboard", err.Error())
		return
	}
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat leaderboard mitra", board)
}
