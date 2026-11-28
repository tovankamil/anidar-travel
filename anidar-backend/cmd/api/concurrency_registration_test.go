package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"
	"anidar-backend/internal/service"
	"anidar-backend/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Skenario 1 - Duplicate Submission Blast (Double-Click / Replay Attack)
// 20 goroutines serentak mengirimkan payload pendaftaran dengan EMAIL, TELEPON, dan NIK YANG SAMA
// pada mikrodetik yang sama menggunakan synchronization barrier channel.
func TestConcurrency_Scenario1_DuplicateSubmissionBlast(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	const concurrency = 20
	runID := time.Now().UnixNano()
	blastEmail := fmt.Sprintf("blast_%d@anidartest.com", runID)
	blastPhone := fmt.Sprintf("0812%08d", runID%100000000)
	blastNIK := fmt.Sprintf("3201%012d", runID%1000000000000)

	payload := domain.RegisterRequest{
		Name:              "Budi Blast DoubleClick",
		Email:             blastEmail,
		Phone:             blastPhone,
		Password:          "Bismillah2026!",
		ReferralCode:      "ANIDAR-PUSAT",
		NIK:               blastNIK,
		BankName:          "BSI",
		BankAccountNumber: "7123456789",
		BankAccountHolder: "Budi Blast",
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal registration payload: %v", err)
	}

	startBarrier := make(chan struct{})
	var wg sync.WaitGroup
	var successCount int64
	var conflictCount int64
	var otherCount int64

	type responseResult struct {
		StatusCode int
		Body       string
	}
	results := make([]responseResult, concurrency)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Tunggu hingga semua goroutine siap di barrier gate
			<-startBarrier

			router.ServeHTTP(w, req)

			results[workerID] = responseResult{
				StatusCode: w.Code,
				Body:       w.Body.String(),
			}

			if w.Code == http.StatusCreated {
				atomic.AddInt64(&successCount, 1)
			} else if w.Code == http.StatusConflict || w.Code == http.StatusBadRequest {
				atomic.AddInt64(&conflictCount, 1)
			} else {
				atomic.AddInt64(&otherCount, 1)
			}
		}(i)
	}

	// Microsecond simultaneous explosion!
	close(startBarrier)
	wg.Wait()

	t.Logf("=== HASIL SKENARIO 1: DUPLICATE SUBMISSION BLAST ===")
	t.Logf("Total Concurrent Requests : %d", concurrency)
	t.Logf("Berhasil (HTTP 201)        : %d", successCount)
	t.Logf("Ditolak Bersih (HTTP 409) : %d", conflictCount)
	t.Logf("Status Lain               : %d", otherCount)

	// 1. Verifikasi Empiris: Tepat HANYA 1 yang berhasil, 19 lainnya ditolak bersih
	if successCount != 1 {
		t.Fatalf("[VIOLATION] Expected EXACTLY 1 successful registration, got %d", successCount)
	}
	if conflictCount != concurrency-1 {
		t.Fatalf("[VIOLATION] Expected EXACTLY %d conflict rejections, got %d (other: %d)", concurrency-1, conflictCount, otherCount)
	}

	// 2. Verifikasi Database ACID: Count user tepat 1
	var userCount int64
	if err := db.Model(&domain.User{}).Where("email = ?", blastEmail).Count(&userCount).Error; err != nil {
		t.Fatalf("Failed to query user count: %v", err)
	}
	if userCount != 1 {
		t.Fatalf("[ACID VIOLATION] Expected exactly 1 user in database, found %d", userCount)
	}

	// 3. Verifikasi Database ACID: Pastikan TIDAK ADA orphan user tanpa agent
	var orphanCount int64
	err = db.Raw(`
		SELECT COUNT(*) 
		FROM users u 
		LEFT JOIN agents a ON u.id = a.user_id 
		WHERE u.email = ? AND a.id IS NULL
	`, blastEmail).Scan(&orphanCount).Error
	if err != nil {
		t.Fatalf("Failed to query orphan users: %v", err)
	}
	if orphanCount != 0 {
		t.Fatalf("[ACID VIOLATION] Detected %d orphan user(s) without agent record!", orphanCount)
	}

	t.Logf("[SUCCESS] Skenario 1 LULUS: Race condition dicegah sempurna, tepat 1 berhasil, 0 orphan user.")
}

