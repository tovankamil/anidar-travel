package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/pkg/utils"
)

func TestProfileAndPassword(t *testing.T) {
	router, _ := setupTestEngine(t)

	uniqueSuffix := time.Now().UnixNano() % 1000000000
	nik := fmt.Sprintf("3202%012d", uniqueSuffix)
	email := fmt.Sprintf("profiletest%d@test.com", uniqueSuffix)
	phone := fmt.Sprintf("0813%08d", uniqueSuffix%100000000)
	initialPassword := "InitialPass2026!"
	newPassword := "UpdatedPass2026!"

	// Register a fresh agent for isolated profile & password tests
	regPayload := domain.RegisterRequest{
		Name:              "Mitra Profile Awal",
		Email:             email,
		Phone:             phone,
		Password:          initialPassword,
		NIK:               nik,
		ReferralCode:      "ANIDAR-PUSAT",
		BankName:          "Bank Syariah Indonesia",
		BankAccountNumber: "7001122334",
		BankAccountHolder: "Mitra Profile Awal",
	}
	regBody, _ := json.Marshal(regPayload)
	regReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	router.ServeHTTP(regW, regReq)

	if regW.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for register, got %d: %s", regW.Code, regW.Body.String())
	}

	var regResp utils.Response
	if err := json.Unmarshal(regW.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("Failed to parse register response: %v", err)
	}
	regData := regResp.Data.(map[string]interface{})
	accessToken := regData["access_token"].(string)

	// 1. Test Update Profile
	t.Run("Update Profile", func(t *testing.T) {
		updatedPhone := fmt.Sprintf("0815%08d", uniqueSuffix%100000000)
		updatedNIK := fmt.Sprintf("3203%012d", uniqueSuffix)
		updatePayload := domain.UpdateProfileRequest{
			Name:              "Mitra Profile Baru",
			Phone:             updatedPhone,
			NIK:               updatedNIK,
			BankName:          "Bank Muamalat",
			BankAccountNumber: "8899001122",
			BankAccountHolder: "Mitra Profile Baru",
		}
		body, _ := json.Marshal(updatePayload)
		req, _ := http.NewRequest(http.MethodPut, "/api/v1/auth/profile", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+accessToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for profile update, got %d: %s", w.Code, w.Body.String())
		}

		var resp utils.Response
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("Failed to parse update profile response: %v", err)
		}
		data := resp.Data.(map[string]interface{})
		if data["name"] != "Mitra Profile Baru" {
			t.Fatalf("Expected name 'Mitra Profile Baru', got '%v'", data["name"])
		}
		if data["phone"] != updatedPhone {
			t.Fatalf("Expected phone '%s', got '%v'", updatedPhone, data["phone"])
		}
		agentData, ok := data["agent"].(map[string]interface{})
		if !ok {
			t.Fatal("Expected agent object in profile response")
		}
		if agentData["bank_name"] != "Bank Muamalat" {
			t.Fatalf("Expected bank_name 'Bank Muamalat', got '%v'", agentData["bank_name"])
		}
		if agentData["nik"] != updatedNIK {
			t.Fatalf("Expected nik '%s', got '%v'", updatedNIK, agentData["nik"])
		}
	})

	// 2. Test Change Password with Wrong Current Password
	t.Run("Wrong Current Password", func(t *testing.T) {
		pwdPayload := domain.ChangePasswordRequest{
			CurrentPassword: "WrongPassword123!",
			NewPassword:     newPassword,
		}
		body, _ := json.Marshal(pwdPayload)
		req, _ := http.NewRequest(http.MethodPut, "/api/v1/auth/password", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+accessToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected 400 Bad Request for wrong current password, got %d: %s", w.Code, w.Body.String())
		}
	})

	// 3. Test Valid Password Change
	t.Run("Valid Password Change", func(t *testing.T) {
		pwdPayload := domain.ChangePasswordRequest{
			CurrentPassword: initialPassword,
			NewPassword:     newPassword,
		}
		body, _ := json.Marshal(pwdPayload)
		req, _ := http.NewRequest(http.MethodPut, "/api/v1/auth/password", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+accessToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for valid password change, got %d: %s", w.Code, w.Body.String())
		}
	})

	// 4. Test Login with New Password (and verify old password fails)
	t.Run("Login With New Password", func(t *testing.T) {
		oldLoginPayload := domain.LoginRequest{
			Identifier: email,
			Password:   initialPassword,
		}
		oldBody, _ := json.Marshal(oldLoginPayload)
		oldReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(oldBody))
		oldReq.Header.Set("Content-Type", "application/json")
		oldW := httptest.NewRecorder()
		router.ServeHTTP(oldW, oldReq)

		if oldW.Code != http.StatusUnauthorized {
			t.Fatalf("Expected 401 Unauthorized for old password, got %d: %s", oldW.Code, oldW.Body.String())
		}

		newLoginPayload := domain.LoginRequest{
			Identifier: email,
			Password:   newPassword,
		}
		newBody, _ := json.Marshal(newLoginPayload)
		newReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(newBody))
		newReq.Header.Set("Content-Type", "application/json")
		newW := httptest.NewRecorder()
		router.ServeHTTP(newW, newReq)

		if newW.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for login with new password, got %d: %s", newW.Code, newW.Body.String())
		}

		var loginResp utils.Response
		if err := json.Unmarshal(newW.Body.Bytes(), &loginResp); err != nil {
			t.Fatalf("Failed to parse login response: %v", err)
		}
		loginData := loginResp.Data.(map[string]interface{})
		if loginData["access_token"] == "" {
			t.Fatal("Expected non-empty access_token after login with new password")
		}
	})
}
