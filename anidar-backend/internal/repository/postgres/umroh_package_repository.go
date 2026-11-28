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
	ErrUmrohPackageNotFound = errors.New("paket umroh tidak ditemukan")
	ErrUmrohBookingNotFound = errors.New("data booking umroh tidak ditemukan")
)

type UmrohPackageRepository interface {
	ListPackages(ctx context.Context, category string, includeInactive bool) ([]domain.UmrohPackage, error)
	FindPackageByID(ctx context.Context, id uuid.UUID) (*domain.UmrohPackage, error)
	FindPackageByIDForUpdate(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*domain.UmrohPackage, error)
	CreatePackage(ctx context.Context, pkg *domain.UmrohPackage) error
	UpdatePackage(ctx context.Context, pkg *domain.UmrohPackage) error
	UpdatePackageSeats(ctx context.Context, tx *gorm.DB, id uuid.UUID, availableSeats int) error
	CreateBooking(ctx context.Context, tx *gorm.DB, booking *domain.UmrohBooking) error
	FindBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.UmrohBooking, error)
	FindAllBookings(ctx context.Context, status string) ([]domain.UmrohBooking, error)
	FindBookingByID(ctx context.Context, id uuid.UUID) (*domain.UmrohBooking, error)
	UpdateBookingStatus(ctx context.Context, id uuid.UUID, status string, notes *string) (*domain.UmrohBooking, error)
}

type umrohPackageRepository struct {
	db *gorm.DB
}

// NewUmrohPackageRepository instantiates a new UmrohPackageRepository implementation
func NewUmrohPackageRepository(db *gorm.DB) UmrohPackageRepository {
	return &umrohPackageRepository{db: db}
}

func (r *umrohPackageRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *umrohPackageRepository) ListPackages(ctx context.Context, category string, includeInactive bool) ([]domain.UmrohPackage, error) {
	var packages []domain.UmrohPackage
	query := r.db.WithContext(ctx).Model(&domain.UmrohPackage{})

	if !includeInactive {
		query = query.Where("is_active = ?", true)
	}
	if cat := strings.TrimSpace(strings.ToUpper(category)); cat != "" {
		query = query.Where("category = ?", cat)
	}

	if err := query.Order("departure_date ASC NULLS LAST, price ASC").Find(&packages).Error; err != nil {
		return nil, fmt.Errorf("failed to list umroh packages: %w", err)
	}
	return packages, nil
}

func (r *umrohPackageRepository) FindPackageByID(ctx context.Context, id uuid.UUID) (*domain.UmrohPackage, error) {
	var pkg domain.UmrohPackage
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&pkg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUmrohPackageNotFound
		}
		return nil, fmt.Errorf("failed to find package: %w", err)
	}
	return &pkg, nil
}

func (r *umrohPackageRepository) FindPackageByIDForUpdate(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*domain.UmrohPackage, error) {
	var pkg domain.UmrohPackage
	err := r.getDB(tx).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&pkg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUmrohPackageNotFound
		}
		return nil, fmt.Errorf("failed to lock package for update: %w", err)
	}
	return &pkg, nil
}

func (r *umrohPackageRepository) CreatePackage(ctx context.Context, pkg *domain.UmrohPackage) error {
	if pkg.ID == uuid.Nil {
		pkg.ID = uuid.New()
	}
	if err := r.db.WithContext(ctx).Create(pkg).Error; err != nil {
		return fmt.Errorf("failed to create package: %w", err)
	}
	return nil
}

func (r *umrohPackageRepository) UpdatePackage(ctx context.Context, pkg *domain.UmrohPackage) error {
	pkg.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Save(pkg).Error; err != nil {
		return fmt.Errorf("failed to update package: %w", err)
	}
	return nil
}

func (r *umrohPackageRepository) UpdatePackageSeats(ctx context.Context, tx *gorm.DB, id uuid.UUID, availableSeats int) error {
	res := r.getDB(tx).WithContext(ctx).
		Model(&domain.UmrohPackage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"available_seats": availableSeats,
			"updated_at":      time.Now(),
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update available seats: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrUmrohPackageNotFound
	}
	return nil
}

func (r *umrohPackageRepository) CreateBooking(ctx context.Context, tx *gorm.DB, booking *domain.UmrohBooking) error {
	if booking.ID == uuid.Nil {
		booking.ID = uuid.New()
	}
	if err := r.getDB(tx).WithContext(ctx).Create(booking).Error; err != nil {
		return fmt.Errorf("failed to create umroh booking: %w", err)
	}
	return nil
}

func (r *umrohPackageRepository) FindBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.UmrohBooking, error) {
	var bookings []domain.UmrohBooking
	err := r.db.WithContext(ctx).
		Preload("Package").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error
	if err != nil {
		return nil, fmt.Errorf("failed to list user bookings: %w", err)
	}
	return bookings, nil
}

func (r *umrohPackageRepository) FindAllBookings(ctx context.Context, status string) ([]domain.UmrohBooking, error) {
	var bookings []domain.UmrohBooking
	query := r.db.WithContext(ctx).
		Preload("Package").
		Preload("User")

	if st := strings.TrimSpace(strings.ToLower(status)); st != "" {
		query = query.Where("status = ?", st)
	}

	if err := query.Order("created_at DESC").Find(&bookings).Error; err != nil {
		return nil, fmt.Errorf("failed to list all bookings: %w", err)
	}
	return bookings, nil
}

func (r *umrohPackageRepository) FindBookingByID(ctx context.Context, id uuid.UUID) (*domain.UmrohBooking, error) {
	var booking domain.UmrohBooking
	err := r.db.WithContext(ctx).
		Preload("Package").
		Preload("User").
		Where("id = ?", id).
		First(&booking).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUmrohBookingNotFound
		}
		return nil, fmt.Errorf("failed to find booking: %w", err)
	}
	return &booking, nil
}

func (r *umrohPackageRepository) UpdateBookingStatus(ctx context.Context, id uuid.UUID, status string, notes *string) (*domain.UmrohBooking, error) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	if notes != nil {
		updates["notes"] = *notes
	}

	res := r.db.WithContext(ctx).
		Model(&domain.UmrohBooking{}).
		Where("id = ?", id).
		Updates(updates)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update booking status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrUmrohBookingNotFound
	}
	return r.FindBookingByID(ctx, id)
}
