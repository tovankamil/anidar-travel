package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials     = errors.New("identitas atau kata sandi tidak valid")
	ErrAccountInactive        = errors.New("akun Anda sedang dinonaktifkan, silakan hubungi admin")
	ErrInvalidRefreshToken    = errors.New("refresh token tidak valid atau telah kadaluarsa")
	ErrInvalidCurrentPassword = errors.New("kata sandi saat ini tidak sesuai")
	ErrPasswordTooShort       = errors.New("kata sandi baru minimal 8 karakter")
)

type AuthService interface {
	Register(ctx context.Context, req *domain.RegisterRequest) (*domain.LoginResponse, error)
	Login(ctx context.Context, req *domain.LoginRequest) (*domain.LoginResponse, error)
	RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.LoginResponse, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfileResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.UserProfileResponse, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.ChangePasswordRequest) error
	SetNotificationService(notifier NotificationService)
	SetPassportFraudService(fraudService PassportFraudService)
}

type authService struct {
	cfg          *config.Config
	userRepo     postgres.UserRepository
	agentRepo    postgres.AgentRepository
	db           *gorm.DB
	notifier     NotificationService
	fraudService PassportFraudService
}

// NewAuthService instantiates a new AuthService
func NewAuthService(
	cfg *config.Config,
	userRepo postgres.UserRepository,
	agentRepo postgres.AgentRepository,
	db *gorm.DB,
) AuthService {
	return &authService{
		cfg:       cfg,
		userRepo:  userRepo,
		agentRepo: agentRepo,
		db:        db,
	}
}

func (s *authService) SetNotificationService(notifier NotificationService) {
	s.notifier = notifier
}

func (s *authService) SetPassportFraudService(fraudService PassportFraudService) {
	s.fraudService = fraudService
}

