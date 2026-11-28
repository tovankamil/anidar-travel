package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"anidar-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrProductNotFound = errors.New("produk perlengkapan tidak ditemukan")
	ErrOrderNotFound   = errors.New("pesanan toko tidak ditemukan")
)

type ShopRepository interface {
	ListProducts(ctx context.Context, category, search string) ([]domain.ShopProduct, error)
	FindProductByIDForUpdate(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*domain.ShopProduct, error)
	UpdateProductStock(ctx context.Context, tx *gorm.DB, id uuid.UUID, newStock int) error
	CreateOrder(ctx context.Context, tx *gorm.DB, order *domain.ShopOrder) error
	FindOrdersByUserID(ctx context.Context, userID uuid.UUID) ([]domain.ShopOrder, error)
	FindAllOrders(ctx context.Context, shippingStatus string) ([]domain.ShopOrder, error)
	FindOrderByID(ctx context.Context, id uuid.UUID) (*domain.ShopOrder, error)
	UpdateShipping(ctx context.Context, orderID uuid.UUID, status, courier, tracking string) (*domain.ShopOrder, error)
}

type shopRepository struct {
	db *gorm.DB
}

// NewShopRepository instantiates a new ShopRepository implementation
func NewShopRepository(db *gorm.DB) ShopRepository {
	return &shopRepository{db: db}
}

func (r *shopRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *shopRepository) ListProducts(ctx context.Context, category, search string) ([]domain.ShopProduct, error) {
	var products []domain.ShopProduct
	query := r.db.WithContext(ctx).Where("is_active = ?", true)

	if cat := strings.TrimSpace(category); cat != "" {
		query = query.Where("category = ?", cat)
	}
	if q := strings.TrimSpace(search); q != "" {
		likePattern := "%" + q + "%"
		query = query.Where("(name ILIKE ? OR description ILIKE ? OR sku ILIKE ?)", likePattern, likePattern, likePattern)
	}

	if err := query.Order("created_at ASC, name ASC").Find(&products).Error; err != nil {
		return nil, fmt.Errorf("failed to list shop products: %w", err)
	}
	return products, nil
}

func (r *shopRepository) FindProductByIDForUpdate(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*domain.ShopProduct, error) {
	var product domain.ShopProduct
	err := r.getDB(tx).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to lock product for update: %w", err)
	}
	return &product, nil
}

func (r *shopRepository) UpdateProductStock(ctx context.Context, tx *gorm.DB, id uuid.UUID, newStock int) error {
	res := r.getDB(tx).WithContext(ctx).
		Model(&domain.ShopProduct{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"stock":      newStock,
			"updated_at": time.Now(),
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update product stock: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrProductNotFound
	}
	return nil
}

func (r *shopRepository) CreateOrder(ctx context.Context, tx *gorm.DB, order *domain.ShopOrder) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	for i := range order.Items {
		if order.Items[i].ID == uuid.Nil {
			order.Items[i].ID = uuid.New()
		}
		order.Items[i].OrderID = order.ID
	}

	if err := r.getDB(tx).WithContext(ctx).Create(order).Error; err != nil {
		return fmt.Errorf("failed to create shop order: %w", err)
	}
	return nil
}

func (r *shopRepository) FindOrdersByUserID(ctx context.Context, userID uuid.UUID) ([]domain.ShopOrder, error) {
	var orders []domain.ShopOrder
	err := r.db.WithContext(ctx).
		Preload("Items").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user shop orders: %w", err)
	}
	return orders, nil
}

func (r *shopRepository) FindAllOrders(ctx context.Context, shippingStatus string) ([]domain.ShopOrder, error) {
	var orders []domain.ShopOrder
	query := r.db.WithContext(ctx).Preload("Items").Preload("User")
	if status := strings.TrimSpace(shippingStatus); status != "" {
		query = query.Where("shipping_status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch all shop orders: %w", err)
	}
	return orders, nil
}

func (r *shopRepository) FindOrderByID(ctx context.Context, id uuid.UUID) (*domain.ShopOrder, error) {
	var order domain.ShopOrder
	err := r.db.WithContext(ctx).
		Preload("Items").
		Where("id = ?", id).
		First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to find shop order: %w", err)
	}
	return &order, nil
}

func (r *shopRepository) UpdateShipping(ctx context.Context, orderID uuid.UUID, status, courier, tracking string) (*domain.ShopOrder, error) {
	updates := map[string]interface{}{
		"shipping_status": status,
		"updated_at":      time.Now(),
	}
	if strings.TrimSpace(courier) != "" {
		updates["courier_name"] = strings.TrimSpace(courier)
	}
	if strings.TrimSpace(tracking) != "" {
		updates["tracking_number"] = strings.TrimSpace(tracking)
	}

	res := r.db.WithContext(ctx).
		Model(&domain.ShopOrder{}).
		Where("id = ?", orderID).
		Updates(updates)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update shop order shipping: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrOrderNotFound
	}

	return r.FindOrderByID(ctx, orderID)
}