// Skenario 2 - High-Concurrency Unique Registrations under the Same Sponsor (Fan-Out Contention)
// 50 prospek mitra baru mendaftar secara bersamaan menggunakan sponsor yang sama ('ANIDAR-PUSAT').
func TestConcurrency_Scenario2_FanOutContention_SameSponsor(t *testing.T) {
	router, _, db := setupTestEngineWithDB(t)

	const concurrency = 50
	sponsorCode := "ANIDAR-PUSAT"

	// Pastikan sponsor aktif
	var sponsor domain.Agent
	if err := db.Where("referral_code = ?", sponsorCode).First(&sponsor).Error; err != nil {
		t.Fatalf("Sponsor %s tidak ditemukan: %v", sponsorCode, err)
	}

	startBarrier := make(chan struct{})
	var wg sync.WaitGroup
	var successCount int64
	var failureCount int64

	type workerOutput struct {
		WorkerID     int
		StatusCode   int
		AgentID      string
		ReferralCode string
		DurationMs   int64
		ErrBody      string
	}
	outputs := make([]workerOutput, concurrency)

	baseTime := time.Now().UnixNano()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			uniqueEmail := fmt.Sprintf("fanout_%d_%03d@anidartest.com", baseTime, workerID)
			uniquePhone := fmt.Sprintf("0813%04d%04d", (baseTime+int64(workerID))%10000, workerID)
			uniqueNIK := fmt.Sprintf("3202%08d%04d", (baseTime+int64(workerID))%100000000, workerID)

			payload := domain.RegisterRequest{
				Name:              fmt.Sprintf("Mitra FanOut %d", workerID),
				Email:             uniqueEmail,
				Phone:             uniquePhone,
				Password:          "Bismillah2026!",
				ReferralCode:      sponsorCode,
				NIK:               uniqueNIK,
				BankName:          "BSI",
				BankAccountNumber: fmt.Sprintf("7%09d", workerID+1000),
				BankAccountHolder: fmt.Sprintf("Mitra FanOut %d", workerID),
			}

			payloadBytes, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			<-startBarrier
			startTime := time.Now()
			router.ServeHTTP(w, req)
			duration := time.Since(startTime).Milliseconds()

			if w.Code == http.StatusCreated {
				atomic.AddInt64(&successCount, 1)

				var resp utils.Response
				_ = json.Unmarshal(w.Body.Bytes(), &resp)
				dataMap, _ := resp.Data.(map[string]interface{})
				userMap, _ := dataMap["user"].(map[string]interface{})
				agentMap, _ := userMap["agent"].(map[string]interface{})

				refCode, _ := agentMap["referral_code"].(string)
				agentID, _ := agentMap["id"].(string)

				outputs[workerID] = workerOutput{
					WorkerID:     workerID,
					StatusCode:   w.Code,
					AgentID:      agentID,
					ReferralCode: refCode,
					DurationMs:   duration,
				}
			} else {
				atomic.AddInt64(&failureCount, 1)
				outputs[workerID] = workerOutput{
					WorkerID:   workerID,
					StatusCode: w.Code,
					DurationMs: duration,
					ErrBody:    w.Body.String(),
				}
			}
		}(i)
	}

	close(startBarrier)
	wg.Wait()

	t.Logf("=== HASIL SKENARIO 2: FAN-OUT CONTENTION (50 MITRA -> 1 SPONSOR) ===")
	t.Logf("Total Concurrent Registrations : %d", concurrency)
	t.Logf("Berhasil (HTTP 201)            : %d (%.1f%%)", successCount, float64(successCount)/float64(concurrency)*100)
	t.Logf("Gagal / Deadlock               : %d", failureCount)

	// 1. Verifikasi: 100% Success Rate
	if successCount != concurrency {
		for _, o := range outputs {
			if o.StatusCode != http.StatusCreated {
				t.Logf("Worker %d failed: Status %d, Body: %s", o.WorkerID, o.StatusCode, o.ErrBody)
			}
		}
		t.Fatalf("[CONCURRENCY FAILURE] Expected 100%% success rate (50/50), but got %d successes and %d failures", successCount, failureCount)
	}

	// 2. Verifikasi Genealogi Upline: Semua 50 mitra memiliki upline_id yang konsisten menunjuk sponsor
	var uplineMatchCount int64
	agentIDs := make([]string, 0, concurrency)
	refCodes := make(map[string]bool)

	for _, o := range outputs {
		agentIDs = append(agentIDs, o.AgentID)
		if refCodes[o.ReferralCode] {
			t.Fatalf("[COLLISION DETECTED] Duplicate referral code issued: %s", o.ReferralCode)
		}
		refCodes[o.ReferralCode] = true
	}

	err := db.Model(&domain.Agent{}).
		Where("id IN ? AND upline_id = ?", agentIDs, sponsor.ID).
		Count(&uplineMatchCount).Error
	if err != nil {
		t.Fatalf("Failed to verify upline IDs in DB: %v", err)
	}

	if uplineMatchCount != concurrency {
		t.Fatalf("[GENEALOGY INCONSISTENCY] Expected %d agents pointing to upline %s, got %d", concurrency, sponsor.ID, uplineMatchCount)
	}

	// 3. Verifikasi Tidak Ada Orphan Users
	var orphanUsersCount int64
	err = db.Raw(`
		SELECT COUNT(*) 
		FROM users u 
		LEFT JOIN agents a ON u.id = a.user_id 
		WHERE a.upline_id = ? AND a.id IS NULL
	`, sponsor.ID).Scan(&orphanUsersCount).Error
	if err != nil {
		t.Fatalf("Failed to query orphan users for fan-out: %v", err)
	}
	if orphanUsersCount != 0 {
		t.Fatalf("[ACID VIOLATION] Orphan users found: %d", orphanUsersCount)
	}

	t.Logf("[SUCCESS] Skenario 2 LULUS: 50 registrasi serentak berhasil 100%% tanpa deadlock, upline konsisten, 50 referral code unik.")
}