func (s *authService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.LoginResponse, error) {
	deviceFP, ipAddr := domain.DeviceMetadataFromContext(ctx)

	// 0. Validasi Anti-Fraud (Device Fingerprint & Rate Limit) - nil-safe
	if s.fraudService != nil {
		if err := s.fraudService.ValidateRegistrationFraud(ctx, deviceFP, ipAddr, req.NIK); err != nil {
			return nil, err
		}
	}

	// 1. Validasi Keunikan NIK KTP
	nikExists, err := s.agentRepo.ExistsByNIK(ctx, req.NIK)
	if err != nil {
		return nil, fmt.Errorf("gagal memverifikasi NIK: %w", err)
	}
	if nikExists {
		if s.fraudService != nil {
			s.fraudService.RecordDuplicateNIKAttempt(ctx, deviceFP, ipAddr, req.NIK)
		}
		return nil, postgres.ErrDuplicateNIK
	}

	// 2. Validasi Keunikan Email
	emailExists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("gagal memverifikasi email: %w", err)
	}
	if emailExists {
		return nil, postgres.ErrDuplicateEmail
	}

	// 3. Validasi Keunikan Phone
	phoneExists, err := s.userRepo.ExistsByPhone(ctx, req.Phone)
	if err != nil {
		return nil, fmt.Errorf("gagal memverifikasi nomor telepon: %w", err)
	}
	if phoneExists {
		return nil, postgres.ErrDuplicatePhone
	}

	// 4. Verifikasi Upline jika referral_code disediakan
	var uplineID *uuid.UUID
	if strings.TrimSpace(req.ReferralCode) != "" {
		upline, err := s.agentRepo.FindByReferralCode(ctx, strings.TrimSpace(req.ReferralCode))
		if err != nil {
			if errors.Is(err, postgres.ErrAgentNotFound) {
				return nil, postgres.ErrUplineNotFound
			}
			return nil, fmt.Errorf("gagal memvalidasi sponsor: %w", err)
		}
		if upline.Status != domain.AgentStatusActive {
			return nil, postgres.ErrInactiveUpline
		}
		uplineID = &upline.ID
	}

	// 5. Hash Password dengan bcrypt (dilakukan SEBELUM transaksi DB untuk mencegah connection pool starvation)
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("gagal mengamankan kata sandi: %w", err)
	}

	// 6. Atomic DB Transaction with Referral Code Collision Resilience: Create User + Create Agent
	var newUser domain.User
	var newAgent domain.Agent
	const maxReferralRetries = 5

	for attempt := 0; attempt < maxReferralRetries; attempt++ {
		newReferralCode, genErr := s.generateUniqueReferralCode(ctx)
		if genErr != nil {
			return nil, fmt.Errorf("gagal membuat kode referral: %w", genErr)
		}

		txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			newUser = domain.User{
				ID:           uuid.New(),
				Name:         req.Name,
				Email:        strings.ToLower(strings.TrimSpace(req.Email)),
				Phone:        strings.TrimSpace(req.Phone),
				PasswordHash: passwordHash,
				Role:         domain.RoleAgent,
				IsActive:     true,
			}

			if err := s.userRepo.Create(ctx, tx, &newUser); err != nil {
				return err
			}

			newAgent = domain.Agent{
				ID:                uuid.New(),
				UserID:            newUser.ID,
				UplineID:          uplineID,
				ReferralCode:      newReferralCode,
				RankCode:          domain.RankCNPB,
				HasCompletedUmrah: false,
				WalletBalance:     0.00,
				NIK:               strings.TrimSpace(req.NIK),
				BankName:          strings.TrimSpace(req.BankName),
				BankAccountNumber: strings.TrimSpace(req.BankAccountNumber),
				BankAccountHolder: strings.TrimSpace(req.BankAccountHolder),
				Status:            domain.AgentStatusActive,
			}

			if err := s.agentRepo.Create(ctx, tx, &newAgent); err != nil {
				return err
			}

			return nil
		})

		if txErr == nil {
			err = nil
			break
		}

		// Handle duplicate referral code collision by retrying with a newly generated code
		if errors.Is(txErr, postgres.ErrDuplicateReferral) {
			if attempt < maxReferralRetries-1 {
				continue
			}
			return nil, postgres.ErrDuplicateReferral
		}

		// If failure was due to duplicate user input (email, phone, NIK), abort immediately without retrying
		if errors.Is(txErr, postgres.ErrDuplicateEmail) ||
			errors.Is(txErr, postgres.ErrDuplicatePhone) ||
			errors.Is(txErr, postgres.ErrDuplicateNIK) {
			return nil, txErr
		}

		// Also check underlying PostgreSQL constraint errors (SQLSTATE 23505) in case wrapped
		var pgErr *pgconn.PgError
		if errors.As(txErr, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "agents_referral_code_key":
				if attempt < maxReferralRetries-1 {
					continue
				}
				return nil, postgres.ErrDuplicateReferral
			case "users_email_key":
				return nil, postgres.ErrDuplicateEmail
			case "users_phone_key":
				return nil, postgres.ErrDuplicatePhone
			case "agents_nik_key":
				return nil, postgres.ErrDuplicateNIK
			}
		}

		return nil, fmt.Errorf("gagal memproses transaksi pendaftaran: %w", txErr)
	}

	// 8. Generate JWT Dual-Tokens
	accessDuration := time.Duration(s.cfg.JWT.ExpirationHours) * time.Hour
	if accessDuration <= 0 {
		accessDuration = 1 * time.Hour
	}
	refreshDuration := time.Duration(s.cfg.JWT.RefreshTokenExpDays) * 24 * time.Hour
	if refreshDuration <= 0 {
		refreshDuration = 7 * 24 * time.Hour
	}

	tokenPair, err := utils.GenerateTokenPair(
		newUser.ID,
		&newAgent.ID,
		newUser.Role,
		newAgent.HasCompletedUmrah,
		s.cfg.JWT.Secret,
		accessDuration,
		refreshDuration,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token otentikasi: %w", err)
	}

	if s.notifier != nil {
		meta := map[string]interface{}{
			"user_id":       newUser.ID.String(),
			"agent_id":      newAgent.ID.String(),
			"referral_code": newAgent.ReferralCode,
		}
		s.notifier.Enqueue(domain.NotificationJob{
			Channel:       domain.NotificationChannelWhatsApp,
			Recipient:     newUser.Phone,
			RecipientName: newUser.Name,
			EventType:     domain.EventRegistrationWelcome,
			Metadata:      meta,
		})
		s.notifier.Enqueue(domain.NotificationJob{
			Channel:       domain.NotificationChannelEmail,
			Recipient:     newUser.Email,
			RecipientName: newUser.Name,
			EventType:     domain.EventRegistrationWelcome,
			Metadata:      meta,
		})
	}

	return &domain.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		User: domain.UserProfileResponse{
			ID:        newUser.ID,
			Name:      newUser.Name,
			Email:     newUser.Email,
			Phone:     newUser.Phone,
			Role:      newUser.Role,
			IsActive:  newUser.IsActive,
			CreatedAt: newUser.CreatedAt,
			Agent: &domain.AgentProfileResponse{
				ID:                newAgent.ID,
				ReferralCode:      newAgent.ReferralCode,
				RankCode:          newAgent.RankCode,
				HasCompletedUmrah: newAgent.HasCompletedUmrah,
				WalletBalance:     newAgent.WalletBalance,
				NIK:               newAgent.NIK,
				BankName:          newAgent.BankName,
				BankAccountNumber: newAgent.BankAccountNumber,
				BankAccountHolder: newAgent.BankAccountHolder,
				Status:            newAgent.Status,
				UplineID:          newAgent.UplineID,
				CreatedAt:         newAgent.CreatedAt,
			},
		},
	}, nil
}

