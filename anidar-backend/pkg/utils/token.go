package utils

import (
	"errors"
	"fmt"
	"time"

	"anidar-backend/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

var (
	ErrInvalidToken     = errors.New("token tidak valid atau telah dimanipulasi")
	ErrExpiredToken     = errors.New("token telah kadaluarsa, silakan login kembali")
	ErrInvalidTokenType = errors.New("tipe token tidak sesuai peruntukan")
)

// GenerateTokenPair generates an Access Token and a Refresh Token
func GenerateTokenPair(
	userID uuid.UUID,
	agentID *uuid.UUID,
	role string,
	hasCompletedUmrah bool,
	secretKey string,
	accessDuration time.Duration,
	refreshDuration time.Duration,
) (*domain.TokenPair, error) {
	now := time.Now()

	// 1. Access Token Claims (typically 15-60 minutes)
	accessExpiry := now.Add(accessDuration)
	accessClaims := &domain.TokenClaims{
		UserID:            userID,
		AgentID:           agentID,
		Role:              role,
		HasCompletedUmrah: hasCompletedUmrah,
		TokenType:         TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    "anidar-travel-auth-service",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			ID:        uuid.New().String(),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	signedAccessToken, err := accessToken.SignedString([]byte(secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	// 2. Refresh Token Claims (typically 7 days)
	refreshExpiry := now.Add(refreshDuration)
	refreshClaims := &domain.TokenClaims{
		UserID:            userID,
		AgentID:           agentID,
		Role:              role,
		HasCompletedUmrah: hasCompletedUmrah,
		TokenType:         TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    "anidar-travel-auth-service",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshExpiry),
			ID:        uuid.New().String(),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	signedRefreshToken, err := refreshToken.SignedString([]byte(secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return &domain.TokenPair{
		AccessToken:  signedAccessToken,
		RefreshToken: signedRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessDuration.Seconds()),
	}, nil
}

// ValidateToken parses and validates a JWT token with the secret
func ValidateToken(tokenString, secretKey string) (*domain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &domain.TokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing algorithm: %v", t.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*domain.TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