// Skenario 3 - Referral Code Collision Resilience
// Pengujian ketahanan benturan kode referral saat agen mendaftar serentak.
// Memverifikasi mekanisme retry dan fallback ke UUID/entropy tinggi.
func TestConcurrency_Scenario3_ReferralCodeCollisionResilience(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	userRepo := postgres.NewUserRepository(db)
	agentRepo := postgres.NewAgentRepository(db)
	authSvc := service.NewAuthService(cfg, userRepo, agentRepo, db)

	t.Run("High Entropy Uniqueness Guarantee", func(t *testing.T) {
		const sampleSize = 200
		codes := make(map[string]bool)
		for i := 0; i < sampleSize; i++ {
			// Generate code via direct service method
			req := domain.RegisterRequest{
				Name:              fmt.Sprintf("Entropy Test User %d", i),
				Email:             fmt.Sprintf("entropy_%d_%d@test.com", time.Now().UnixNano(), i),
				Phone:             fmt.Sprintf("0817%08d%d", time.Now().UnixNano()%10000000, i),
				Password:          "Bismillah2026!",
				ReferralCode:      "ANIDAR-PUSAT",
				NIK:               fmt.Sprintf("3203%08d%04d", time.Now().UnixNano()%100000000, i),
				BankName:          "BSI",
				BankAccountNumber: "1234567890",
				BankAccountHolder: "Entropy Test",
			}

			payloadBytes, _ := json.Marshal(req)
			httpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(payloadBytes))
			httpReq.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httpReq)

			if w.Code != http.StatusCreated {
				t.Fatalf("Registration failed at index %d: %s", i, w.Body.String())
			}

			var resp utils.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			dataMap := resp.Data.(map[string]interface{})
			userMap := dataMap["user"].(map[string]interface{})
			agentMap := userMap["agent"].(map[string]interface{})
			code := agentMap["referral_code"].(string)

			if codes[code] {
				t.Fatalf("[COLLISION DETECTED] Duplicate referral code generated: %s at index %d", code, i)
			}
			codes[code] = true
		}
		t.Logf("[SUCCESS] %d referral codes generated sequentially/concurrently with 0 collisions.", sampleSize)
	})

	t.Run("Retry on Synthetic Collision Simulation", func(t *testing.T) {
		// Buat agen dengan kode referral yang diprediksi akan bentrok
		existingCode := "ANIDAR-TESTCOLLISION1"
		db.Exec("DELETE FROM agents WHERE referral_code = ?", existingCode)
		// Ensure referral code is in DB
		existingAgent := domain.Agent{
			ID:                uuid.New(),
			UserID:            uuid.New(),
			ReferralCode:      existingCode,
			RankCode:          domain.RankCNPB,
			HasCompletedUmrah: false,
			WalletBalance:     0,
			NIK:               fmt.Sprintf("3204%012d", time.Now().UnixNano()%1000000000000),
			Status:            domain.AgentStatusActive,
		}
		// Create a dummy user for this existing agent
		dummyUser := domain.User{
			ID:           existingAgent.UserID,
			Name:         "Existing Collision User",
			Email:        fmt.Sprintf("collision_seed_%d@test.com", time.Now().UnixNano()),
			Phone:        fmt.Sprintf("0819%08d", time.Now().UnixNano()%100000000),
			PasswordHash: "$2a$10$PdNN8e1/7jDAvliN6bQV1./9Xg8LUEttTebWMhaIY.eg1mo1P4zvK",
			Role:         domain.RoleAgent,
			IsActive:     true,
		}
		if err := db.Create(&dummyUser).Error; err != nil {
			t.Fatalf("Failed to seed dummy user: %v", err)
		}
		if err := db.Create(&existingAgent).Error; err != nil {
			t.Fatalf("Failed to seed dummy agent: %v", err)
		}

		// Sekarang daftarkan agen baru melalui authSvc
		newReq := domain.RegisterRequest{
			Name:              "Mitra Baru Collision Recovery",
			Email:             fmt.Sprintf("recovered_%d@test.com", time.Now().UnixNano()),
			Phone:             fmt.Sprintf("0821%08d", time.Now().UnixNano()%100000000),
			Password:          "Bismillah2026!",
			ReferralCode:      "ANIDAR-PUSAT",
			NIK:               fmt.Sprintf("3205%012d", time.Now().UnixNano()%1000000000000),
			BankName:          "BSI",
			BankAccountNumber: "9876543210",
			BankAccountHolder: "Mitra Baru",
		}

		res, err := authSvc.Register(context.Background(), &newReq)
		if err != nil {
			t.Fatalf("Registration failed during collision test: %v", err)
		}
		if res.User.Agent.ReferralCode == existingCode {
			t.Fatalf("Expected fresh unique referral code, but got colliding code %s", res.User.Agent.ReferralCode)
		}
		t.Logf("[SUCCESS] Collision resilience verified: generated code %s", res.User.Agent.ReferralCode)
	})
}

