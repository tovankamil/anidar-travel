package http

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UmrohPackageHandler struct {
	packageService service.UmrohPackageService
}

// NewUmrohPackageHandler instantiates a new UmrohPackageHandler
func NewUmrohPackageHandler(packageService service.UmrohPackageService) *UmrohPackageHandler {
	return &UmrohPackageHandler{
		packageService: packageService,
	}
}

// ListPackages returns Umroh & agency packages with optional category and include_inactive filters
// GET /api/v1/packages (Protected JWT)
func (h *UmrohPackageHandler) ListPackages(c *gin.Context) {
	category := c.Query("category")
	includeInactive, _ := strconv.ParseBool(c.Query("include_inactive"))

	packages, err := h.packageService.ListPackages(c.Request.Context(), category, includeInactive)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar paket umroh", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar paket umroh berhasil diambil", packages)
}

// CreateBooking creates an ACID Umroh package booking with optional savings & wallet deduction
// POST /api/v1/packages/book (Protected JWT)
func (h *UmrohPackageHandler) CreateBooking(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req domain.CreateUmrohBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter booking paket tidak valid", err.Error())
		return
	}

	if req.TargetUserID != nil || strings.TrimSpace(req.TargetUsername) != "" {
		roleVal, _ := c.Get("role")
		roleStr, _ := roleVal.(string)
		if roleStr != "super_admin" && roleStr != "finance" {
			utils.JSONError(c, http.StatusForbidden, "Hanya Admin/Finance yang dapat membuat booking atas nama user lain", "forbidden")
			return
		}
	}

	booking, err := h.packageService.CreateBooking(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrUmrohPackageNotFound),
			errors.Is(err, service.ErrTargetUserNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrInvalidPaxCount),
			errors.Is(err, service.ErrPackageInactive),
			errors.Is(err, service.ErrInsufficientSeats):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses booking paket umroh", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Booking paket umroh berhasil dibuat", booking)
}

// GetMyBookings returns Umroh bookings belonging to the authenticated user
// GET /api/v1/packages/bookings/my (Protected JWT)
func (h *UmrohPackageHandler) GetMyBookings(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	bookings, err := h.packageService.GetMyBookings(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil riwayat booking umroh", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Riwayat booking umroh berhasil diambil", bookings)
}

// CreateOrGetManualInvoice looks up or creates a manual transfer invoice for an Umrah booking
// POST /api/v1/packages/bookings/:id/manual-invoice (Protected JWT)
func (h *UmrohPackageHandler) CreateOrGetManualInvoice(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID booking tidak valid", err.Error())
		return
	}

	var req domain.ManualInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		utils.JSONError(c, http.StatusBadRequest, "Parameter invoice manual tidak valid", err.Error())
		return
	}

	res, err := h.packageService.CreateOrGetManualInvoice(c.Request.Context(), userID, bookingID, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrUmrohBookingNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrBookingAccessDenied):
			utils.JSONError(c, http.StatusForbidden, err.Error(), err.Error())
		case errors.Is(err, service.ErrInvalidInvoiceAmount):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses invoice transfer manual", err.Error())
		}
		return
	}

	statusCode := http.StatusCreated
	if res.AlreadyExists {
		statusCode = http.StatusOK
	}
	utils.JSONSuccess(c, statusCode, res.Message, res)
}

// AdminCreatePackage creates a new Umroh/agency package
// POST /api/v1/admin/packages (Protected JWT + RBAC super_admin)
func (h *UmrohPackageHandler) AdminCreatePackage(c *gin.Context) {
	var req domain.AdminSavePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter paket tidak valid", err.Error())
		return
	}

	pkg, err := h.packageService.AdminCreatePackage(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPackageCategory),
			errors.Is(err, service.ErrInvalidDepartureDate):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal membuat paket umroh", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Paket umroh berhasil dibuat", pkg)
}

// AdminUpdatePackage updates an existing Umroh/agency package
// PUT /api/v1/admin/packages/:id (Protected JWT + RBAC super_admin)
func (h *UmrohPackageHandler) AdminUpdatePackage(c *gin.Context) {
	pkgID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID paket tidak valid", err.Error())
		return
	}

	var req domain.AdminSavePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter pembaruan paket tidak valid", err.Error())
		return
	}

	pkg, err := h.packageService.AdminUpdatePackage(c.Request.Context(), pkgID, &req)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrUmrohPackageNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrInvalidPackageCategory),
			errors.Is(err, service.ErrInvalidDepartureDate):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui paket umroh", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Paket umroh berhasil diperbarui", pkg)
}

// AdminListBookings returns all Umroh bookings for finance & super_admin
// GET /api/v1/admin/packages/bookings (Protected JWT + RBAC super_admin, finance)
func (h *UmrohPackageHandler) AdminListBookings(c *gin.Context) {
	status := c.Query("status")

	bookings, err := h.packageService.AdminListBookings(c.Request.Context(), status)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar booking umroh", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar booking umroh berhasil diambil", bookings)
}

// AdminUpdateBookingStatus updates the status of an Umroh booking
// PATCH /api/v1/admin/packages/bookings/:id/status (Protected JWT + RBAC super_admin, finance)
func (h *UmrohPackageHandler) AdminUpdateBookingStatus(c *gin.Context) {
	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID booking tidak valid", err.Error())
		return
	}

	var req domain.AdminUpdateBookingStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter status booking tidak valid", err.Error())
		return
	}

	booking, err := h.packageService.AdminUpdateBookingStatus(c.Request.Context(), bookingID, &req)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrUmrohBookingNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrInvalidBookingStatus):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status booking umroh", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Status booking umroh berhasil diperbarui", booking)
}
