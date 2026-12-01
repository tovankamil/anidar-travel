package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidPaxCount       = errors.New("jumlah jamaah (pax_count) harus lebih dari 0")
	ErrPackageInactive       = errors.New("paket umroh saat ini tidak aktif")
	ErrInsufficientSeats     = errors.New("sisa kursi paket tidak mencukupi")
	ErrInvalidPackageCategory = errors.New("kategori paket tidak valid (gunakan KEAGENAN, REGULER, atau VIP)")
	ErrInvalidBookingStatus   = errors.New("status booking tidak valid (pending_dp, dp_paid, paid_in_full, departed, cancelled)")
	ErrInvalidDepartureDate   = errors.New("format tanggal keberangkatan tidak valid (gunakan YYYY-MM-DD)")
	ErrTargetUserNotFound     = errors.New("akun user / mitra tujuan tidak ditemukan")
	ErrBookingAccessDenied    = errors.New("anda tidak memiliki akses ke booking ini")
	ErrInvalidInvoiceAmount   = errors.New("nominal tagihan tidak valid atau booking sudah lunas")
)

const defaultManualBankAccount = "BSI 700-8899-100 a.n. PT Anidar Berkah Mandiri"

type UmrohPackageService interface {
	ListPackages(ctx context.Context, category string, includeInactive bool) ([]domain.UmrohPackage, error)
	CreateBooking(ctx context.Context, userID uuid.UUID, req *domain.CreateUmrohBookingRequest) (*domain.UmrohBooking, error)
	GetMyBookings(ctx context.Context, userID uuid.UUID) ([]domain.UmrohBooking, error)
	CreateOrGetManualInvoice(ctx context.Context, userID, bookingID uuid.UUID, requestedAmount float64) (*domain.ManualInvoiceResponse, error)
	AdminCreatePackage(ctx context.Context, req *domain.AdminSavePackageRequest) (*domain.UmrohPackage, error)
	AdminUpdatePackage(ctx context.Context, id uuid.UUID, req *domain.AdminSavePackageRequest) (*domain.UmrohPackage, error)
	AdminListBookings(ctx context.Context, status string) ([]domain.UmrohBooking, error)
	AdminUpdateBookingStatus(ctx context.Context, id uuid.UUID, req *domain.AdminUpdateBookingStatusRequest) (*domain.UmrohBooking, error)
}

type umrohPackageService struct {
	repo postgres.UmrohPackageRepository
	db   *gorm.DB
}

// NewUmrohPackageService instantiates a new UmrohPackageService implementation
func NewUmrohPackageService(repo postgres.UmrohPackageRepository, db *gorm.DB) UmrohPackageService {
	return &umrohPackageService{
		repo: repo,
		db:   db,
	}
}

func (s *umrohPackageService) ListPackages(ctx context.Context, category string, includeInactive bool) ([]domain.UmrohPackage, error) {
	return s.repo.ListPackages(ctx, category, includeInactive)
}