func (s *authService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.LoginResponse, error) {
	identifier := strings.TrimSpace(req.Identifier)
	user, err := s.userRepo.FindByEmailOrPhone(ctx, identifier)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("gagal mencari data pengguna: %w", err)
	}

	// Verifikasi status keaktifan user
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	// Verifikasi kata sandi
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Fetch Agent profile jika role agent atau jika user memiliki profil agent
	var agentID *uuid.UUID
	var hasCompletedUmrah bool
	var agentProfileResp *domain.AgentProfileResponse

	agent, err := s.agentRepo.FindByUserID(ctx, user.ID)
	if err == nil && agent != nil {
		agentID = &agent.ID
		hasCompletedUmrah = agent.HasCompletedUmrah
		agentProfileResp = &domain.AgentProfileResponse{
			ID:                agent.ID,
			ReferralCode:      agent.ReferralCode,
			RankCode:          agent.RankCode,
			HasCompletedUmrah: agent.HasCompletedUmrah,
			WalletBalance:     agent.WalletBalance,
			NIK:               agent.NIK,
			BankName:          agent.BankName,
			BankAccountNumber: agent.BankAccountNumber,
			BankAccountHolder: agent.BankAccountHolder,
			Status:            agent.Status,
			UplineID:          agent.UplineID,
			CreatedAt:         agent.CreatedAt,
		}
	}

	// Generate JWT Dual-Tokens
	accessDuration := time.Duration(s.cfg.JWT.ExpirationHours) * time.Hour
	if accessDuration <= 0 {
		accessDuration = 1 * time.Hour
	}
	refreshDuration := time.Duration(s.cfg.JWT.RefreshTokenExpDays) * 24 * time.Hour
	if refreshDuration <= 0 {
		refreshDuration = 7 * 24 * time.Hour
	}

	tokenPair, err := utils.GenerateTokenPair(
		user.ID,
		agentID,
		user.Role,
		hasCompletedUmrah,
		s.cfg.JWT.Secret,
		accessDuration,
		refreshDuration,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token otentikasi: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		User: domain.UserProfileResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Phone:     user.Phone,
			Role:      user.Role,
			IsActive:  user.IsActive,
			Agent:     agentProfileResp,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (s *authService) RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.LoginResponse, error) {
	claims, err := utils.ValidateToken(req.RefreshToken, s.cfg.JWT.Secret)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	if claims.TokenType != utils.TokenTypeRefresh {
		return nil, utils.ErrInvalidTokenType
	}

	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	var agentID *uuid.UUID
	var hasCompletedUmrah bool
	var agentProfileResp *domain.AgentProfileResponse

	agent, err := s.agentRepo.FindByUserID(ctx, user.ID)
	if err == nil && agent != nil {
		agentID = &agent.ID
		hasCompletedUmrah = agent.HasCompletedUmrah
		agentProfileResp = &domain.AgentProfileResponse{
			ID:                agent.ID,
			ReferralCode:      agent.ReferralCode,
			RankCode:          agent.RankCode,
			HasCompletedUmrah: agent.HasCompletedUmrah,
			WalletBalance:     agent.WalletBalance,
			NIK:               agent.NIK,
			BankName:          agent.BankName,
			BankAccountNumber: agent.BankAccountNumber,
			BankAccountHolder: agent.BankAccountHolder,
			Status:            agent.Status,
			UplineID:          agent.UplineID,
			CreatedAt:         agent.CreatedAt,
		}
	}

	accessDuration := time.Duration(s.cfg.JWT.ExpirationHours) * time.Hour
	if accessDuration <= 0 {
		accessDuration = 1 * time.Hour
	}
	refreshDuration := time.Duration(s.cfg.JWT.RefreshTokenExpDays) * 24 * time.Hour
	if refreshDuration <= 0 {
		refreshDuration = 7 * 24 * time.Hour
	}

	tokenPair, err := utils.GenerateTokenPair(
		user.ID,
		agentID,
		user.Role,
		hasCompletedUmrah,
		s.cfg.JWT.Secret,
		accessDuration,
		refreshDuration,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui token otentikasi: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
		User: domain.UserProfileResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Phone:     user.Phone,
			Role:      user.Role,
			IsActive:  user.IsActive,
			Agent:     agentProfileResp,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (s *authService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfileResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var agentProfileResp *domain.AgentProfileResponse
	agent, err := s.agentRepo.FindByUserID(ctx, user.ID)
	if err == nil && agent != nil {
		agentProfileResp = &domain.AgentProfileResponse{
			ID:                agent.ID,
			ReferralCode:      agent.ReferralCode,
			RankCode:          agent.RankCode,
			HasCompletedUmrah: agent.HasCompletedUmrah,
			WalletBalance:     agent.WalletBalance,
			NIK:               agent.NIK,
			BankName:          agent.BankName,
			BankAccountNumber: agent.BankAccountNumber,
			BankAccountHolder: agent.BankAccountHolder,
			Status:            agent.Status,
			UplineID:          agent.UplineID,
			CreatedAt:         agent.CreatedAt,
		}
	}

	return &domain.UserProfileResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Role:      user.Role,
		IsActive:  user.IsActive,
		Agent:     agentProfileResp,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.UserProfileResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)

	// Check phone uniqueness if changed
	if phone != user.Phone {
		existing, err := s.userRepo.FindByPhone(ctx, phone)
		if err == nil && existing != nil && existing.ID != userID {
			return nil, postgres.ErrDuplicatePhone
		}
		if err != nil && !errors.Is(err, postgres.ErrUserNotFound) {
			return nil, fmt.Errorf("gagal memverifikasi nomor telepon: %w", err)
		}
	}

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userUpdates := map[string]interface{}{
			"name":       name,
			"phone":      phone,
			"updated_at": time.Now(),
		}
		if err := tx.Model(&domain.User{}).Where("id = ?", userID).Updates(userUpdates).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_phone_key" {
				return postgres.ErrDuplicatePhone
			}
			return fmt.Errorf("gagal memperbarui data pengguna: %w", err)
		}

		var agent domain.Agent
		err := tx.Where("user_id = ?", userID).First(&agent).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return fmt.Errorf("gagal memuat profil mitra: %w", err)
		}

		agentUpdates := map[string]interface{}{
			"bank_name":           strings.TrimSpace(req.BankName),
			"bank_account_number": strings.TrimSpace(req.BankAccountNumber),
			"bank_account_holder": strings.TrimSpace(req.BankAccountHolder),
			"updated_at":          time.Now(),
		}
		if nik := strings.TrimSpace(req.NIK); nik != "" {
			agentUpdates["nik"] = nik
		}

		if err := tx.Model(&domain.Agent{}).Where("id = ?", agent.ID).Updates(agentUpdates).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "agents_nik_key" {
				return postgres.ErrDuplicateNIK
			}
			return fmt.Errorf("gagal memperbarui profil mitra: %w", err)
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return s.GetProfile(ctx, userID)
}

func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.ChangePasswordRequest) error {
	if len(req.NewPassword) < 8 {
		return ErrPasswordTooShort
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !utils.CheckPasswordHash(req.CurrentPassword, user.PasswordHash) {
		return ErrInvalidCurrentPassword
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("gagal mengamankan kata sandi baru: %w", err)
	}

	if err := s.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"password_hash": hashedPassword,
			"updated_at":    time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("gagal menyimpan kata sandi baru: %w", err)
	}

	return nil
}

func (s *authService) generateUniqueReferralCode(ctx context.Context) (string, error) {
	for attempts := 0; attempts < 10; attempts++ {
		bytes := make([]byte, 4) // 4 bytes = 8 hex chars (4.29 billion entropy)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		candidate := fmt.Sprintf("ANIDAR-%s", strings.ToUpper(hex.EncodeToString(bytes)))
		exists, err := s.agentRepo.ExistsByReferralCode(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return fmt.Sprintf("ANIDAR-%s", strings.ToUpper(uuid.New().String()[:8])), nil
}
