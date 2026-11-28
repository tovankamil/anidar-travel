package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrEmptyShopItems          = errors.New("daftar item pesanan tidak boleh kosong")
	ErrEmptyShippingAddress    = errors.New("alamat pengiriman wajib diisi")
	ErrInvalidPaymentMethod    = errors.New("metode pembayaran tidak valid (gunakan wallet_ujroh atau transfer)")
	ErrInvalidItemQuantity     = errors.New("kuantitas item harus lebih dari 0")
	ErrProductInactive         = errors.New("produk saat ini tidak aktif")
	ErrInsufficientStock       = errors.New("stok produk tidak mencukupi")
	ErrInvalidShippingStatus   = errors.New("status pengiriman tidak valid (processing, shipped, delivered, cancelled)")
	ErrInsufficientWalletShop  = errors.New("saldo dompet ujroh tidak mencukupi untuk pembayaran pesanan")
)

type ShopService interface {
	ListProducts(ctx context.Context, category, search string) ([]domain.ShopProduct, error)
	CreateOrder(ctx context.Context, userID uuid.UUID, req *domain.CreateShopOrderRequest) (*domain.ShopOrder, error)
	GetMyOrders(ctx context.Context, userID uuid.UUID) ([]domain.ShopOrder, error)
	AdminListOrders(ctx context.Context, shippingStatus string) ([]domain.ShopOrder, error)
	AdminUpdateShipping(ctx context.Context, orderID uuid.UUID, req *domain.UpdateShippingRequest) (*domain.ShopOrder, error)
}

type shopService struct {
	shopRepo postgres.ShopRepository
	db       *gorm.DB
}

// NewShopService instantiates a new ShopService implementation
func NewShopService(shopRepo postgres.ShopRepository, db *gorm.DB) ShopService {
	return &shopService{
		shopRepo: shopRepo,
		db:       db,
	}
}

func (s *shopService) ListProducts(ctx context.Context, category, search string) ([]domain.ShopProduct, error) {
	return s.shopRepo.ListProducts(ctx, category, search)
}

func (s *shopService) CreateOrder(ctx context.Context, userID uuid.UUID, req *domain.CreateShopOrderRequest) (*domain.ShopOrder, error) {
	if req == nil || len(req.Items) == 0 {
		return nil, ErrEmptyShopItems
	}
	address := strings.TrimSpace(req.ShippingAddress)
	if address == "" {
		return nil, ErrEmptyShippingAddress
	}

	paymentMethod := strings.TrimSpace(strings.ToLower(req.PaymentMethod))
	if paymentMethod != domain.ShopPaymentWalletUjroh && paymentMethod != domain.ShopPaymentTransfer {
		return nil, ErrInvalidPaymentMethod
	}

	// Merge duplicate product IDs and validate quantities
	mergedQty := make(map[uuid.UUID]int, len(req.Items))
	for _, item := range req.Items {
		if item.ProductID == uuid.Nil {
			return nil, postgres.ErrProductNotFound
		}
		if item.Quantity <= 0 {
			return nil, ErrInvalidItemQuantity
		}
		mergedQty[item.ProductID] += item.Quantity
	}

	// Sort product IDs deterministically to prevent row-lock deadlocks
	sortedIDs := make([]uuid.UUID, 0, len(mergedQty))
	for pid := range mergedQty {
		sortedIDs = append(sortedIDs, pid)
	}
	sort.Slice(sortedIDs, func(i, j int) bool {
		return sortedIDs[i].String() < sortedIDs[j].String()
	})

	var createdOrder *domain.ShopOrder

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var totalAmount float64
		orderItems := make([]domain.ShopOrderItem, 0, len(sortedIDs))

		for _, pid := range sortedIDs {
			qty := mergedQty[pid]

			product, err := s.shopRepo.FindProductByIDForUpdate(ctx, tx, pid)
			if err != nil {
				return err
			}
			if !product.IsActive {
				return fmt.Errorf("%w: %s", ErrProductInactive, product.Name)
			}
			if product.Stock < qty {
				return fmt.Errorf("%w: %s (tersedia %d, diminta %d)", ErrInsufficientStock, product.Name, product.Stock, qty)
			}

			newStock := product.Stock - qty
			if err := s.shopRepo.UpdateProductStock(ctx, tx, product.ID, newStock); err != nil {
				return err
			}

			subtotal := product.Price * float64(qty)
			totalAmount += subtotal

			orderItems = append(orderItems, domain.ShopOrderItem{
				ProductID:   product.ID,
				ProductName: product.Name,
				Quantity:    qty,
				UnitPrice:   product.Price,
				Subtotal:    subtotal,
			})
		}

		paymentStatus := domain.ShopPaymentStatusPending
		if paymentMethod == domain.ShopPaymentWalletUjroh {
			var agent domain.Agent
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("user_id = ?", userID).
				First(&agent).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return postgres.ErrAgentNotFound
				}
				return fmt.Errorf("failed to lock agent wallet: %w", err)
			}

			if agent.WalletBalance < totalAmount {
				return fmt.Errorf("%w (saldo Rp %.2f, total Rp %.2f)", ErrInsufficientWalletShop, agent.WalletBalance, totalAmount)
			}

			newBalance := agent.WalletBalance - totalAmount
			if err := tx.Model(&domain.Agent{}).
				Where("id = ?", agent.ID).
				Updates(map[string]interface{}{
					"wallet_balance": newBalance,
					"updated_at":     time.Now(),
				}).Error; err != nil {
				return fmt.Errorf("failed to deduct wallet balance: %w", err)
			}

			paymentStatus = domain.ShopPaymentStatusPaid
		}

		now := time.Now()
		orderNo := fmt.Sprintf("SHP-%s-%s", now.Format("20060102"), strings.ToUpper(uuid.New().String()[:8]))

		order := &domain.ShopOrder{
			ID:              uuid.New(),
			OrderNo:         orderNo,
			UserID:          userID,
			TotalAmount:     totalAmount,
			PaymentMethod:   paymentMethod,
			PaymentStatus:   paymentStatus,
			ShippingStatus:  domain.ShopShippingProcessing,
			ShippingAddress: address,
			CreatedAt:       now,
			UpdatedAt:       now,
			Items:           orderItems,
		}

		if err := s.shopRepo.CreateOrder(ctx, tx, order); err != nil {
			return err
		}
		createdOrder = order
		return nil
	})

	if err != nil {
		return nil, err
	}
	return createdOrder, nil
}

func (s *shopService) GetMyOrders(ctx context.Context, userID uuid.UUID) ([]domain.ShopOrder, error) {
	return s.shopRepo.FindOrdersByUserID(ctx, userID)
}

func (s *shopService) AdminListOrders(ctx context.Context, shippingStatus string) ([]domain.ShopOrder, error) {
	return s.shopRepo.FindAllOrders(ctx, shippingStatus)
}

func (s *shopService) AdminUpdateShipping(ctx context.Context, orderID uuid.UUID, req *domain.UpdateShippingRequest) (*domain.ShopOrder, error) {
	if req == nil {
		return nil, ErrInvalidShippingStatus
	}
	status := strings.TrimSpace(strings.ToLower(req.ShippingStatus))
	switch status {
	case domain.ShopShippingProcessing, domain.ShopShippingShipped, domain.ShopShippingDelivered, domain.ShopShippingCancelled:
	default:
		return nil, ErrInvalidShippingStatus
	}

	return s.shopRepo.UpdateShipping(ctx, orderID, status, req.CourierName, req.TrackingNumber)
}
