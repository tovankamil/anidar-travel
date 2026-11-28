package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/pkg/ocr"

	"github.com/google/uuid"
)

const maxAccountsPerDevice = 2

var (
	ErrDeviceFraudBlocked = errors.New("perangkat diblokir karena melebihi batas registrasi akun atau terindikasi fraud")
)

type PassportFraudService interface {
	ParseAndSavePassport(ctx context.Context, userID uuid.UUID, mrzText, rawImageBase64 string) (*domain.JamaahPassport, error)
	GetMyPassports(ctx context.Context, userID uuid.UUID) ([]domain.JamaahPassport, error)
	ValidateRegistrationFraud(ctx context.Context, deviceFingerprint, ipAddress, nik string) error
	RecordDuplicateNIKAttempt(ctx context.Context, deviceFingerprint, ipAddress, nik string)
	ListFraudLogs(ctx context.Context, limit, offset int) ([]domain.FraudLog, error)
	UnblockDevice(ctx context.Context, logID uuid.UUID) (*domain.FraudLog, error)
}

type passportFraudService struct {
	repo      postgres.PassportFraudRepository
	mrzParser *ocr.PassportMRZParser
}

// NewPassportFraudService instantiates a new PassportFraudService
func NewPassportFraudService(repo postgres.PassportFraudRepository) PassportFraudService {
	return &passportFraudService{
		repo:      repo,
		mrzParser: ocr.NewPassportMRZParser(),
	}
}

func (s *passportFraudService) ParseAndSavePassport(ctx context.Context, userID uuid.UUID, mrzText, rawImageBase64 string) (*domain.JamaahPassport, error) {
	parsed, err := s.mrzParser.ParseMRZ(mrzText)
	if err != nil {
		return nil, err
	}

	passport := &domain.JamaahPassport{
		UserID:          userID,
		PassportNumber:  parsed.PassportNumber,
		FullName:        parsed.FullName,
		Nationality:     parsed.Nationality,
		IssuingCountry:  parsed.IssuingCountry,
		DateOfBirth:     parsed.DateOfBirth,
		Sex:             parsed.Sex,
		ExpiryDate:      parsed.ExpiryDate,
		MRZLine1:        parsed.MRZLine1,
		MRZLine2:        parsed.MRZLine2,
		CheckDigitValid: parsed.CheckDigitValid,
		IsUmrahEligible: parsed.IsUmrahEligible,
		ConfidenceScore: parsed.ConfidenceScore,
	}

	if err := s.repo.UpsertPassport(ctx, passport); err != nil {
		return nil, err
	}

	return passport, nil
}

func (s *passportFraudService) GetMyPassports(ctx context.Context, userID uuid.UUID) ([]domain.JamaahPassport, error) {
	return s.repo.FindPassportsByUserID(ctx, userID)
}

func (s *passportFraudService) ValidateRegistrationFraud(ctx context.Context, deviceFingerprint, ipAddress, nik string) error {
	fp := strings.TrimSpace(deviceFingerprint)
	if fp == "" {
		// Nil-safe: allow legacy clients/tests without X-Device-Fingerprint header
		return nil
	}

	blocked, err := s.repo.IsDeviceBlocked(ctx, fp)
	if err != nil {
		return err
	}
	if blocked {
		_ = s.repo.CreateFraudLog(ctx, &domain.FraudLog{
			DeviceFingerprint: fp,
			IPAddress:         strings.TrimSpace(ipAddress),
			NIK:               strings.TrimSpace(nik),
			EventType:         "blocked_device_attempt",
			RiskScore:         100,
			IsBlocked:         true,
			Reason:            "Percobaan registrasi dari device fingerprint yang sudah diblokir",
		})
		return ErrDeviceFraudBlocked
	}

	count, err := s.repo.CountDeviceRegistrations(ctx, fp)
	if err != nil {
		return err
	}

	if count >= maxAccountsPerDevice {
		_ = s.repo.CreateFraudLog(ctx, &domain.FraudLog{
			DeviceFingerprint: fp,
			IPAddress:         strings.TrimSpace(ipAddress),
			NIK:               strings.TrimSpace(nik),
			EventType:         "device_limit_exceeded",
			RiskScore:         90,
			IsBlocked:         true,
			Reason:            fmt.Sprintf("Device fingerprint melebihi batas maksimal %d akun (percobaan ke-%d)", maxAccountsPerDevice, count+1),
		})
		return ErrDeviceFraudBlocked
	}

	if err := s.repo.CreateFraudLog(ctx, &domain.FraudLog{
		DeviceFingerprint: fp,
		IPAddress:         strings.TrimSpace(ipAddress),
		NIK:               strings.TrimSpace(nik),
		EventType:         "registration_attempt",
		RiskScore:         10,
		IsBlocked:         false,
		Reason:            fmt.Sprintf("Percobaan registrasi ke-%d dari device fingerprint", count+1),
	}); err != nil {
		return err
	}

	return nil
}

func (s *passportFraudService) RecordDuplicateNIKAttempt(ctx context.Context, deviceFingerprint, ipAddress, nik string) {
	fp := strings.TrimSpace(deviceFingerprint)
	if fp == "" {
		fp = "unknown"
	}
	_ = s.repo.CreateFraudLog(ctx, &domain.FraudLog{
		DeviceFingerprint: fp,
		IPAddress:         strings.TrimSpace(ipAddress),
		NIK:               strings.TrimSpace(nik),
		EventType:         "duplicate_nik_attempt",
		RiskScore:         75,
		IsBlocked:         false,
		Reason:            "Percobaan registrasi menggunakan NIK yang sudah terdaftar (kebijakan 1 NIK 1 Akun)",
	})
}

func (s *passportFraudService) ListFraudLogs(ctx context.Context, limit, offset int) ([]domain.FraudLog, error) {
	return s.repo.ListFraudLogs(ctx, limit, offset)
}

func (s *passportFraudService) UnblockDevice(ctx context.Context, logID uuid.UUID) (*domain.FraudLog, error) {
	return s.repo.UnblockDeviceByLogID(ctx, logID)
}