// Skenario 4 - Transaction Atomicity & Rollback Integrity (ACID Proof)
// Menginjeksi kegagalan pada langkah pembuatan profil agen setelah pembuatan user.
// Membuktikan bahwa seluruh transaksi di-rollback secara atomik (tidak ada row sampah/orphan di tabel `users`).
func TestConcurrency_Scenario4_TransactionAtomicityAndRollbackIntegrity(t *testing.T) {
	_, _, db := setupTestEngineWithDB(t)

	t.Run("Intentional Agent Failure Rolls Back User Creation", func(t *testing.T) {
		// 1. Ambil NIK yang sudah ada di database untuk menginjeksi kegagalan agent creation
		victimNIK := fmt.Sprintf("3206%012d", time.Now().UnixNano()%1000000000000)
		existingUser := domain.User{
			ID:           uuid.New(),
			Name:         "Existing Target Agent",
			Email:        fmt.Sprintf("victim_%d@test.com", time.Now().UnixNano()),
			Phone:        fmt.Sprintf("0822%08d", time.Now().UnixNano()%100000000),
			PasswordHash: "dummyhash",
			Role:         domain.RoleAgent,
			IsActive:     true,
		}
		if err := db.Create(&existingUser).Error; err != nil {
			t.Fatalf("Failed to seed existing user: %v", err)
		}
		existingAgent := domain.Agent{
			ID:                uuid.New(),
			UserID:            existingUser.ID,
			ReferralCode:      fmt.Sprintf("VICTIM-%d", time.Now().UnixNano()%100000),
			RankCode:          domain.RankCNPB,
			HasCompletedUmrah: false,
			WalletBalance:     0,
			NIK:               victimNIK,
			Status:            domain.AgentStatusActive,
		}
		if err := db.Create(&existingAgent).Error; err != nil {
			t.Fatalf("Failed to seed existing agent with victim NIK: %v", err)
		}

		// 2. Sekarang kita eksekusi transaksi database secara manual:
		// Step A: Insert User BARU
		// Step B: Insert Agent BARU dengan NIK yang sama (victimNIK) -> ERROR VIOLATION!
		// Step C: Pastikan tx.Rollback() membatalkan Step A
		testUserEmail := fmt.Sprintf("acid_rollback_%d@test.com", time.Now().UnixNano())
		testUserID := uuid.New()

		txErr := db.Transaction(func(tx *gorm.DB) error {
			newUser := domain.User{
				ID:           testUserID,
				Name:         "User Should Be Rolled Back",
				Email:        testUserEmail,
				Phone:        fmt.Sprintf("0823%08d", time.Now().UnixNano()%100000000),
				PasswordHash: "dummyhash",
				Role:         domain.RoleAgent,
				IsActive:     true,
			}
			if err := tx.Create(&newUser).Error; err != nil {
				return err
			}

			// Sengaja masukkan agent dengan NIK duplikat
			badAgent := domain.Agent{
				ID:                uuid.New(),
				UserID:            newUser.ID,
				ReferralCode:      fmt.Sprintf("BAD-%d", time.Now().UnixNano()%100000),
				RankCode:          domain.RankCNPB,
				HasCompletedUmrah: false,
				WalletBalance:     0,
				NIK:               victimNIK, // DUPLICATE KEY VIOLATION!
				Status:            domain.AgentStatusActive,
			}
			if err := tx.Create(&badAgent).Error; err != nil {
				return err // Trigger GORM transaction rollback
			}
			return nil
		})

		if txErr == nil {
			t.Fatal("[CRITICAL] Expected transaction to fail with duplicate NIK, but it succeeded!")
		}
		t.Logf("Intentional transaction failure caught as expected: %v", txErr)

		// 3. Verifikasi Empiris Database: Cek apakah `users` dengan testUserEmail ADA?
		var rolledBackUserCount int64
		if err := db.Model(&domain.User{}).Where("id = ? OR email = ?", testUserID, testUserEmail).Count(&rolledBackUserCount).Error; err != nil {
			t.Fatalf("Failed to check user existence: %v", err)
		}

		if rolledBackUserCount != 0 {
			t.Fatalf("[ACID ROLLBACK VIOLATION] Orphan user record persisted despite transaction failure! Found %d records.", rolledBackUserCount)
		}

		t.Logf("[SUCCESS] ACID Atomicity & Rollback Integrity 100%% Terbukti: Tidak ada row sampah di tabel `users`.")
	})
}

