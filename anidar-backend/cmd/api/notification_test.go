package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/database"
	httpDelivery "anidar-backend/internal/delivery/http"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func setupNotificationTestEngine(t *testing.T) (*gin.Engine, *config.Config, *gorm.DB, service.NotificationService) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	if _, err := os.Stat(".env"); err != nil {
		if _, err := os.Stat("anidar-backend/.env"); err == nil {
			_ = os.Chdir("anidar-backend")
		} else {
			_ = os.Chdir("../../")
		}
	}
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	dbInstance, err := database.Connect(&cfg.Database)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	validHash := "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK"
	dbInstance.DB.Exec("UPDATE users SET password_hash = ? WHERE email IN ('superadmin@anidartravel.com', 'finance@anidartravel.com', 'logistics@anidartravel.com', 'pusat@anidartravel.com')", validHash)

	userRepo := postgres.NewUserRepository(dbInstance.DB)
	agentRepo := postgres.NewAgentRepository(dbInstance.DB)
	txRepo := postgres.NewTransactionRepository(dbInstance.DB)
	commRepo := postgres.NewCommissionRepository(dbInstance.DB)
	withdrawalRepo := postgres.NewWithdrawalRepository(dbInstance.DB)
	notificationRepo := postgres.NewNotificationRepository(dbInstance.DB)

	notificationService := service.NewNotificationService(cfg, notificationRepo, nil, nil)
	notificationService.Start()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = notificationService.Shutdown(ctx)
	})

	authService := service.NewAuthService(cfg, userRepo, agentRepo, dbInstance.DB)
	authService.SetNotificationService(notificationService)
	agentService := service.NewAgentService(cfg, agentRepo, userRepo)
	commissionService := service.NewCommissionService(cfg, txRepo, commRepo, agentRepo, userRepo, dbInstance.DB)
	commissionService.SetNotificationService(notificationService)
	paymentService := service.NewPaymentService(cfg, txRepo, commissionService, dbInstance.DB)
	paymentService.SetNotificationService(notificationService)
	disbursementService := service.NewDisbursementService(cfg, withdrawalRepo, agentRepo, commRepo, dbInstance.DB)
	disbursementService.SetNotificationService(notificationService)

	authHandler := httpDelivery.NewAuthHandler(authService)
	agentHandler := httpDelivery.NewAgentHandler(agentService)
	adminHandler := httpDelivery.NewAdminHandler(agentService)
	transactionHandler := httpDelivery.NewTransactionHandler(commissionService)
	paymentHandler := httpDelivery.NewPaymentHandler(paymentService)
	disbursementHandler := httpDelivery.NewDisbursementHandler(disbursementService)
	notificationHandler := httpDelivery.NewNotificationHandler(notificationService)

	router := gin.New()
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	apiV1 := router.Group("/api/v1")
	{
		apiV1.POST("/payments/webhook", paymentHandler.HandleWebhook)
		apiV1.POST("/disbursements/webhook", disbursementHandler.HandleWebhook)

		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.RefreshToken)
		}

		protected := apiV1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			protected.GET("/auth/me", authHandler.GetMe)

			agentGroup := protected.Group("/agents")
			agentGroup.Use(middleware.RequireRoles("agent", "super_admin"))
			{
				agentGroup.GET("/dashboard", agentHandler.GetDashboard)
			}

			adminGroup := protected.Group("/admin")
			adminGroup.Use(middleware.RequireRoles("super_admin"))
			{
				adminGroup.GET("/agents", adminHandler.GetAllAgents)
				adminGroup.GET("/genealogy/tree", adminHandler.GetGenealogyTree)
				adminGroup.PATCH("/agents/:id/verify-umrah", disbursementHandler.VerifyUmrahStatus)
			}

			txGroup := protected.Group("/transactions")
			{
				txGroup.POST("/dp", transactionHandler.CreateDP)
				txGroup.POST("/simulate-payment", transactionHandler.SimulatePayment)
				txGroup.GET("/:id/breakdown", transactionHandler.GetBreakdown)
				txGroup.GET("/preview-split", transactionHandler.PreviewSplit)
			}

			paymentGroup := protected.Group("/payments")
			{
				paymentGroup.POST("/va", paymentHandler.CreateVAPayment)
				paymentGroup.POST("/qris", paymentHandler.CreateQRISPayment)
				paymentGroup.POST("/manual-confirm", paymentHandler.SubmitManualConfirm)
			}

			disbursementGroup := protected.Group("/disbursements")
			{
				disbursementGroup.POST("/withdraw", middleware.RequireUmrahCompleted(), disbursementHandler.RequestWithdraw)
				disbursementGroup.POST("/convert-to-savings", disbursementHandler.ConvertToSavings)
				disbursementGroup.GET("/history", disbursementHandler.GetHistory)
			}

			adminNotificationGroup := protected.Group("/admin/notifications")
			{
				adminNotificationGroup.GET("", middleware.RequireRoles("finance", "super_admin"), notificationHandler.ListLogs)
				adminNotificationGroup.POST("/test", middleware.RequireRoles("super_admin"), notificationHandler.SendTestNotification)
			}
		}
	}

	return router, cfg, dbInstance.DB, notificationService
}

