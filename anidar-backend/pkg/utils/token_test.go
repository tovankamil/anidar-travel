package utils

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenPairGenerationAndValidation(t *testing.T) {
	userID := uuid.New()
	agentID := uuid.New()
	role := "agent"
	hasCompletedUmrah := true
	secret := "test-secret-min-32-characters-required-for-jwt"

	tokenPair, err := GenerateTokenPair(userID, &agentID, role, hasCompletedUmrah, secret, 15*time.Minute, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("Failed to generate token pair: %v", err)
	}

	if tokenPair.AccessToken == "" || tokenPair.RefreshToken == "" {
		t.Fatal("Expected non-empty access and refresh tokens")
	}

	// Validate Access Token
	claims, err := ValidateToken(tokenPair.AccessToken, secret)
	if err != nil {
		t.Fatalf("Failed to validate access token: %v", err)
	}

	if claims.UserID != userID {
		t.Fatalf("Expected userID %v, got %v", userID, claims.UserID)
	}
	if claims.AgentID == nil || *claims.AgentID != agentID {
		t.Fatalf("Expected agentID %v, got %v", agentID, claims.AgentID)
	}
	if claims.Role != role {
		t.Fatalf("Expected role %v, got %v", role, claims.Role)
	}
	if claims.HasCompletedUmrah != hasCompletedUmrah {
		t.Fatalf("Expected hasCompletedUmrah %v, got %v", hasCompletedUmrah, claims.HasCompletedUmrah)
	}
	if claims.TokenType != TokenTypeAccess {
		t.Fatalf("Expected tokenType access, got %v", claims.TokenType)
	}
}