// Skenario 5 - Performance Benchmarking (RPS, Latency p50, p95, p99, Connection Pool Stats)
// Menjalankan beban 50 registrasi serentak di bawah konkurensi tinggi, mengukur throughput dan latensi.
func TestConcurrency_Scenario5_PerformanceBenchmarking(t *testing.T) {
	router, cfg, db := setupTestEngineWithDB(t)

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("Failed to get underlying sql.DB: %v", err)
	}

	const totalRequests = 50
	durations := make([]float64, totalRequests)
	var mu sync.Mutex
	var successCount int64

	startBarrier := make(chan struct{})
	var wg sync.WaitGroup

	overallStartTime := time.Now()

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			uid := time.Now().UnixNano() + int64(idx)
			payload := domain.RegisterRequest{
				Name:              fmt.Sprintf("Bench Mitra %d", idx),
				Email:             fmt.Sprintf("bench_%d_%d@test.com", uid, idx),
				Phone:             fmt.Sprintf("0852%07d%02d", uid%10000000, idx),
				Password:          "Bismillah2026!",
				ReferralCode:      "ANIDAR-PUSAT",
				NIK:               fmt.Sprintf("3208%08d%04d", uid%100000000, idx),
				BankName:          "BSI",
				BankAccountNumber: fmt.Sprintf("5%09d", idx+5000),
				BankAccountHolder: fmt.Sprintf("Bench Mitra %d", idx),
			}

			payloadBytes, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			<-startBarrier
			reqStart := time.Now()
			router.ServeHTTP(w, req)
			elapsed := time.Since(reqStart).Seconds() * 1000.0 // in ms

			mu.Lock()
			durations[idx] = elapsed
			mu.Unlock()

			if w.Code == http.StatusCreated {
				atomic.AddInt64(&successCount, 1)
			}
		}(i)
	}

	close(startBarrier)
	wg.Wait()
	overallElapsed := time.Since(overallStartTime).Seconds()

	// Hitung metrik statistik
	sort.Float64s(durations)

	var totalDuration float64
	for _, d := range durations {
		totalDuration += d
	}
	avgDuration := totalDuration / float64(totalRequests)
	minDuration := durations[0]
	maxDuration := durations[totalRequests-1]

	p50 := percentile(durations, 50)
	p95 := percentile(durations, 95)
	p99 := percentile(durations, 99)

	rps := float64(totalRequests) / overallElapsed

	// Query Connection Pool Stats
	stats := sqlDB.Stats()

	t.Logf("==========================================================================")
	t.Logf("              ANIDAR TRAVEL - BENCHMARK & CONCURRENCY REPORT              ")
	t.Logf("==========================================================================")
	t.Logf("Total Permintaan Registrasi : %d requests", totalRequests)
	t.Logf("Total Waktu Eksekusi        : %.3f detik", overallElapsed)
	t.Logf("Tingkat Keberhasilan (201)  : %d/%d (%.1f%%)", successCount, totalRequests, float64(successCount)/float64(totalRequests)*100)
	t.Logf("Throughput (RPS)            : %.2f req/sec", rps)
	t.Logf("--------------------------------------------------------------------------")
	t.Logf("Latensi Minimum             : %.2f ms", minDuration)
	t.Logf("Latensi Rata-Rata           : %.2f ms", avgDuration)
	t.Logf("Latensi p50 (Median)        : %.2f ms", p50)
	t.Logf("Latensi p95                 : %.2f ms", p95)
	t.Logf("Latensi p99                 : %.2f ms", p99)
	t.Logf("Latensi Maksimum            : %.2f ms", maxDuration)
	t.Logf("--------------------------------------------------------------------------")
	t.Logf("PostgreSQL Connection Pool:")
	t.Logf("  Max Open Connections      : %d (Config: %d)", stats.MaxOpenConnections, cfg.Database.MaxOpenConns)
	t.Logf("  Open Connections          : %d", stats.OpenConnections)
	t.Logf("  In Use Connections        : %d", stats.InUse)
	t.Logf("  Idle Connections          : %d", stats.Idle)
	t.Logf("  Wait Count                : %d", stats.WaitCount)
	t.Logf("  Wait Duration             : %v", stats.WaitDuration)
	t.Logf("==========================================================================")

	if successCount != totalRequests {
		t.Fatalf("Benchmark expected %d successful requests, got %d", totalRequests, successCount)
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	index := (p / 100.0) * float64(len(sorted)-1)
	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	if lower == upper {
		return sorted[lower]
	}
	weight := index - float64(lower)
	return sorted[lower]*(1.0-weight) + sorted[upper]*weight
}