// TestNotification_1_AsyncWorkerPoolAndDualChannelDispatch verifies that enqueued WA & Email jobs
// are processed asynchronously by the worker pool and persisted in notification_logs with status 'sent'.
func TestNotification_1_AsyncWorkerPoolAndDualChannelDispatch(t *testing.T) {
	_, _, db, notifSvc := setupNotificationTestEngine(t)

	marker := uuid.New().String()[:8]
	waPhone := fmt.Sprintf("08199%s", marker)
	emailAddr := fmt.Sprintf("notif_qa_%s@anidartest.com", marker)

	notifSvc.Enqueue(domain.NotificationJob{
		Channel:       domain.NotificationChannelWhatsApp,
		Recipient:     waPhone,
		RecipientName: "Ustadz QA",
		EventType:     domain.EventUjrohCredited,
		Metadata: map[string]interface{}{
			"amount":           250000.0,
			"generation_level": 1,
			"invoice_no":       "INV-TEST-" + marker,
		},
	})

	notifSvc.Enqueue(domain.NotificationJob{
		Channel:       domain.NotificationChannelEmail,
		Recipient:     emailAddr,
		RecipientName: "Jamaah QA",
		EventType:     domain.EventPaymentSettled,
		Metadata: map[string]interface{}{
			"invoice_no":      "INV-TEST-" + marker,
			"amount":          1000000.0,
			"savings_account": "SAV-100999999",
		},
	})

	if !notifSvc.FlushAndWait(5 * time.Second) {
		t.Fatal("Timeout waiting for notification worker pool to flush jobs")
	}

	var waLog domain.NotificationLog
	if err := db.Where("recipient = ? AND channel = ?", waPhone, domain.NotificationChannelWhatsApp).
		First(&waLog).Error; err != nil {
		t.Fatalf("Expected WhatsApp notification log in DB, got error: %v", err)
	}
	if waLog.Status != domain.NotificationStatusSent || waLog.SentAt == nil {
		t.Fatalf("Expected WA log status 'sent' with sent_at, got status=%s, sent_at=%v", waLog.Status, waLog.SentAt)
	}
	if !strings.Contains(string(waLog.Payload), "Alhamdulillah, Ujroh") {
		t.Fatalf("Expected WA JSONB payload to contain Ujroh template, got: %s", string(waLog.Payload))
	}

	var emailLog domain.NotificationLog
	if err := db.Where("recipient = ? AND channel = ?", emailAddr, domain.NotificationChannelEmail).
		First(&emailLog).Error; err != nil {
		t.Fatalf("Expected Email notification log in DB, got error: %v", err)
	}
	if emailLog.Status != domain.NotificationStatusSent || emailLog.SentAt == nil {
		t.Fatalf("Expected Email log status 'sent' with sent_at, got status=%s", emailLog.Status)
	}
	if !strings.Contains(string(emailLog.Payload), "Wakalah bil Ujrah") {
		t.Fatalf("Expected Email JSONB payload to contain Akad Wakalah bil Ujrah, got: %s", string(emailLog.Payload))
	}
}

