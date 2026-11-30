package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"anidar-backend/internal/cache"
	"anidar-backend/internal/config"
	"anidar-backend/internal/database"
	httpDelivery "anidar-backend/internal/delivery/http"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupTestEngine(t *testing.T) (*gin.Engine, *config.Config) {
	router, cfg, _ := setupTestEngineWithDB(t)
	return router, cfg
}

func setupTestEngineWithDB(t *testing.T) (*gin.Engine, *config.Config, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	// Change working dir or load env safely (idempotent)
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

	// Ensure seed users have valid password hash
	validHash := "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK"
	dbInstance.DB.Exec("UPDATE users SET password_hash = ? WHERE email IN ('superadmin@anidartravel.com', 'finance@anidartravel.com', 'logistics@anidartravel.com', 'pusat@anidartravel.com')", validHash)

	userRepo := postgres.NewUserRepository(dbInstance.DB)
	agentRepo := postgres.NewAgentRepository(dbInstance.DB)
	txRepo := postgres.NewTransactionRepository(dbInstance.DB)
	commRepo := postgres.NewCommissionRepository(dbInstance.DB)
	withdrawalRepo := postgres.NewWithdrawalRepository(dbInstance.DB)
	shopRepo := postgres.NewShopRepository(dbInstance.DB)
	umrohPackageRepo := postgres.NewUmrohPackageRepository(dbInstance.DB)

	authService := service.NewAuthService(cfg, userRepo, agentRepo, dbInstance.DB)
	agentService := service.NewAgentService(cfg, agentRepo, userRepo)
	commissionService := service.NewCommissionService(cfg, txRepo, commRepo, agentRepo, userRepo, dbInstance.DB)
	paymentService := service.NewPaymentService(cfg, txRepo, commissionService, dbInstance.DB)
	disbursementService := service.NewDisbursementService(cfg, withdrawalRepo, agentRepo, commRepo, dbInstance.DB)
	shopService := service.NewShopService(shopRepo, dbInstance.DB)
	umrohPackageService := service.NewUmrohPackageService(umrohPackageRepo, dbInstance.DB)
	adminITService := service.NewAdminITService(dbInstance.DB)

	authHandler := httpDelivery.NewAuthHandler(authService)
	agentHandler := httpDelivery.NewAgentHandler(agentService)
	adminHandler := httpDelivery.NewAdminHandler(agentService)
	transactionHandler := httpDelivery.NewTransactionHandler(commissionService)
	paymentHandler := httpDelivery.NewPaymentHandler(paymentService)
	disbursementHandler := httpDelivery.NewDisbursementHandler(disbursementService)
	shopHandler := httpDelivery.NewShopHandler(shopService)
	umrohPackageHandler := httpDelivery.NewUmrohPackageHandler(umrohPackageService)
	adminITHandler := httpDelivery.NewAdminITHandler(adminITService)

	sessionStore := cache.NewInMemorySessionStore()
	middleware.SetDefaultSessionStore(sessionStore)
	authHandler.SetSessionStore(sessionStore)
	adminITHandler.SetSessionStore(sessionStore)
	t.Cleanup(func() {
		_ = sessionStore.Close()
		middleware.SetDefaultSessionStore(nil)
	})

	router := gin.New()
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.WAFMiddleware(dbInstance.DB))
	router.Use(middleware.ActivityLogMiddleware(dbInstance.DB))

	apiV1 := router.Group("/api/v1")
	{
		apiV1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})
		// Public Locale Detection (No JWT required)
		apiV1.GET("/public/locale", adminITHandler.GetPublicLocale)
		chatHandler := httpDelivery.NewChatHandler(sessionStore)
		apiV1.POST("/public/chat", chatHandler.PublicChat)
		apiV1.POST("/public/chatbot", chatHandler.PublicChat)
		// Public Webhook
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
			protected.PUT("/auth/profile", authHandler.UpdateProfile)
			protected.PUT("/auth/password", authHandler.ChangePassword)
			protected.POST("/auth/logout", authHandler.Logout)
			protected.GET("/rbac/my-menus", adminITHandler.GetMyMenus)
			protected.GET("/admin/online-users", middleware.RequireRoles("admin_it", "super_admin"), adminITHandler.GetOnlineUsers)

			agentGroup := protected.Group("/agents")
			agentGroup.Use(middleware.RequireRoles("agent", "super_admin"))
			{
				agentGroup.GET("/dashboard", agentHandler.GetDashboard)
				agentGroup.GET("/commissions/history", transactionHandler.GetAgentCommissionHistory)
			}

			adminCommissionGroup := protected.Group("/admin/commissions")
			adminCommissionGroup.Use(middleware.RequireRoles("super_admin", "finance"))
			{
				adminCommissionGroup.GET("/history", transactionHandler.GetAdminCommissionHistory)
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

			// Payment Gateway & Manual Confirmation Routes
			paymentGroup := protected.Group("/payments")
			{
				paymentGroup.POST("/va", paymentHandler.CreateVAPayment)
				paymentGroup.POST("/qris", paymentHandler.CreateQRISPayment)
				paymentGroup.POST("/manual-confirm", paymentHandler.SubmitManualConfirm)
			}

			// Admin Manual Payment Approval & Review (Finance & Super Admin ONLY)
			adminPaymentGroup := protected.Group("/admin/payments/manual")
			adminPaymentGroup.Use(middleware.RequireRoles("finance", "super_admin"))
			{
				adminPaymentGroup.GET("", paymentHandler.ListPendingManualConfirmations)
				adminPaymentGroup.POST("/:id/approve", paymentHandler.ApproveManualPayment)
				adminPaymentGroup.POST("/:id/reject", paymentHandler.RejectManualPayment)
			}

			// Automated 24/7 Disbursement Routes
			disbursementGroup := protected.Group("/disbursements")
			{
				disbursementGroup.POST("/withdraw", middleware.RequireUmrahCompleted(), disbursementHandler.RequestWithdraw)
				disbursementGroup.POST("/convert-to-savings", disbursementHandler.ConvertToSavings)
				disbursementGroup.GET("/history", disbursementHandler.GetHistory)
			}

			// Admin Disbursement Ledger (Finance & Super Admin ONLY)
			adminDisbursementGroup := protected.Group("/admin/disbursements")
			adminDisbursementGroup.Use(middleware.RequireRoles("finance", "super_admin"))
			{
				adminDisbursementGroup.GET("", disbursementHandler.ListAllDisbursements)
			}

			// Shop Perlengkapan Ibadah (E-Commerce Add-On) Routes
			shopGroup := protected.Group("/shop")
			{
				shopGroup.GET("/products", shopHandler.ListProducts)
				shopGroup.POST("/orders", shopHandler.CreateOrder)
				shopGroup.GET("/orders/my", shopHandler.GetMyOrders)
			}

			// Admin Shop Logistics Routes (Logistics & Super Admin ONLY)
			adminShopGroup := protected.Group("/admin/shop/orders")
			adminShopGroup.Use(middleware.RequireRoles("logistics", "super_admin"))
			{
				adminShopGroup.GET("", shopHandler.AdminListOrders)
				adminShopGroup.PATCH("/:id/shipping", shopHandler.AdminUpdateShipping)
			}

			// Umroh Packages & Bookings Routes
			packagesGroup := protected.Group("/packages")
			{
				packagesGroup.GET("", umrohPackageHandler.ListPackages)
				packagesGroup.POST("/book", umrohPackageHandler.CreateBooking)
				packagesGroup.GET("/bookings/my", umrohPackageHandler.GetMyBookings)
			}

			// Admin Umroh Packages & Bookings Routes
			adminPackagesGroup := protected.Group("/admin/packages")
			{
				adminPackagesGroup.POST("", middleware.RequireRoles("super_admin"), umrohPackageHandler.AdminCreatePackage)
				adminPackagesGroup.PUT("/:id", middleware.RequireRoles("super_admin"), umrohPackageHandler.AdminUpdatePackage)
				adminPackagesGroup.GET("/bookings", middleware.RequireRoles("super_admin", "finance"), umrohPackageHandler.AdminListBookings)
				adminPackagesGroup.PATCH("/bookings/:id/status", middleware.RequireRoles("super_admin", "finance"), umrohPackageHandler.AdminUpdateBookingStatus)
			}

			// Admin IT Operations Routes
			adminITGroup := protected.Group("/admin/it")
			adminITGroup.Use(middleware.RequireRoles("admin_it", "super_admin"))
			{
				adminITGroup.GET("/telemetry", adminITHandler.GetTelemetry)
				adminITGroup.GET("/activity-logs", adminITHandler.ListActivityLogs)
				adminITGroup.GET("/waf/events", adminITHandler.ListWafEvents)
				adminITGroup.GET("/waf/blocked-ips", adminITHandler.ListBlockedIPs)
				adminITGroup.POST("/waf/block-ip", adminITHandler.BlockIP)
				adminITGroup.POST("/waf/unblock-ip", adminITHandler.UnblockIP)
				adminITGroup.POST("/security/suspend-user", adminITHandler.SuspendUser)
				adminITGroup.POST("/security/unsuspend-user", adminITHandler.UnsuspendUser)
				adminITGroup.GET("/db/tables", adminITHandler.ListTables)
				adminITGroup.GET("/db/tables/:table", adminITHandler.GetTableRows)
				adminITGroup.POST("/db/tables/:table", adminITHandler.InsertRow)
				adminITGroup.PUT("/db/tables/:table/:id", adminITHandler.UpdateRow)
				adminITGroup.DELETE("/db/tables/:table/:id", adminITHandler.DeleteRow)
				adminITGroup.GET("/rbac", middleware.RequireStrictRoles("admin_it"), adminITHandler.GetRBACMatrix)
				adminITGroup.PUT("/rbac", middleware.RequireStrictRoles("admin_it"), adminITHandler.UpdateRBACMatrix)
			}
		}
	}

	t.Cleanup(func() {
		if sqlDB, err := dbInstance.DB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return router, cfg, dbInstance.DB
}

func TestCoreAuthAndRBAC(t *testing.T) {
	router, _ := setupTestEngine(t)

	// 1. TEST LOGIN SUPER ADMIN
	t.Run("Login Super Admin", func(t *testing.T) {
		loginPayload := map[string]string{
			"identifier": "superadmin@anidartravel.com",
			"password":   "Bismillah2026!",
		}
		body, _ := json.Marshal(loginPayload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for superadmin login, got %d: %s", w.Code, w.Body.String())
		}

		var resp utils.Response
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("Failed to parse response JSON: %v", err)
		}

		dataMap := resp.Data.(map[string]interface{})
		adminToken := dataMap["access_token"].(string)
		refreshToken := dataMap["refresh_token"].(string)

		if adminToken == "" || refreshToken == "" {
			t.Fatal("Expected access_token and refresh_token in response")
		}

		// 2. TEST GET /api/v1/auth/me WITH SUPER ADMIN TOKEN
		t.Run("Get Super Admin Profile (/auth/me)", func(t *testing.T) {
			meReq, _ := http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			meReq.Header.Set("Authorization", "Bearer "+adminToken)
			meW := httptest.NewRecorder()
			router.ServeHTTP(meW, meReq)

			if meW.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK for /auth/me, got %d: %s", meW.Code, meW.Body.String())
			}

			var meResp utils.Response
			_ = json.Unmarshal(meW.Body.Bytes(), &meResp)
			meData := meResp.Data.(map[string]interface{})
			if meData["role"] != "super_admin" {
				t.Fatalf("Expected role 'super_admin', got '%v'", meData["role"])
			}
			if meData["email"] != "superadmin@anidartravel.com" {
				t.Fatalf("Expected email 'superadmin@anidartravel.com', got '%v'", meData["email"])
			}
		})

		// 3. TEST GET /api/v1/admin/genealogy/tree WITH SUPER ADMIN TOKEN
		t.Run("Get Genealogy Tree (Super Admin)", func(t *testing.T) {
			treeReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/genealogy/tree", nil)
			treeReq.Header.Set("Authorization", "Bearer "+adminToken)
			treeW := httptest.NewRecorder()
			router.ServeHTTP(treeW, treeReq)

			if treeW.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK for /admin/genealogy/tree, got %d: %s", treeW.Code, treeW.Body.String())
			}
		})

		// 4. TEST TOKEN REFRESH
		t.Run("Refresh Token", func(t *testing.T) {
			refPayload := map[string]string{
				"refresh_token": refreshToken,
			}
			refBody, _ := json.Marshal(refPayload)
			refReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBuffer(refBody))
			refReq.Header.Set("Content-Type", "application/json")
			refW := httptest.NewRecorder()
			router.ServeHTTP(refW, refReq)

			if refW.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK for token refresh, got %d: %s", refW.Code, refW.Body.String())
			}
		})
	})

	// 5. TEST REGISTER NEW AGENT WITH REFERRAL 'ANIDAR-PUSAT'
	t.Run("Register New Agent with ANIDAR-PUSAT Referral", func(t *testing.T) {
		uniqueSuffix := time.Now().UnixNano() % 1000000000
		nik := fmt.Sprintf("3201%012d", uniqueSuffix)
		email := fmt.Sprintf("mitra%d@test.com", uniqueSuffix)
		phone := fmt.Sprintf("0812%08d", uniqueSuffix%100000000)

		regPayload := domain.RegisterRequest{
			Name:              "Mitra Uji Syiar",
			Email:             email,
			Phone:             phone,
			Password:          "MitraBerkah2026!",
			NIK:               nik,
			ReferralCode:      "ANIDAR-PUSAT",
			BankName:          "Bank Syariah Indonesia",
			BankAccountNumber: "7123456789",
			BankAccountHolder: "Mitra Uji Syiar",
		}

		body, _ := json.Marshal(regPayload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created for register, got %d: %s", w.Code, w.Body.String())
		}

		var regResp utils.Response
		_ = json.Unmarshal(w.Body.Bytes(), &regResp)
		dataMap := regResp.Data.(map[string]interface{})
		agentToken := dataMap["access_token"].(string)

		// 6. TEST AGENT DASHBOARD (BLIND TREE POLICY)
		t.Run("Agent Dashboard (Blind Tree)", func(t *testing.T) {
			dashReq, _ := http.NewRequest(http.MethodGet, "/api/v1/agents/dashboard", nil)
			dashReq.Header.Set("Authorization", "Bearer "+agentToken)
			dashW := httptest.NewRecorder()
			router.ServeHTTP(dashW, dashReq)

			if dashW.Code != http.StatusOK {
				t.Fatalf("Expected 200 OK for agent dashboard, got %d: %s", dashW.Code, dashW.Body.String())
			}

			var dashResp utils.Response
			_ = json.Unmarshal(dashW.Body.Bytes(), &dashResp)
			dashData := dashResp.Data.(map[string]interface{})

			if dashData["referral_code"] == "" {
				t.Fatal("Expected referral_code on dashboard")
			}
			// Notice that Blind Tree Policy prohibits returning downline tree
			if _, hasTree := dashData["downlines"]; hasTree {
				t.Fatal("Violation of Blind Tree Policy: downlines tree exposed to agent dashboard!")
			}
		})

		// 7. TEST RBAC GUARD: AGENT ATTEMPTING ADMIN ENDPOINT (SHOULD BE 403 FORBIDDEN)
		t.Run("RBAC Guard: Agent Forbidden on Admin Route", func(t *testing.T) {
			adminReq, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/genealogy/tree", nil)
			adminReq.Header.Set("Authorization", "Bearer "+agentToken)
			adminW := httptest.NewRecorder()
			router.ServeHTTP(adminW, adminReq)

			if adminW.Code != http.StatusForbidden {
				t.Fatalf("Expected 403 Forbidden for agent accessing admin genealogy tree, got %d: %s", adminW.Code, adminW.Body.String())
			}
		})
	})
}
