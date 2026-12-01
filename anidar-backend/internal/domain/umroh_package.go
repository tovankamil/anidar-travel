package domain

import (
	"time"

	"github.com/google/uuid"
)

// Umroh Booking Status Constants
const (
	BookingStatusPendingDP  = "pending_dp"
	BookingStatusDPPaid     = "dp_paid"
	BookingStatusPaidInFull = "paid_in_full"
	BookingStatusDeparted   = "departed"
	BookingStatusCancelled  = "cancelled"
)

// UmrohPackage represents a travel or agency package in PostgreSQL packages table
type UmrohPackage struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code            string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name            string     `gorm:"type:varchar(150);not null" json:"name"`
	Category        string     `gorm:"type:varchar(30);not null" json:"category"`
	Price           float64    `gorm:"type:numeric(15,2);not null" json:"price"`
	InitialSavings  float64    `gorm:"type:numeric(15,2);default:0.00;not null" json:"initial_savings"`
	BaseMerchandise float64    `gorm:"type:numeric(15,2);default:0.00;not null" json:"base_merchandise"`
	RewardPool      float64    `gorm:"type:numeric(15,2);default:0.00;not null" json:"reward_pool"`
	IsActive        bool       `gorm:"default:true;not null" json:"is_active"`
	DepartureDate   *time.Time `gorm:"type:date" json:"departure_date,omitempty"`
	DurationDays    int        `gorm:"default:9;not null" json:"duration_days"`
	HotelMakkah     string     `gorm:"type:varchar(150);default:''" json:"hotel_makkah"`
	HotelMadinah    string     `gorm:"type:varchar(150);default:''" json:"hotel_madinah"`
	Airline         string     `gorm:"type:varchar(100);default:''" json:"airline"`
	Quota           int        `gorm:"default:45;not null" json:"quota"`
	AvailableSeats  int        `gorm:"default:45;not null" json:"available_seats"`
	Description     string     `gorm:"type:text;default:''" json:"description"`
	ImageURL        string     `gorm:"type:varchar(255);default:''" json:"image_url"`
	CreatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`
}

func (UmrohPackage) TableName() string {
	return "packages"
}

// UmrohBooking represents a jamaah package reservation in umroh_bookings table
type UmrohBooking struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BookingNo       string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"booking_no"`
	UserID          uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	PackageID       uuid.UUID  `gorm:"type:uuid;index;not null" json:"package_id"`
	AgentID         *uuid.UUID `gorm:"type:uuid" json:"agent_id,omitempty"`
	PaxCount        int        `gorm:"not null" json:"pax_count"`
	TotalPrice      float64    `gorm:"type:numeric(15,2);not null" json:"total_price"`
	SavingsUsed     float64    `gorm:"type:numeric(15,2);default:0;not null" json:"savings_used"`
	WalletUsed      float64    `gorm:"type:numeric(15,2);default:0;not null" json:"wallet_used"`
	RemainingAmount float64    `gorm:"type:numeric(15,2);default:0;not null" json:"remaining_amount"`
	PaymentMethod   string     `gorm:"type:varchar(30);default:'transfer';not null" json:"payment_method"`
	Status          string     `gorm:"type:varchar(20);default:'pending_dp';not null" json:"status"`
	Notes           string     `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP;not null" json:"updated_at"`

	// Associations
	User    *User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Package *UmrohPackage `gorm:"foreignKey:PackageID" json:"package,omitempty"`
	Agent   *Agent        `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
}

func (UmrohBooking) TableName() string {
	return "umroh_bookings"
}

// CreateUmrohBookingRequest represents payload to book an Umroh package
type CreateUmrohBookingRequest struct {
	PackageID      uuid.UUID  `json:"package_id" binding:"required"`
	PaxCount       int        `json:"pax_count" binding:"required,gt=0"`
	UseSavings     bool       `json:"use_savings"`
	UseWallet      bool       `json:"use_wallet"`
	PaymentMethod  string     `json:"payment_method"`
	Notes          string     `json:"notes"`
	TargetUserID   *uuid.UUID `json:"target_user_id,omitempty"`
	TargetUsername string     `json:"target_username,omitempty"`
}

// AdminSavePackageRequest represents payload for super_admin to create or update a package
type AdminSavePackageRequest struct {
	Code            string  `json:"code" binding:"required"`
	Name            string  `json:"name" binding:"required"`
	Category        string  `json:"category" binding:"required"`
	Price           float64 `json:"price" binding:"required,gte=0"`
	InitialSavings  float64 `json:"initial_savings"`
	BaseMerchandise float64 `json:"base_merchandise"`
	RewardPool      float64 `json:"reward_pool"`
	IsActive        *bool   `json:"is_active"`
	DepartureDate   string  `json:"departure_date"`
	DurationDays    int     `json:"duration_days"`
	HotelMakkah     string  `json:"hotel_makkah"`
	HotelMadinah    string  `json:"hotel_madinah"`
	Airline         string  `json:"airline"`
	Quota           int     `json:"quota"`
	AvailableSeats  *int    `json:"available_seats"`
	Description     string  `json:"description"`
	ImageURL        string  `json:"image_url"`
}

// AdminUpdateBookingStatusRequest represents payload for admin/finance to update booking status
type AdminUpdateBookingStatusRequest struct {
	Status string `json:"status" binding:"required"`
	Notes  string `json:"notes"`
}

// ManualInvoiceRequest represents optional payload to issue or lookup a manual transfer invoice for a booking
type ManualInvoiceRequest struct {
	Amount float64 `json:"amount"`
}

// ManualInvoiceResponse represents the manual transfer invoice lookup/creation result
type ManualInvoiceResponse struct {
	AlreadyExists bool    `json:"already_exists"`
	Message       string  `json:"message"`
	InvoiceNo     string  `json:"invoice_no"`
	Amount        float64 `json:"amount"`
	BookingNo     string  `json:"booking_no"`
	PackageName   string  `json:"package_name"`
	BankAccount   string  `json:"bank_account"`
}