// TestNotification_2_EndToEndUjrohAlertTrigger verifies that settling a Rp 1.000.000 DP payment
// automatically triggers payment.settled (Email e-Kwitansi) and commission.ujroh_credited (WA Ujroh Alert to upline).
func TestNotification_2_EndToEndUjrohAlertTrigger(t *testing.T) {
	router, _, db, notifSvc := setupNotificationTestEngine(t)

	// 1. Seed upline (G1) and buyer (downline of G1)
	uplineUser, uplineAgent := seedDisbursementTestAgent(t, db, "notif_g1", true, 0, "BSI")
	buyerUserID := uuid.New()
	buyerAgentID := uuid.New()
	buyerUser := domain.User{
		ID:           buyerUserID,
		Name:         "Mitra Pembeli DP",
		Email:        fmt.Sprintf("buyer_%s@anidartest.com", buyerAgentID.String()[:8]),
		Phone:        fmt.Sprintf("0813%s", buyerAgentID.String()[:8]),
		PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
		Role:         "agent",
		IsActive:     true,
	}
	if err := db.Create(&buyerUser).Error; err != nil {
		t.Fatalf("Failed to seed buyer user: %v", err)
	}
	buyerAgent := domain.Agent{
		ID:                buyerAgentID,
		UserID:            buyerUserID,
		UplineID:          &uplineAgent.ID,
		ReferralCode:      fmt.Sprintf("REF-BUY-%s", buyerAgentID.String()[:6]),
		RankCode:          domain.RankCNPB,
		HasCompletedUmrah: false,
		WalletBalance:     0,
		NIK:               fmt.Sprintf("3276%s", buyerAgentID.String()[:12]),
		BankName:          "BSI",
		BankAccountNumber: "7009876543",
		BankAccountHolder: buyerUser.Name,
		Status:            domain.AgentStatusActive,
	}
	if err := db.Create(&buyerAgent).Error; err != nil {
		t.Fatalf("Failed to seed buyer agent: %v", err)
	}

	buyerToken := getAuthToken(t, router, buyerUser.Email)

	// 2. Create DP Rp 1.000.000 transaction
	dpReqBody, _ := json.Marshal(domain.CreateTransactionRequest{
		PackageCode:    "DP-UMROH-1JT",
		PaymentMethod:  domain.PaymentMethodGatewayVA,
		PaymentChannel: "BSI_VA",
	})
	req1, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/dp", bytes.NewBuffer(dpReqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+buyerToken)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("Failed to create DP transaction: %d %s", w1.Code, w1.Body.String())
	}

	var dpResp struct {
		Data domain.TransactionResponse `json:"data"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &dpResp)

	// 3. Settle payment via simulate-payment
	simBody, _ := json.Marshal(domain.PaymentSimulationRequest{
		InvoiceNo:  dpResp.Data.InvoiceNo,
		PaidAmount: 1000000.00,
	})
	req2, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions/simulate-payment", bytes.NewBuffer(simBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+buyerToken)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("Failed to simulate payment: %d %s", w2.Code, w2.Body.String())
	}

	// 4. Wait for async worker pool
	if !notifSvc.FlushAndWait(5 * time.Second) {
		t.Fatal("Timeout waiting for notification worker pool")
	}

	// 5. Verify Email e-Kwitansi (payment.settled) for buyer
	var settledLog domain.NotificationLog
	if err := db.Where("recipient = ? AND event_type = ? AND channel = ?",
		buyerUser.Email, domain.EventPaymentSettled, domain.NotificationChannelEmail).
		First(&settledLog).Error; err != nil {
		t.Fatalf("Expected payment.settled Email log for buyer %s, got error: %v", buyerUser.Email, err)
	}
	if settledLog.Status != domain.NotificationStatusSent {
		t.Fatalf("Expected payment.settled status 'sent', got %s", settledLog.Status)
	}

	// 6. Verify WA Ujroh Alert (commission.ujroh_credited) for G1 upline
	var ujrohLog domain.NotificationLog
	if err := db.Where("recipient = ? AND event_type = ? AND channel = ?",
		uplineUser.Phone, domain.EventUjrohCredited, domain.NotificationChannelWhatsApp).
		First(&ujrohLog).Error; err != nil {
		t.Fatalf("Expected commission.ujroh_credited WA log for upline %s, got error: %v", uplineUser.Phone, err)
	}
	if ujrohLog.Status != domain.NotificationStatusSent {
		t.Fatalf("Expected ujroh alert status 'sent', got %s", ujrohLog.Status)
	}
	if !strings.Contains(string(ujrohLog.Payload), dpResp.Data.InvoiceNo) {
		t.Fatalf("Expected ujroh alert payload to reference invoice %s, got: %s", dpResp.Data.InvoiceNo, string(ujrohLog.Payload))
	}
}

// TestNotification_3_DisbursementNotificationTrigger verifies that a successful payout webhook
// automatically triggers a disbursement.success WhatsApp notification.
func TestNotification_3_DisbursementNotificationTrigger(t *testing.T) {
	router, cfg, db, notifSvc := setupNotificationTestEngine(t)

	user, _ := seedDisbursementTestAgent(t, db, "notif_disb", true, 500000.00, "BSI")
	token := getAuthToken(t, router, user.Email)

	// 1. Request withdrawal
	wdReqBody, _ := json.Marshal(domain.CreateWithdrawalRequest{
		Amount: 200000.00,
	})
	req1, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/withdraw", bytes.NewBuffer(wdReqBody))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+token)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("Expected 201 Created for withdrawal, got %d: %s", w1.Code, w1.Body.String())
	}

	var wdResp struct {
		Data domain.WithdrawalResponse `json:"data"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &wdResp)

	// 2. Send signed disbursement success webhook
	mac := hmac.New(sha512.New, []byte(cfg.Payment.WebhookSecret))
	mac.Write([]byte(fmt.Sprintf("%s:%s", wdResp.Data.WithdrawalNo, domain.WithdrawalStatusSuccess)))
	sig := hex.EncodeToString(mac.Sum(nil))

	cbPayload := domain.DisbursementWebhookPayload{
		WithdrawalNo:     wdResp.Data.WithdrawalNo,
		Status:           domain.WithdrawalStatusSuccess,
		GatewayReference: "DISB-GW-OK-001",
		Signature:        sig,
	}
	cbBody, _ := json.Marshal(cbPayload)
	req2, _ := http.NewRequest(http.MethodPost, "/api/v1/disbursements/webhook", bytes.NewBuffer(cbBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Disbursement-Signature", sig)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for disbursement webhook, got %d: %s", w2.Code, w2.Body.String())
	}

	if !notifSvc.FlushAndWait(5 * time.Second) {
		t.Fatal("Timeout waiting for notification worker pool")
	}

	var disbLog domain.NotificationLog
	if err := db.Where("recipient = ? AND event_type = ? AND channel = ?",
		user.Phone, domain.EventDisbursementSuccess, domain.NotificationChannelWhatsApp).
		First(&disbLog).Error; err != nil {
		t.Fatalf("Expected disbursement.success WA log for %s, got error: %v", user.Phone, err)
	}
	if disbLog.Status != domain.NotificationStatusSent {
		t.Fatalf("Expected disbursement.success status 'sent', got %s", disbLog.Status)
	}
	if !strings.Contains(string(disbLog.Payload), wdResp.Data.WithdrawalNo) {
		t.Fatalf("Expected disbursement payload to contain %s, got: %s", wdResp.Data.WithdrawalNo, string(disbLog.Payload))
	}
}