func (s *umrohPackageService) CreateBooking(ctx context.Context, userID uuid.UUID, req *domain.CreateUmrohBookingRequest) (*domain.UmrohBooking, error) {
	if req == nil || req.PackageID == uuid.Nil {
		return nil, postgres.ErrUmrohPackageNotFound
	}
	if req.PaxCount <= 0 {
		return nil, ErrInvalidPaxCount
	}

	paymentMethod := strings.TrimSpace(strings.ToLower(req.PaymentMethod))
	if paymentMethod == "" {
		paymentMethod = "transfer"
	}

	var createdBooking *domain.UmrohBooking

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		bookingUserID := userID
		if req.TargetUserID != nil && *req.TargetUserID != uuid.Nil {
			var targetUser domain.User
			if err := tx.WithContext(ctx).Where("id = ?", *req.TargetUserID).First(&targetUser).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrTargetUserNotFound
				}
				return fmt.Errorf("failed to find target user: %w", err)
			}
			bookingUserID = targetUser.ID
		} else if targetName := strings.TrimSpace(req.TargetUsername); targetName != "" {
			var targetUser domain.User
			err := tx.WithContext(ctx).
				Where("LOWER(email) = LOWER(?) OR LOWER(name) = LOWER(?)", targetName, targetName).
				First(&targetUser).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					var targetAgent domain.Agent
					agentLookupErr := tx.WithContext(ctx).
						Where("LOWER(referral_code) = LOWER(?)", targetName).
						First(&targetAgent).Error
					if agentLookupErr != nil {
						return ErrTargetUserNotFound
					}
					bookingUserID = targetAgent.UserID
				} else {
					return fmt.Errorf("failed to lookup target username: %w", err)
				}
			} else {
				bookingUserID = targetUser.ID
			}
		}

		// 1. Lock package row FOR UPDATE to prevent race conditions on available_seats
		pkg, err := s.repo.FindPackageByIDForUpdate(ctx, tx, req.PackageID)
		if err != nil {
			return err
		}
		if !pkg.IsActive {
			return fmt.Errorf("%w: %s", ErrPackageInactive, pkg.Name)
		}
		if pkg.AvailableSeats < req.PaxCount {
			return fmt.Errorf("%w: %s (tersedia %d, diminta %d)", ErrInsufficientSeats, pkg.Name, pkg.AvailableSeats, req.PaxCount)
		}

		// 2. Deduct available seats
		newSeats := pkg.AvailableSeats - req.PaxCount
		if err := s.repo.UpdatePackageSeats(ctx, tx, pkg.ID, newSeats); err != nil {
			return err
		}

		// 3. Calculate total price
		totalPrice := roundCurrency(pkg.Price * float64(req.PaxCount))
		remaining := totalPrice

		var savingsUsed float64
		var walletUsed float64
		var agentID *uuid.UUID

		// 4. Optional deduction from Savings Account (FOR UPDATE)
		if req.UseSavings && remaining > 0 {
			var savings domain.SavingsAccount
			err := tx.WithContext(ctx).
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("user_id = ?", bookingUserID).
				First(&savings).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("failed to lock savings account: %w", err)
			}
			if err == nil && savings.Balance > 0 {
				savingsUsed = math.Min(savings.Balance, remaining)
				savingsUsed = roundCurrency(savingsUsed)
				newSavingsBalance := roundCurrency(savings.Balance - savingsUsed)

				if updateErr := tx.WithContext(ctx).
					Model(&domain.SavingsAccount{}).
					Where("id = ?", savings.ID).
					Updates(map[string]interface{}{
						"balance":    newSavingsBalance,
						"updated_at": time.Now(),
					}).Error; updateErr != nil {
					return fmt.Errorf("failed to deduct savings balance: %w", updateErr)
				}
				remaining = roundCurrency(remaining - savingsUsed)
			}
		}

		// 5. Optional deduction from Agent Wallet (FOR UPDATE)
		var agent domain.Agent
		agentQuery := tx.WithContext(ctx)
		if req.UseWallet {
			agentQuery = agentQuery.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		agentErr := agentQuery.Where("user_id = ?", bookingUserID).First(&agent).Error
		if agentErr != nil && !errors.Is(agentErr, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to query agent profile: %w", agentErr)
		}
		if agentErr == nil {
			agentID = &agent.ID
			if req.UseWallet && remaining > 0 && agent.WalletBalance > 0 {
				walletUsed = math.Min(agent.WalletBalance, remaining)
				walletUsed = roundCurrency(walletUsed)
				newWalletBalance := roundCurrency(agent.WalletBalance - walletUsed)

				if updateErr := tx.WithContext(ctx).
					Model(&domain.Agent{}).
					Where("id = ?", agent.ID).
					Updates(map[string]interface{}{
						"wallet_balance": newWalletBalance,
						"updated_at":     time.Now(),
					}).Error; updateErr != nil {
					return fmt.Errorf("failed to deduct agent wallet balance: %w", updateErr)
				}
				remaining = roundCurrency(remaining - walletUsed)
			}
		}

		if remaining < 0 {
			remaining = 0
		}

		// 6. Determine initial booking status
		status := domain.BookingStatusPendingDP
		if remaining == 0 {
			status = domain.BookingStatusPaidInFull
		}

		bookingNo := fmt.Sprintf("UMR-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:8]))
		booking := &domain.UmrohBooking{
			ID:              uuid.New(),
			BookingNo:       bookingNo,
			UserID:          bookingUserID,
			PackageID:       pkg.ID,
			AgentID:         agentID,
			PaxCount:        req.PaxCount,
			TotalPrice:      totalPrice,
			SavingsUsed:     savingsUsed,
			WalletUsed:      walletUsed,
			RemainingAmount: remaining,
			PaymentMethod:   paymentMethod,
			Status:          status,
			Notes:           strings.TrimSpace(req.Notes),
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		if err := s.repo.CreateBooking(ctx, tx, booking); err != nil {
			return err
		}

		booking.Package = pkg
		createdBooking = booking
		return nil
	})
	if err != nil {
		return nil, err
	}

	return createdBooking, nil
}

