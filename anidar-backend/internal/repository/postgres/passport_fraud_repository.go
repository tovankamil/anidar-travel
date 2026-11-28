package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"anidar-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrFraudLogNotFound = errors.New("log fraud tidak ditemukan")
)

type PassportFraudRepository interface {
	UpsertPassport(ctx context.Context, passport *domain.JamaahPassport) error
	FindPassportsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.JamaahPassport, error)
	CreateFraudLog(ctx context.Context, logEntry *domain.FraudLog) error
	IsDeviceBlocked(ctx context.Context, deviceFingerprint string) (bool, error)
	CountDeviceRegistrations(ctx context.Context, deviceFingerprint string) (int64, error)
	ListFraudLogs(ctx context.Context, limit, offset int) ([]domain.FraudLog, error)
	UnblockDeviceByLogID(ctx context.Context, logID uuid.UUID) (*domain.FraudLog, error)
}

type passportFraudRepository struct {
	db *gorm.DB
}

// NewPassportFraudRepository instantiates a new PassportFraudRepository
func NewPassportFraudRepository(db *gorm.DB) PassportFraudRepository {
	return &passportFraudRepository{db: db}
}

func (r *passportFraudRepository) UpsertPassport(ctx context.Context, passport *domain.JamaahPassport) error {
	if passport.ID == uuid.Nil {
		passport.ID = uuid.New()
	}
	now := time.Now()
	if passport.CreatedAt.IsZero() {
		passport.CreatedAt = now
	}
	passport.UpdatedAt = now

	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "passport_number"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"user_id",
				"full_name",
				"nationality",
				"issuing_country",
				"date_of_birth",
				"sex",
				"expiry_date",
				"mrz_line1",
				"mrz_line2",
				"check_digit_valid",
				"is_umrah_eligible",
				"confidence_score",
				"updated_at",
			}),
		}).
		Create(passport).Error
	if err != nil {
		return fmt.Errorf("gagal menyimpan data paspor: %w", err)
	}
	return nil
}

func (r *passportFraudRepository) FindPassportsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.JamaahPassport, error) {
	var passports []domain.JamaahPassport
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&passports).Error; err != nil {
		return nil, fmt.Errorf("gagal memuat data paspor pengguna: %w", err)
	}
	return passports, nil
}

func (r *passportFraudRepository) CreateFraudLog(ctx context.Context, logEntry *domain.FraudLog) error {
	if logEntry.ID == uuid.Nil {
		logEntry.ID = uuid.New()
	}
	if logEntry.CreatedAt.IsZero() {
		logEntry.CreatedAt = time.Now()
	}
	if err := r.db.WithContext(ctx).Create(logEntry).Error; err != nil {
		return fmt.Errorf("gagal mencatat fraud log: %w", err)
	}
	return nil
}

func (r *passportFraudRepository) IsDeviceBlocked(ctx context.Context, deviceFingerprint string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.FraudLog{}).
		Where("device_fingerprint = ? AND is_blocked = ?", deviceFingerprint, true).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("gagal memeriksa status blokir perangkat: %w", err)
	}
	return count > 0, nil
}

func (r *passportFraudRepository) CountDeviceRegistrations(ctx context.Context, deviceFingerprint string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.FraudLog{}).
		Where(
			"device_fingerprint = ? AND event_type = ? AND created_at > COALESCE((SELECT MAX(created_at) FROM fraud_logs WHERE device_fingerprint = ? AND event_type = 'device_unblocked'), '1970-01-01'::timestamptz)",
			deviceFingerprint, "registration_attempt", deviceFingerprint,
		).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("gagal menghitung riwayat registrasi perangkat: %w", err)
	}
	return count, nil
}

func (r *passportFraudRepository) ListFraudLogs(ctx context.Context, limit, offset int) ([]domain.FraudLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var logs []domain.FraudLog
	if err := r.db.WithContext(ctx).
		Model(&domain.FraudLog{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("gagal memuat daftar fraud logs: %w", err)
	}
	return logs, nil
}

func (r *passportFraudRepository) UnblockDeviceByLogID(ctx context.Context, logID uuid.UUID) (*domain.FraudLog, error) {
	var target domain.FraudLog
	if err := r.db.WithContext(ctx).Where("id = ?", logID).First(&target).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFraudLogNotFound
		}
		return nil, fmt.Errorf("gagal mencari fraud log: %w", err)
	}

	if err := r.db.WithContext(ctx).
		Model(&domain.FraudLog{}).
		Where("device_fingerprint = ? AND is_blocked = ?", target.DeviceFingerprint, true).
		Update("is_blocked", false).Error; err != nil {
		return nil, fmt.Errorf("gagal membuka blokir perangkat: %w", err)
	}

	_ = r.CreateFraudLog(ctx, &domain.FraudLog{
		DeviceFingerprint: target.DeviceFingerprint,
		IPAddress:         target.IPAddress,
		NIK:               target.NIK,
		EventType:         "device_unblocked",
		RiskScore:         0,
		IsBlocked:         false,
		Reason:            fmt.Sprintf("Blokir perangkat dibuka oleh super_admin (log_id: %s)", logID.String()),
	})

	target.IsBlocked = false
	return &target, nil
}