// TestNotification_4_AdminLogViewerAndRBACGuard verifies super_admin access to notification logs
// and test dispatch, while regular agents are rejected with 403 Forbidden.
func TestNotification_4_AdminLogViewerAndRBACGuard(t *testing.T) {
	router, _, db, notifSvc := setupNotificationTestEngine(t)

	adminToken := getAuthToken(t, router, "superadmin@anidartravel.com")
	agentUser, _ := seedDisbursementTestAgent(t, db, "notif_rbac", false, 0, "BSI")
	agentToken := getAuthToken(t, router, agentUser.Email)

	// 1. Super admin triggers test notification
	testReq, _ := json.Marshal(domain.SendTestNotificationRequest{
		Channel:       domain.NotificationChannelWhatsApp,
		Recipient:     "081200009999",
		RecipientName: "Admin QA",
		EventType:     domain.EventRegistrationWelcome,
		Message:       "Test notification RBAC QA",
	})
	reqAdminPost, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/notifications/test", bytes.NewBuffer(testReq))
	reqAdminPost.Header.Set("Content-Type", "application/json")
	reqAdminPost.Header.Set("Authorization", "Bearer "+adminToken)
	wAdminPost := httptest.NewRecorder()
	router.ServeHTTP(wAdminPost, reqAdminPost)
	if wAdminPost.Code != http.StatusAccepted {
		t.Fatalf("Expected 202 Accepted for super_admin test notification, got %d: %s", wAdminPost.Code, wAdminPost.Body.String())
	}

	notifSvc.FlushAndWait(5 * time.Second)

	// 2. Super admin views notification logs
	reqAdminGet, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/notifications?channel=whatsapp&status=sent", nil)
	reqAdminGet.Header.Set("Authorization", "Bearer "+adminToken)
	wAdminGet := httptest.NewRecorder()
	router.ServeHTTP(wAdminGet, reqAdminGet)
	if wAdminGet.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK for super_admin GET /admin/notifications, got %d: %s", wAdminGet.Code, wAdminGet.Body.String())
	}

	// 3. Regular agent is rejected with 403 Forbidden on GET /admin/notifications
	reqAgentGet, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/notifications", nil)
	reqAgentGet.Header.Set("Authorization", "Bearer "+agentToken)
	wAgentGet := httptest.NewRecorder()
	router.ServeHTTP(wAgentGet, reqAgentGet)
	if wAgentGet.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 Forbidden for regular agent GET /admin/notifications, got %d: %s", wAgentGet.Code, wAgentGet.Body.String())
	}

	// 4. Regular agent is rejected with 403 Forbidden on POST /admin/notifications/test
	reqAgentPost, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/notifications/test", bytes.NewBuffer(testReq))
	reqAgentPost.Header.Set("Content-Type", "application/json")
	reqAgentPost.Header.Set("Authorization", "Bearer "+agentToken)
	wAgentPost := httptest.NewRecorder()
	router.ServeHTTP(wAgentPost, reqAgentPost)
	if wAgentPost.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 Forbidden for regular agent POST /admin/notifications/test, got %d: %s", wAgentPost.Code, wAgentPost.Body.String())
	}
}
