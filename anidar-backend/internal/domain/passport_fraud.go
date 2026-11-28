package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type deviceMetadataKey struct{}

// DeviceMetadata holds device fingerprint and IP address extracted from HTTP requests
type DeviceMetadata struct {
	DeviceFingerprint string
	IPAddress         string
}

// WithDeviceMetadata attaches device fingerprint and IP address to context
func WithDeviceMetadata(ctx context.Context, deviceFingerprint, ipAddress string) context.Context {
	return context.WithValue(ctx, deviceMetadataKey{}, DeviceMetadata{
		DeviceFingerprint: deviceFingerprint,
		IPAddress:         ipAddress,
	})
}

// DeviceMetadataFromContext retrieves device fingerprint and IP address from context (nil-safe)
func DeviceMetadataFromContext(ctx context.Context) (string, string) {
	if ctx == nil {
		return "", ""
	}
	if meta, ok := ctx.Value(deviceMetadataKey{}).(DeviceMetadata); ok {
		return meta.DeviceFingerprint, meta.IPAddress
	}
	return "", ""
}

// JamaahPassport represents a parsed ICAO 9303 passport record in `jamaah_passports`
type JamaahPassport struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	PassportNumber  string    `gorm:"type:varchar(30);uniqueIndex;not null" json:"passport_number"`
	FullName        string    `gorm:"type:varchar(150)" json:"full_name"`
	Nationality     string    `gorm:"type:varchar(10)" json:"nationality"`
	IssuingCountry  string    `gorm:"type:varchar(10)" json:"issuing_country"`
	DateOfBirth     time.Time `gorm:"type:date" json:"date_of_birth"`
	Sex             string    `gorm:"type:varchar(5)" json:"sex"`
	ExpiryDate      time.Time `gorm:"type:date" json:"expiry_date"`
	MRZLine1        string    `gorm:"type:varchar(60)" json:"mrz_line1"`
	MRZLine2        string    `gorm:"type:varchar(60)" json:"mrz_line2"`
	CheckDigitValid bool      `gorm:"not null;default:false" json:"check_digit_valid"`
	IsUmrahEligible bool      `gorm:"not null;default:false" json:"is_umrah_eligible"`
	ConfidenceScore float64   `gorm:"type:numeric(5,2);not null;default:0.00" json:"confidence_score"`
	CreatedAt       time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (JamaahPassport) TableName() string {
	return "jamaah_passports"
}

// FraudLog represents an anti-fraud audit and device blocking record in `fraud_logs`
type FraudLog struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID            *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	DeviceFingerprint string     `gorm:"type:varchar(128);not null;index" json:"device_fingerprint"`
	IPAddress         string     `gorm:"type:varchar(64)" json:"ip_address"`
	NIK               string     `gorm:"type:varchar(30);index" json:"nik,omitempty"`
	EventType         string     `gorm:"type:varchar(50);not null" json:"event_type"`
	RiskScore         int        `gorm:"not null;default:0" json:"risk_score"`
	IsBlocked         bool       `gorm:"not null;default:false" json:"is_blocked"`
	Reason            string     `gorm:"type:text" json:"reason"`
	CreatedAt         time.Time  `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (FraudLog) TableName() string {
	return "fraud_logs"
}

// ParsePassportMRZRequest represents the payload for POST /api/v1/passports/parse-mrz
type ParsePassportMRZRequest struct {
	MRZText        string `json:"mrz_text" binding:"required"`
	RawImageBase64 string `json:"raw_image_base64"` // Optional raw passport image
}
