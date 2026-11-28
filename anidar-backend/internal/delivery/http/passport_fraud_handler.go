package http

import (
	"errors"
	"net/http"
	"strconv"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/ocr"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PassportFraudHandler struct {
	service service.PassportFraudService
}

// NewPassportFraudHandler instantiates a new PassportFraudHandler
func NewPassportFraudHandler(svc service.PassportFraudService) *PassportFraudHandler {
	return &PassportFraudHandler{service: svc}
}

// ParseMRZ parses an ICAO 9303 TD3 passport MRZ and saves/upserts the result for the authenticated user
// POST /api/v1/passports/parse-mrz (Protected JWT)
func (h *PassportFraudHandler) ParseMRZ(c *gin.Context) {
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

	var req domain.ParsePassportMRZRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format permintaan MRZ paspor tidak valid", err.Error())
		return
	}

	passport, err := h.service.ParseAndSavePassport(c.Request.Context(), userID, req.MRZText, req.RawImageBase64)
	if err != nil {
		if errors.Is(err, ocr.ErrInvalidMRZFormat) || errors.Is(err, ocr.ErrInvalidMRZType) || errors.Is(err, ocr.ErrInvalidMRZDate) {
			utils.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses OCR paspor", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Berhasil memindai dan menyimpan data paspor ICAO 9303", passport)
}

// GetMyPassports returns all passport records owned by the authenticated user
// GET /api/v1/passports/my (Protected JWT)
func (h *PassportFraudHandler) GetMyPassports(c *gin.Context) {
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

	passports, err := h.service.GetMyPassports(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat data paspor", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Data paspor berhasil dimuat", gin.H{
		"items": passports,
		"count": len(passports),
	})
}

// ListFraudLogs returns fraud audit logs for super_admin
// GET /api/v1/admin/fraud-logs (Protected JWT + RBAC super_admin)
func (h *PassportFraudHandler) ListFraudLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	logs, err := h.service.ListFraudLogs(c.Request.Context(), limit, offset)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal memuat log fraud", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Log fraud berhasil dimuat", gin.H{
		"items":  logs,
		"limit":  limit,
		"offset": offset,
		"count":  len(logs),
	})
}

// UnblockDevice unblocks a device fingerprint referenced by a fraud log ID
// POST /api/v1/admin/fraud-logs/:id/unblock (Protected JWT + RBAC super_admin)
func (h *PassportFraudHandler) UnblockDevice(c *gin.Context) {
	idParam := c.Param("id")
	logID, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID fraud log tidak valid", err.Error())
		return
	}

	updated, err := h.service.UnblockDevice(c.Request.Context(), logID)
	if err != nil {
		if errors.Is(err, postgres.ErrFraudLogNotFound) {
			utils.JSONError(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "Gagal membuka blokir perangkat", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Blokir perangkat berhasil dibuka", updated)
}
