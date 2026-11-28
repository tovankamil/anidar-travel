package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"anidar-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationRepository interface {
	Create(ctx context.Context, logEntry *domain.NotificationLog) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, sentAt *time.Time) error
	ListLogs(ctx context.Context, channel, eventType, status string, limit, offset int) ([]domain.NotificationLog, error)
}

type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository instantiates a new NotificationRepository
func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(ctx context.Context, logEntry *domain.NotificationLog) error {
	if logEntry.ID == uuid.Nil {
		logEntry.ID = uuid.New()
	}
	if len(logEntry.Payload) == 0 {
		logEntry.Payload = []byte("{}")
	}
	if err := r.db.WithContext(ctx).Create(logEntry).Error; err != nil {
		return fmt.Errorf("failed to create notification log: %w", err)
	}
	return nil
}

func (r *notificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string, sentAt *time.Time) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if sentAt != nil {
		updates["sent_at"] = sentAt
	}
	if err := r.db.WithContext(ctx).Model(&domain.NotificationLog{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update notification log status: %w", err)
	}
	return nil
}

func (r *notificationRepository) ListLogs(ctx context.Context, channel, eventType, status string, limit, offset int) ([]domain.NotificationLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	query := r.db.WithContext(ctx).Model(&domain.NotificationLog{})

	if c := strings.TrimSpace(channel); c != "" {
		query = query.Where("channel = ?", strings.ToLower(c))
	}
	if et := strings.TrimSpace(eventType); et != "" {
		query = query.Where("event_type = ?", et)
	}
	if st := strings.TrimSpace(status); st != "" {
		query = query.Where("status = ?", strings.ToLower(st))
	}

	var logs []domain.NotificationLog
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to list notification logs: %w", err)
	}
	return logs, nil
}
