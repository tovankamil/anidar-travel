package domain

import (
	"time"

	"github.com/google/uuid"
)

// Shop Payment Method Constants
const (
	ShopPaymentWalletUjroh = "wallet_ujroh"
	ShopPaymentTransfer    = "transfer"
)

// Shop Payment Status Constants
const (
	ShopPaymentStatusPending = "pending"
	ShopPaymentStatusPaid    = "paid"
)

// Shop Shipping Status Constants
const (
	ShopShippingProcessing = "processing"
	ShopShippingShipped    = "shipped"
	ShopShippingDelivered  = "delivered"
	ShopShippingCancelled  = "cancelled"
)

// ShopProduct represents an Umrah equipment item in shop_products
type ShopProduct struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SKU         string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"sku"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Category    string    `gorm:"type:varchar(50);index;not null" json:"category"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"type:numeric(15,2);not null" json:"price"`
	Stock       int       `gorm:"default:0;not null" json:"stock"`
	ImageURL    string    `gorm:"type:varchar(255)" json:"image_url"`
	IsActive    bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`
}

func (ShopProduct) TableName() string {
	return "shop_products"
}

// ShopOrder represents a customer/agent equipment purchase order in shop_orders
type ShopOrder struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderNo         string          `gorm:"type:varchar(50);uniqueIndex;not null" json:"order_no"`
	UserID          uuid.UUID       `gorm:"type:uuid;index;not null" json:"user_id"`
	TotalAmount     float64         `gorm:"type:numeric(15,2);not null" json:"total_amount"`
	PaymentMethod   string          `gorm:"type:varchar(30);not null" json:"payment_method"`
	PaymentStatus   string          `gorm:"type:varchar(20);default:'pending';not null" json:"payment_status"`
	ShippingStatus  string          `gorm:"type:varchar(20);default:'processing';not null" json:"shipping_status"`
	ShippingAddress string          `gorm:"type:text;not null" json:"shipping_address"`
	CourierName     string          `gorm:"type:varchar(50)" json:"courier_name,omitempty"`
	TrackingNumber  string          `gorm:"type:varchar(100)" json:"tracking_number,omitempty"`
	CreatedAt       time.Time       `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	Items []ShopOrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	User  *User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (ShopOrder) TableName() string {
	return "shop_orders"
}

// ShopOrderItem represents a line item in shop_order_items
type ShopOrderItem struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID     uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
	ProductID   uuid.UUID `gorm:"type:uuid;index;not null" json:"product_id"`
	ProductName string    `gorm:"type:varchar(150);not null" json:"product_name"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	UnitPrice   float64   `gorm:"type:numeric(15,2);not null" json:"unit_price"`
	Subtotal    float64   `gorm:"type:numeric(15,2);not null" json:"subtotal"`
}

func (ShopOrderItem) TableName() string {
	return "shop_order_items"
}

// ShopOrderItemInput represents a single item requested in checkout
type ShopOrderItemInput struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,gt=0"`
}

// CreateShopOrderRequest represents the checkout payload
type CreateShopOrderRequest struct {
	Items           []ShopOrderItemInput `json:"items" binding:"required,min=1,dive"`
	PaymentMethod   string               `json:"payment_method" binding:"required"`
	ShippingAddress string               `json:"shipping_address" binding:"required"`
}

// UpdateShippingRequest represents logistics shipping update payload
type UpdateShippingRequest struct {
	ShippingStatus string `json:"shipping_status" binding:"required"`
	CourierName    string `json:"courier_name"`
	TrackingNumber string `json:"tracking_number"`
}
