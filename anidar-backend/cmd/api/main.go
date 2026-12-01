package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"anidar-backend/internal/cache"
	"anidar-backend/internal/config"
	"anidar-backend/internal/database"
	httpDelivery "anidar-backend/internal/delivery/http"
	"anidar-backend/internal/middleware"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("==========================================================")
	log.Println("  ANIDAR TRAVEL SMART ECOSYSTEM - BACKEND INITIALIZING   ")
	log.Println("==========================================================")

	// 1. Load Configurations
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[-] Critical error loading config: %v", err)
	}

	// 2. Initialize Database Connection
	dbInstance, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Printf("[!] Warning: Database connection issue: %v", err)
		log.Println("[!] Please ensure PostgreSQL is running and credentials in .env are correct.")
	} else {
		defer func() {
			if err := dbInstance.Close(); err != nil {
				log.Printf("[-] Error closing database: %v", err)
			}
		}()

		var tableCount int64
		_ = dbInstance.DB.Raw(`
			SELECT count(*) 
			FROM information_schema.tables 
			WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
		`).Scan(&tableCount)
		log.Printf("[DATABASE] Active public tables count: %d", tableCount)
	}

	// 3. Initialize Repositories
	userRepo := postgres.NewUserRepository(dbInstance.DB)
	agentRepo := postgres.NewAgentRepository(dbInstance.DB)
	txRepo := postgres.NewTransactionRepository(dbInstance.DB)
	commRepo := postgres.NewCommissionRepository(dbInstance.DB)
	withdrawalRepo := postgres.NewWithdrawalRepository(dbInstance.DB)
	notificationRepo := postgres.NewNotificationRepository(dbInstance.DB)
	passportFraudRepo := postgres.NewPassportFraudRepository(dbInstance.DB)
	shopRepo := postgres.NewShopRepository(dbInstance.DB)
	umrohPackageRepo := postgres.NewUmrohPackageRepository(dbInstance.DB)

	// 4. Initialize Services
	notificationService := service.NewNotificationService(cfg, notificationRepo, nil, nil)
	notificationService.Start()
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := notificationService.Shutdown(shutdownCtx); err != nil {
			log.Printf("[-] Notification worker pool shutdown warning: %v", err)
		}
	}()

	passportFraudService := service.NewPassportFraudService(passportFraudRepo)

	authService := service.NewAuthService(cfg, userRepo, agentRepo, dbInstance.DB)
	authService.SetNotificationService(notificationService)
	authService.SetPassportFraudService(passportFraudService)
	agentService := service.NewAgentService(cfg, agentRepo, userRepo)
	commissionService := service.NewCommissionService(cfg, txRepo, commRepo, agentRepo, userRepo, dbInstance.DB)
	commissionService.SetNotificationService(notificationService)
	paymentService := service.NewPaymentService(cfg, txRepo, commissionService, dbInstance.DB)
	paymentService.SetNotificationService(notificationService)
	disbursementService := service.NewDisbursementService(cfg, withdrawalRepo, agentRepo, commRepo, dbInstance.DB)
	disbursementService.SetNotificationService(notificationService)
	shopService := service.NewShopService(shopRepo, dbInstance.DB)
	umrohPackageService := service.NewUmrohPackageService(umrohPackageRepo, dbInstance.DB)
	adminITService := service.NewAdminITService(dbInstance.DB)

	// 5. Initialize Redis Session Store & Delivery HTTP Handlers
	sessionStore := cache.NewSessionStore(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	defer sessionStore.Close()
	middleware.SetDefaultSessionStore(sessionStore)

	authHandler := httpDelivery.NewAuthHandler(authService)
	authHandler.SetSessionStore(sessionStore)
	agentHandler := httpDelivery.NewAgentHandler(agentService)
	adminHandler := httpDelivery.NewAdminHandler(agentService)
	transactionHandler := httpDelivery.NewTransactionHandler(commissionService)
	paymentHandler := httpDelivery.NewPaymentHandler(paymentService)
	midtransHandler := httpDelivery.NewMidtransHandler(cfg, dbInstance.DB, commissionService)
	disbursementHandler := httpDelivery.NewDisbursementHandler(disbursementService)
	notificationHandler := httpDelivery.NewNotificationHandler(notificationService)
	passportFraudHandler := httpDelivery.NewPassportFraudHandler(passportFraudService)
	shopHandler := httpDelivery.NewShopHandler(shopService)
	umrohPackageHandler := httpDelivery.NewUmrohPackageHandler(umrohPackageService)
	adminITHandler := httpDelivery.NewAdminITHandler(adminITService)
	adminITHandler.SetSessionStore(sessionStore)

	// 6. Setup Gin Router
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()
	router.Use(middleware.RequestIDAndStructuredLog())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.WAFMiddleware(dbInstance.DB))
	router.Use(middleware.ActivityLogMiddleware(dbInstance.DB))

	// 7. Base Diagnostic, Metrics & OpenAPI Docs Routes
	router.GET("/metrics", middleware.MetricsAccessGuard(cfg.JWT.Secret), middleware.MetricsHandler(dbInstance.DB))
	router.GET("/openapi.json", httpDelivery.ServeOpenAPISpec)
	router.GET("/docs", httpDelivery.ServeSwaggerUI)
	router.GET("/health", func(c *gin.Context) {
		dbStatus := "down"
		if dbInstance != nil {
			if sqlDB, err := dbInstance.DB.DB(); err == nil {
				if err := sqlDB.Ping(); err == nil {
					dbStatus = "up"
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"app":         cfg.Server.AppName,
			"environment": cfg.Server.Env,
			"timestamp":   time.Now().Format(time.RFC3339),
			"database": gin.H{
				"status": dbStatus,
				"name":   cfg.Database.Name,
				"host":   cfg.Database.Host,
			},
		})
	})

	// 8. Register API v1 Routes
	apiV1 := router.Group("/api/v1")
	{
		// Diagnostic & System summary
		apiV1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "pong",
				"system":  "Anidar Travel Smart Ecosystem Backend API",
				"version": "2.0.0-tahap2",
			})
		})

		apiV1.GET("/system/summary", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"business_rules": gin.H{
					"dp_keagenan":         cfg.Business.RegistrationDPAmount,
					"tabungan_virtual":    cfg.Business.SavingsAllocation,
					"plafon_merchandise":  cfg.Business.BaseMerchandiseAllocation,
					"cadangan_reward":     cfg.Business.RewardPoolAllocation,
					"ujroh_g1_sponsor":    cfg.Business.SponsorCommissionG1,
					"ujroh_g2":            cfg.Business.UplineCommissionG2,
					"ujroh_g3_base":       cfg.Business.UplineCommissionG3,
					"ujroh_g4_base":       cfg.Business.UplineCommissionG4,
					"ujroh_g5_base":       cfg.Business.UplineCommissionG5,
					"ujroh_upgrade_delta": cfg.Business.UplineUpgradeIncrement,
				},
				"architecture": gin.H{
					"uuid_standard": "UUID PRIMARY KEY DEFAULT gen_random_uuid()",
					"engine":        "Zero-Deficit Double Entry",
					"database":      "PostgreSQL 16+",
					"jwt_auth":      "Dual-Token (Access + Refresh)",
					"guard_tier":    "RBAC Multi-Level & Blind Tree Policy",
				},
			})
		})

		// Public Locale Detection (No JWT required)
		apiV1.GET("/public/locale", adminITHandler.GetPublicLocale)
		chatHandler := httpDelivery.NewChatHandler(sessionStore)
		apiV1.POST("/public/chat", chatHandler.PublicChat)
		apiV1.POST("/public/chatbot", chatHandler.PublicChat)

		// Public Payment Gateway Webhook Callback (Protected with HMAC-SHA512)
		apiV1.POST("/payments/webhook", paymentHandler.HandleWebhook)
		apiV1.POST("/payments/midtrans/notification", midtransHandler.WebhookNotification)
		// Public Disbursement Gateway Webhook Callback (Protected with HMAC-SHA512)
		apiV1.POST("/disbursements/webhook", disbursementHandler.HandleWebhook)

		// Public Auth Endpoints (Protected with Per-IP Rate Limiter)
		authRateLimiter := middleware.RateLimiter(20, time.Minute)
		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", authRateLimiter, authHandler.Register)
			authGroup.POST("/login", authRateLimiter, authHandler.Login)
			authGroup.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected Routes (Require valid JWT Bearer Token)
		idempotencyMw := middleware.IdempotencyKeyMiddleware(24 * time.Hour)
		protected := apiV1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			// Current user profile & Redis session logout
			protected.GET("/auth/me", authHandler.GetMe)
			protected.PUT("/auth/profile", authHandler.UpdateProfile)
			protected.PUT("/auth/password", authHandler.ChangePassword)
			protected.POST("/auth/logout", authHandler.Logout)

			// Dynamic RBAC menu permissions for authenticated user
			protected.GET("/rbac/my-menus", adminITHandler.GetMyMenus)

			// Live Online Mitra & User Presence (admin_it & super_admin)
			protected.GET("/admin/online-users", middleware.RequireRoles("admin_it", "super_admin"), adminITHandler.GetOnlineUsers)

			// Agent Routes (Protected for agent & super_admin)
			agentGroup := protected.Group("/agents")
			agentGroup.Use(middleware.RequireRoles("agent", "super_admin"))
			{
				agentGroup.GET("/dashboard", agentHandler.GetDashboard)
				agentGroup.GET("/commissions/history", transactionHandler.GetAgentCommissionHistory)
			}
			// Admin-Only Genealogy & Leaderboard (super_admin ONLY)
			protected.GET("/agents/direct-sponsors", middleware.RequireRoles("super_admin"), agentHandler.GetDirectSponsors)
			protected.GET("/agents/leaderboard", middleware.RequireRoles("super_admin"), agentHandler.GetLeaderboard)

			// Admin Commission History Route (Finance & Super Admin ONLY)
			adminCommissionGroup := protected.Group("/admin/commissions")
			adminCommissionGroup.Use(middleware.RequireRoles("super_admin", "finance"))
			{
				adminCommissionGroup.GET("/history", transactionHandler.GetAdminCommissionHistory)
				adminCommissionGroup.GET("/ledger", transactionHandler.GetAdminFinancialLedger)
			}

			// Admin Routes (Protected for super_admin ONLY)
			adminGroup := protected.Group("/admin")
			adminGroup.Use(middleware.RequireRoles("super_admin"))
			{
				adminGroup.GET("/agents", adminHandler.GetAllAgents)
				adminGroup.PUT("/agents/:id", adminHandler.UpdateAgentProfile)
				adminGroup.GET("/genealogy/tree", adminHandler.GetGenealogyTree)
				adminGroup.PATCH("/agents/:id/verify-umrah", disbursementHandler.VerifyUmrahStatus)
				adminGroup.GET("/fraud-logs", passportFraudHandler.ListFraudLogs)
				adminGroup.POST("/fraud-logs/:id/unblock", passportFraudHandler.UnblockDevice)
			}

			// Passport OCR (ICAO 9303 MRZ) Routes
			passportGroup := protected.Group("/passports")
			{
				passportGroup.POST("/parse-mrz", passportFraudHandler.ParseMRZ)
				passportGroup.GET("/my", passportFraudHandler.GetMyPassports)
			}

			// Transaction & Core Commission Engine Routes
			txGroup := protected.Group("/transactions")
			{
				txGroup.POST("/dp", idempotencyMw, transactionHandler.CreateDP)
				txGroup.POST("/simulate-payment", transactionHandler.SimulatePayment)
				txGroup.GET("/:id/breakdown", transactionHandler.GetBreakdown)
				txGroup.GET("/preview-split", transactionHandler.PreviewSplit)
			}

			// Payment Gateway & Manual Confirmation Routes
			paymentGroup := protected.Group("/payments")
			{
				paymentGroup.POST("/va", idempotencyMw, paymentHandler.CreateVAPayment)
				paymentGroup.POST("/qris", idempotencyMw, paymentHandler.CreateQRISPayment)
				paymentGroup.POST("/manual-confirm", paymentHandler.SubmitManualConfirm)
				paymentGroup.POST("/midtrans/snap", midtransHandler.CreateSnapToken)
				paymentGroup.POST("/midtrans/confirm", midtransHandler.ConfirmSandboxPayment)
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
				disbursementGroup.POST("/withdraw", idempotencyMw, middleware.RequireUmrahCompleted(), disbursementHandler.RequestWithdraw)
				disbursementGroup.POST("/convert-to-savings", idempotencyMw, disbursementHandler.ConvertToSavings)
				disbursementGroup.GET("/history", disbursementHandler.GetHistory)
			}

			// Admin Disbursement Ledger (Finance & Super Admin ONLY)
			adminDisbursementGroup := protected.Group("/admin/disbursements")
			adminDisbursementGroup.Use(middleware.RequireRoles("finance", "super_admin"))
			{
				adminDisbursementGroup.GET("", disbursementHandler.ListAllDisbursements)
				adminDisbursementGroup.PATCH("/:withdrawal_no/status", disbursementHandler.AdminUpdateWithdrawalStatus)
			}

			// Admin Notification Audit Logs & Test Dispatch
			adminNotificationGroup := protected.Group("/admin/notifications")
			{
				adminNotificationGroup.GET("", middleware.RequireRoles("finance", "super_admin"), notificationHandler.ListLogs)
				adminNotificationGroup.POST("/test", middleware.RequireRoles("super_admin"), notificationHandler.SendTestNotification)
			}

			// Shop Perlengkapan Ibadah (E-Commerce Add-On) Routes
			shopGroup := protected.Group("/shop")
			{
				shopGroup.GET("/products", shopHandler.ListProducts)
				shopGroup.POST("/orders", idempotencyMw, shopHandler.CreateOrder)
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
				packagesGroup.POST("/book", idempotencyMw, umrohPackageHandler.CreateBooking)
				packagesGroup.GET("/bookings/my", umrohPackageHandler.GetMyBookings)
				packagesGroup.POST("/bookings/:id/manual-invoice", umrohPackageHandler.CreateOrGetManualInvoice)
			}

			// Admin Umroh Packages & Bookings Routes
			adminPackagesGroup := protected.Group("/admin/packages")
			{
				adminPackagesGroup.POST("", middleware.RequireRoles("super_admin"), umrohPackageHandler.AdminCreatePackage)
				adminPackagesGroup.PUT("/:id", middleware.RequireRoles("super_admin"), umrohPackageHandler.AdminUpdatePackage)
				adminPackagesGroup.GET("/bookings", middleware.RequireRoles("super_admin", "finance"), umrohPackageHandler.AdminListBookings)
				adminPackagesGroup.PATCH("/bookings/:id/status", middleware.RequireRoles("super_admin", "finance"), umrohPackageHandler.AdminUpdateBookingStatus)
			}

			// Admin IT Operations, Telemetry, WAF, Activity Logs & Safe DB Explorer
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

	// Serve React SPA static build directly from Go (no Node.js runtime needed)
	if distDir := resolveFrontendDistDir(); distDir != "" {
		log.Printf("[SPA] Serving React frontend from: %s", distDir)
		indexFile := filepath.Join(distDir, "index.html")
		router.NoRoute(func(c *gin.Context) {
			reqPath := c.Request.URL.Path
			if strings.HasPrefix(reqPath, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Endpoint tidak ditemukan"})
				return
			}
			relPath := strings.TrimPrefix(filepath.Clean("/"+reqPath), string(filepath.Separator))
			if relPath != "" && relPath != "." {
				candidate := filepath.Join(distDir, relPath)
				if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
					c.File(candidate)
					return
				}
			}
			c.File(indexFile)
		})
	} else {
		log.Println("[SPA] Frontend dist directory not found; serving API-only mode")
	}

	// 9. Start HTTP Server with Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		log.Printf("[SERVER] Listening and serving HTTP on port %s (%s)", cfg.Server.Port, cfg.Server.AppURL)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[-] Listen error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[SERVER] Shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[-] Server forced to shutdown: %v", err)
	}

	log.Println("[SERVER] Server exited successfully.")
}

func resolveFrontendDistDir() string {
	candidates := []string{
		os.Getenv("FRONTEND_DIST_DIR"),
		"./frontend",
		"../frontend",
		"../anidar-frontend/dist",
		"./anidar-frontend/dist",
	}
	for _, dir := range candidates {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, "index.html")); err == nil && !info.IsDir() {
			abs, absErr := filepath.Abs(dir)
			if absErr == nil {
				return abs
			}
			return dir
		}
	}
	return ""
}
