package http

import (
	"errors"
	"net/http"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	agentService service.AgentService
}

// NewAdminHandler instantiates a new AdminHandler
func NewAdminHandler(agentService service.AgentService) *AdminHandler {
	return &AdminHandler{agentService: agentService}
}

// GetAllAgents retrieves all registered partners with rank and wallet data
// GET /api/v1/admin/agents (Protected - Roles: super_admin)
func (h *AdminHandler) GetAllAgents(c *gin.Context) {
	agents, err := h.agentService.GetAllAgents(c.Request.Context())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat daftar mitra", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat daftar seluruh mitra keagenan", agents)
}

// GetGenealogyTree retrieves the full multi-tier network hierarchy via Recursive CTE
// GET /api/v1/admin/genealogy/tree (Protected - Role: super_admin ONLY)
func (h *AdminHandler) GetGenealogyTree(c *gin.Context) {
	var rootID *uuid.UUID
	rootParam := c.Query("root_id")
	if rootParam != "" {
		parsed, err := uuid.Parse(rootParam)
		if err != nil {
			utils.JSONError(c, http.StatusBadRequest, "Format root_id tidak valid, gunakan UUID", err.Error())
			return
		}
		rootID = &parsed
	}

	tree, err := h.agentService.GetGenealogyTree(c.Request.Context(), rootID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses hierarki pohon jaringan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memuat hierarki pohon jaringan mitra keagenan", tree)
}

// UpdateAgentProfile updates a partner's profile, rank, bank account, and status
// PUT /api/v1/admin/agents/:id (Protected - Role: super_admin ONLY)
func (h *AdminHandler) UpdateAgentProfile(c *gin.Context) {
	agentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID mitra (UUID) tidak valid", err.Error())
		return
	}

	var req domain.AdminUpdateAgentProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter pembaruan profil mitra tidak valid", err.Error())
		return
	}

	updated, err := h.agentService.UpdateAgentProfile(c.Request.Context(), agentID, &req)
	if err != nil {
		if errors.Is(err, postgres.ErrDuplicateEmail) || errors.Is(err, postgres.ErrDuplicatePhone) || errors.Is(err, postgres.ErrDuplicateNIK) {
			utils.JSONError(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusBadRequest, "Gagal memperbarui profil mitra", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Profil mitra berhasil diperbarui", updated)
}