func (s *umrohPackageService) GetMyBookings(ctx context.Context, userID uuid.UUID) ([]domain.UmrohBooking, error) {
	return s.repo.FindBookingsByUserID(ctx, userID)
}

func (s *umrohPackageService) CreateOrGetManualInvoice(ctx context.Context, userID, bookingID uuid.UUID, requestedAmount float64) (*domain.ManualInvoiceResponse, error) {
	booking, err := s.repo.FindBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if booking.UserID != userID {
		return nil, ErrBookingAccessDenied
	}

	amount := requestedAmount
	if amount <= 0 {
		amount = booking.RemainingAmount
	}
	amount = roundCurrency(amount)
	if amount <= 0 {
		return nil, ErrInvalidInvoiceAmount
	}

	packageName := ""
	if booking.Package != nil {
		packageName = booking.Package.Name
	}

	var existingTxs []domain.Transaction
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND payment_status = ? AND payment_method = ? AND gateway_reference = ?",
			userID, domain.PaymentStatusPending, "MANUAL_TRANSFER", booking.BookingNo).
		Order("created_at DESC").
		Find(&existingTxs).Error; err != nil {
		return nil, fmt.Errorf("failed to query existing manual transfer invoices: %w", err)
	}

	for _, existingTx := range existingTxs {
		if math.Abs(existingTx.Amount-amount) < 1 {
			return &domain.ManualInvoiceResponse{
				AlreadyExists: true,
				Message:       "Invoice sudah pernah dibuat / terbit dengan nominal yang sama",
				InvoiceNo:     existingTx.InvoiceNo,
				Amount:        existingTx.Amount,
				BookingNo:     booking.BookingNo,
				PackageName:   packageName,
				BankAccount:   defaultManualBankAccount,
			}, nil
		}
	}

	now := time.Now()
	invoiceNo := fmt.Sprintf("INV-MAN-%s-%s", now.Format("20060102150405"), strings.ToUpper(uuid.New().String()[:6]))
	newTx := &domain.Transaction{
		ID:               uuid.New(),
		InvoiceNo:        invoiceNo,
		UserID:           userID,
		AgentID:          booking.AgentID,
		PackageID:        booking.PackageID,
		Amount:           amount,
		PaymentMethod:    "MANUAL_TRANSFER",
		PaymentChannel:   "MANUAL_ATM",
		PaymentStatus:    domain.PaymentStatusPending,
		GatewayReference: booking.BookingNo,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.db.WithContext(ctx).Create(newTx).Error; err != nil {
		return nil, fmt.Errorf("failed to create manual transfer invoice: %w", err)
	}

	return &domain.ManualInvoiceResponse{
		AlreadyExists: false,
		Message:       "Invoice baru berhasil diterbitkan",
		InvoiceNo:     newTx.InvoiceNo,
		Amount:        newTx.Amount,
		BookingNo:     booking.BookingNo,
		PackageName:   packageName,
		BankAccount:   defaultManualBankAccount,
	}, nil
}

