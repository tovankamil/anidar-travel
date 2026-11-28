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

type ShopHandler struct {
	shopService service.ShopService
}

// NewShopHandler instantiates a new ShopHandler
func NewShopHandler(shopService service.ShopService) *ShopHandler {
	return &ShopHandler{
		shopService: shopService,
	}
}

// ListProducts returns active Umrah equipment products with optional category/search filters
// GET /api/v1/shop/products (Protected JWT)
func (h *ShopHandler) ListProducts(c *gin.Context) {
	category := c.Query("category")
	search := c.Query("search")

	products, err := h.shopService.ListProducts(c.Request.Context(), category, search)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar produk perlengkapan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar produk perlengkapan berhasil diambil", products)
}

// CreateOrder creates an equipment purchase order with FOR UPDATE stock protection
// POST /api/v1/shop/orders (Protected JWT)
func (h *ShopHandler) CreateOrder(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req domain.CreateShopOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter pesanan toko tidak valid", err.Error())
		return
	}

	order, err := h.shopService.CreateOrder(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrProductNotFound),
			errors.Is(err, postgres.ErrAgentNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrEmptyShopItems),
			errors.Is(err, service.ErrEmptyShippingAddress),
			errors.Is(err, service.ErrInvalidPaymentMethod),
			errors.Is(err, service.ErrInvalidItemQuantity),
			errors.Is(err, service.ErrProductInactive),
			errors.Is(err, service.ErrInsufficientStock),
			errors.Is(err, service.ErrInsufficientWalletShop):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memproses pesanan perlengkapan", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, "Pesanan perlengkapan ibadah berhasil dibuat", order)
}

// GetMyOrders returns orders placed by the authenticated user
// GET /api/v1/shop/orders/my (Protected JWT)
func (h *ShopHandler) GetMyOrders(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	orders, err := h.shopService.GetMyOrders(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil riwayat pesanan", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Riwayat pesanan perlengkapan berhasil diambil", orders)
}

// AdminListOrders returns all shop orders for logistics/super_admin
// GET /api/v1/admin/shop/orders (Protected JWT + RBAC logistics, super_admin)
func (h *ShopHandler) AdminListOrders(c *gin.Context) {
	shippingStatus := c.Query("shipping_status")

	orders, err := h.shopService.AdminListOrders(c.Request.Context(), shippingStatus)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar pesanan toko", err.Error())
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Daftar pesanan toko berhasil diambil", orders)
}

// AdminUpdateShipping updates shipping status, courier name, and tracking number
// PATCH /api/v1/admin/shop/orders/:id/shipping (Protected JWT + RBAC logistics, super_admin)
func (h *ShopHandler) AdminUpdateShipping(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Format ID pesanan tidak valid", err.Error())
		return
	}

	var req domain.UpdateShippingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Parameter update pengiriman tidak valid", err.Error())
		return
	}

	order, err := h.shopService.AdminUpdateShipping(c.Request.Context(), orderID, &req)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrOrderNotFound):
			utils.JSONError(c, http.StatusNotFound, err.Error(), err.Error())
		case errors.Is(err, service.ErrInvalidShippingStatus):
			utils.JSONError(c, http.StatusBadRequest, err.Error(), err.Error())
		default:
			utils.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui status pengiriman", err.Error())
		}
		return
	}

	utils.JSONSuccess(c, http.StatusOK, "Status pengiriman pesanan berhasil diperbarui", order)
}
