package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Notification Channel Constants
const (
	NotificationChannelWhatsApp = "whatsapp"
	NotificationChannelEmail    = "email"
	NotificationChannelPush     = "push"
)

// Notification Status Constants
const (
	NotificationStatusPending = "pending"
	NotificationStatusSent    = "sent"
	NotificationStatusFailed  = "failed"
)

// Notification Event Type Constants
const (
	EventRegistrationWelcome   = "auth.welcome"
	EventPaymentInvoiceCreated = "payment.invoice_created"
	EventPaymentSettled        = "payment.settled"
	EventUjrohCredited         = "commission.ujroh_credited"
	EventDisbursementSuccess   = "disbursement.success"
	EventDisbursementFailed    = "disbursement.failed"
)

// NotificationLog maps the notification_logs table for dual-channel audit trails
type NotificationLog struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Recipient string          `gorm:"type:varchar(150);not null" json:"recipient"`
	Channel   string          `gorm:"type:varchar(20);not null" json:"channel"`
	EventType string          `gorm:"type:varchar(50);not null" json:"event_type"`
	Payload   json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
	Status    string          `gorm:"type:varchar(20);not null;default:'sent'" json:"status"`
	SentAt    *time.Time      `json:"sent_at,omitempty"`
	CreatedAt time.Time       `gorm:"default:CURRENT_TIMESTAMP;not null" json:"created_at"`
}

func (NotificationLog) TableName() string {
	return "notification_logs"
}

// NotificationJob represents an asynchronous dispatch task in the worker pool queue
type NotificationJob struct {
	Channel       string                 `json:"channel"`
	Recipient     string                 `json:"recipient"`
	RecipientName string                 `json:"recipient_name,omitempty"`
	EventType     string                 `json:"event_type"`
	Subject       string                 `json:"subject,omitempty"`
	Message       string                 `json:"message,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// SendTestNotificationRequest represents admin payload to trigger a test notification
type SendTestNotificationRequest struct {
	Channel       string `json:"channel" binding:"required,oneof=whatsapp email"`
	Recipient     string `json:"recipient" binding:"required"`
	RecipientName string `json:"recipient_name"`
	EventType     string `json:"event_type"`
	Message       string `json:"message"`
}

// NotificationLogResponse represents formatted notification audit log response
type NotificationLogResponse struct {
	ID        uuid.UUID       `json:"id"`
	Recipient string          `json:"recipient"`
	Channel   string          `json:"channel"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"`
	SentAt    *time.Time      `json:"sent_at,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}