func (s *umrohPackageService) AdminCreatePackage(ctx context.Context, req *domain.AdminSavePackageRequest) (*domain.UmrohPackage, error) {
	category := strings.TrimSpace(strings.ToUpper(req.Category))
	if category != domain.PackageCategoryKeagenan && category != domain.PackageCategoryReguler && category != domain.PackageCategoryVIP {
		return nil, ErrInvalidPackageCategory
	}

	departureDate, err := parseOptionalDate(req.DepartureDate)
	if err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	durationDays := req.DurationDays
	if durationDays <= 0 {
		durationDays = 9
	}

	quota := req.Quota
	if quota <= 0 {
		quota = 45
	}

	availableSeats := quota
	if req.AvailableSeats != nil {
		availableSeats = *req.AvailableSeats
	}

	pkg := &domain.UmrohPackage{
		ID:              uuid.New(),
		Code:            strings.TrimSpace(strings.ToUpper(req.Code)),
		Name:            strings.TrimSpace(req.Name),
		Category:        category,
		Price:           req.Price,
		InitialSavings:  req.InitialSavings,
		BaseMerchandise: req.BaseMerchandise,
		RewardPool:      req.RewardPool,
		IsActive:        isActive,
		DepartureDate:   departureDate,
		DurationDays:    durationDays,
		HotelMakkah:     strings.TrimSpace(req.HotelMakkah),
		HotelMadinah:    strings.TrimSpace(req.HotelMadinah),
		Airline:         strings.TrimSpace(req.Airline),
		Quota:           quota,
		AvailableSeats:  availableSeats,
		Description:     strings.TrimSpace(req.Description),
		ImageURL:        strings.TrimSpace(req.ImageURL),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.repo.CreatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (s *umrohPackageService) AdminUpdatePackage(ctx context.Context, id uuid.UUID, req *domain.AdminSavePackageRequest) (*domain.UmrohPackage, error) {
	pkg, err := s.repo.FindPackageByID(ctx, id)
	if err != nil {
		return nil, err
	}

	category := strings.TrimSpace(strings.ToUpper(req.Category))
	if category != domain.PackageCategoryKeagenan && category != domain.PackageCategoryReguler && category != domain.PackageCategoryVIP {
		return nil, ErrInvalidPackageCategory
	}

	departureDate, err := parseOptionalDate(req.DepartureDate)
	if err != nil {
		return nil, err
	}

	pkg.Code = strings.TrimSpace(strings.ToUpper(req.Code))
	pkg.Name = strings.TrimSpace(req.Name)
	pkg.Category = category
	pkg.Price = req.Price
	pkg.InitialSavings = req.InitialSavings
	pkg.BaseMerchandise = req.BaseMerchandise
	pkg.RewardPool = req.RewardPool
	if req.IsActive != nil {
		pkg.IsActive = *req.IsActive
	}
	if departureDate != nil {
		pkg.DepartureDate = departureDate
	}
	if req.DurationDays > 0 {
		pkg.DurationDays = req.DurationDays
	}
	if req.HotelMakkah != "" {
		pkg.HotelMakkah = strings.TrimSpace(req.HotelMakkah)
	}
	if req.HotelMadinah != "" {
		pkg.HotelMadinah = strings.TrimSpace(req.HotelMadinah)
	}
	if req.Airline != "" {
		pkg.Airline = strings.TrimSpace(req.Airline)
	}
	if req.Quota > 0 {
		pkg.Quota = req.Quota
	}
	if req.AvailableSeats != nil {
		pkg.AvailableSeats = *req.AvailableSeats
	}
	if req.Description != "" {
		pkg.Description = strings.TrimSpace(req.Description)
	}
	if req.ImageURL != "" {
		pkg.ImageURL = strings.TrimSpace(req.ImageURL)
	}

	if err := s.repo.UpdatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (s *umrohPackageService) AdminListBookings(ctx context.Context, status string) ([]domain.UmrohBooking, error) {
	return s.repo.FindAllBookings(ctx, status)
}

func (s *umrohPackageService) AdminUpdateBookingStatus(ctx context.Context, id uuid.UUID, req *domain.AdminUpdateBookingStatusRequest) (*domain.UmrohBooking, error) {
	status := strings.TrimSpace(strings.ToLower(req.Status))
	switch status {
	case domain.BookingStatusPendingDP,
		domain.BookingStatusDPPaid,
		domain.BookingStatusPaidInFull,
		domain.BookingStatusDeparted,
		domain.BookingStatusCancelled:
	default:
		return nil, ErrInvalidBookingStatus
	}

	var notesPtr *string
	if strings.TrimSpace(req.Notes) != "" {
		trimmed := strings.TrimSpace(req.Notes)
		notesPtr = &trimmed
	}

	return s.repo.UpdateBookingStatus(ctx, id, status, notesPtr)
}

func parseOptionalDate(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		return &t, nil
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return &t, nil
	}
	return nil, ErrInvalidDepartureDate
}

func roundCurrency(val float64) float64 {
	return math.Round(val*100) / 100
}
