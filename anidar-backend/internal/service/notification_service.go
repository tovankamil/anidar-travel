package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"anidar-backend/internal/config"
	"anidar-backend/internal/domain"
	"anidar-backend/internal/repository/postgres"

	"github.com/google/uuid"
)

const (
	defaultNotificationQueueSize   = 256
	defaultNotificationWorkerCount = 3
)

// WhatsAppSender defines the outbound WhatsApp transactional gateway adapter
type WhatsAppSender interface {
	SendWhatsApp(ctx context.Context, phone string, message string, metadata map[string]interface{}) error
}

// EmailSender defines the outbound Transactional Email (e-Kwitansi / Akad) adapter
type EmailSender interface {
	SendEmail(ctx context.Context, toEmail string, subject string, htmlBody string, textBody string, metadata map[string]interface{}) error
}

// SimulatedWhatsAppSender is a webhook-ready simulator for WhatsApp Business API
type SimulatedWhatsAppSender struct{}

func (s *SimulatedWhatsAppSender) SendWhatsApp(_ context.Context, phone string, message string, _ map[string]interface{}) error {
	log.Printf("[NOTIFY:WA] -> To: %s | Message: %s", phone, strings.ReplaceAll(message, "\n", " "))
	return nil
}

// SimulatedEmailSender is a webhook-ready simulator for Transactional SMTP/API Email
type SimulatedEmailSender struct{}

func (s *SimulatedEmailSender) SendEmail(_ context.Context, toEmail string, subject string, _ string, _ string, _ map[string]interface{}) error {
	log.Printf("[NOTIFY:EMAIL] -> To: %s | Subject: %s", toEmail, subject)
	return nil
}

// SMTPEmailSender sends real transactional emails from CS Anidar Travel when SMTP_HOST is configured.
type SMTPEmailSender struct {
	Host      string
	Port      string
	User      string
	Pass      string
	FromEmail string
	FromName  string
}

func (s *SMTPEmailSender) SendEmail(_ context.Context, toEmail, subject, htmlBody, textBody string, _ map[string]interface{}) error {
	addr := s.Host + ":" + s.Port
	fromName := s.FromName
	if fromName == "" {
		fromName = "CS Anidar Travel"
	}
	fromEmail := s.FromEmail
	if fromEmail == "" {
		fromEmail = "cs@anidartravel.com"
	}

	boundary := "ANIDAR-MIME-BOUNDARY-2026"
	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("From: %s <%s>\r\n", fromName, fromEmail))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", toEmail))
	msg.WriteString(fmt.Sprintf("Reply-To: %s\r\n", fromEmail))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary))

	if textBody != "" {
		msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		msg.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n\r\n")
		msg.WriteString(textBody + "\r\n\r\n")
	}
	if htmlBody != "" {
		msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		msg.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n")
		msg.WriteString(htmlBody + "\r\n\r\n")
	}
	msg.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	var auth smtp.Auth
	if s.User != "" && s.Pass != "" {
		auth = smtp.PlainAuth("", s.User, s.Pass, s.Host)
	}
	return smtp.SendMail(addr, auth, fromEmail, []string{toEmail}, []byte(msg.String()))
}

// NotificationService manages non-blocking dual-channel notifications via an async worker pool
type NotificationService interface {
	Start()
	Shutdown(ctx context.Context) error
	Enqueue(job domain.NotificationJob)
	FlushAndWait(timeout time.Duration) bool
	ListLogs(ctx context.Context, channel, eventType, status string, limit, offset int) ([]domain.NotificationLogResponse, error)
	SendTestNotification(ctx context.Context, req *domain.SendTestNotificationRequest) error
}

type notificationService struct {
	cfg         *config.Config
	repo        postgres.NotificationRepository
	waSender    WhatsAppSender
	emailSender EmailSender

	jobQueue    chan domain.NotificationJob
	workerCount int
	workerWG    sync.WaitGroup
	inFlightWG  sync.WaitGroup
	started     atomic.Bool
	closed      atomic.Bool
	mu          sync.RWMutex
	cancelFunc  context.CancelFunc
}

// NewNotificationService creates a NotificationService with default simulator adapters if nil
func NewNotificationService(
	cfg *config.Config,
	repo postgres.NotificationRepository,
	waSender WhatsAppSender,
	emailSender EmailSender,
) NotificationService {
	if waSender == nil {
		waSender = &SimulatedWhatsAppSender{}
	}
	if emailSender == nil {
		if smtpHost := strings.TrimSpace(os.Getenv("SMTP_HOST")); smtpHost != "" {
			port := strings.TrimSpace(os.Getenv("SMTP_PORT"))
			if port == "" {
				port = "587"
			}
			emailSender = &SMTPEmailSender{
				Host:      smtpHost,
				Port:      port,
				User:      strings.TrimSpace(os.Getenv("SMTP_USER")),
				Pass:      os.Getenv("SMTP_PASS"),
				FromEmail: strings.TrimSpace(os.Getenv("SMTP_FROM_EMAIL")),
				FromName:  strings.TrimSpace(os.Getenv("SMTP_FROM_NAME")),
			}
		} else {
			emailSender = &SimulatedEmailSender{}
		}
	}
	return &notificationService{
		cfg:         cfg,
		repo:        repo,
		waSender:    waSender,
		emailSender: emailSender,
		jobQueue:    make(chan domain.NotificationJob, defaultNotificationQueueSize),
		workerCount: defaultNotificationWorkerCount,
	}
}

// Start launches the background worker pool goroutines
func (s *notificationService) Start() {
	if s.started.Swap(true) {
		return
	}
	s.mu.Lock()
	workerCtx, cancel := context.WithCancel(context.Background())
	s.cancelFunc = cancel
	s.mu.Unlock()

	for i := 1; i <= s.workerCount; i++ {
		s.workerWG.Add(1)
		go s.workerLoop(workerCtx, i)
	}
	log.Printf("[NOTIFY] Worker pool started (%d workers, queue capacity %d)", s.workerCount, cap(s.jobQueue))
}

// Shutdown drains remaining queued jobs and stops all workers gracefully
func (s *notificationService) Shutdown(ctx context.Context) error {
	if !s.started.Load() {
		return nil
	}
	if s.closed.Swap(true) {
		return nil
	}

	close(s.jobQueue)

	done := make(chan struct{})
	go func() {
		s.workerWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.mu.RLock()
		if s.cancelFunc != nil {
			s.cancelFunc()
		}
		s.mu.RUnlock()
		log.Println("[NOTIFY] Worker pool shut down gracefully.")
		return nil
	case <-ctx.Done():
		s.mu.RLock()
		if s.cancelFunc != nil {
			s.cancelFunc()
		}
		s.mu.RUnlock()
		return ctx.Err()
	}
}

// Enqueue submits a notification job without blocking the caller's request latency.
// If the queue is full or shut down, it logs a warning and drops the job safely.
func (s *notificationService) Enqueue(job domain.NotificationJob) {
	if s.closed.Load() {
		log.Printf("[NOTIFY:WARN] Queue closed; dropping %s notification for %s", job.EventType, job.Recipient)
		return
	}
	if strings.TrimSpace(job.Recipient) == "" {
		return
	}
	if !s.started.Load() {
		s.Start()
	}

	s.inFlightWG.Add(1)
	select {
	case s.jobQueue <- job:
	default:
		s.inFlightWG.Done()
		log.Printf("[NOTIFY:WARN] Queue full (cap=%d); dropping %s notification for %s", cap(s.jobQueue), job.EventType, job.Recipient)
	}
}

// FlushAndWait blocks until all currently queued and in-flight jobs complete or timeout expires.
func (s *notificationService) FlushAndWait(timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		s.inFlightWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func (s *notificationService) workerLoop(ctx context.Context, workerID int) {
	defer s.workerWG.Done()
	for job := range s.jobQueue {
		s.processJob(ctx, workerID, job)
		s.inFlightWG.Done()
	}
}

func (s *notificationService) processJob(ctx context.Context, workerID int, job domain.NotificationJob) {
	jobCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var sendErr error
	var renderedSubject, renderedText, renderedHTML string

	switch strings.ToLower(job.Channel) {
	case domain.NotificationChannelWhatsApp:
		renderedText = formatWhatsAppTemplate(job)
		sendErr = s.waSender.SendWhatsApp(jobCtx, job.Recipient, renderedText, job.Metadata)
	case domain.NotificationChannelEmail:
		renderedSubject, renderedHTML, renderedText = formatEmailTemplate(job)
		sendErr = s.emailSender.SendEmail(jobCtx, job.Recipient, renderedSubject, renderedHTML, renderedText, job.Metadata)
	default:
		sendErr = fmt.Errorf("unsupported notification channel: %s", job.Channel)
	}

	status := domain.NotificationStatusSent
	now := time.Now()
	var sentAt *time.Time = &now
	if sendErr != nil {
		status = domain.NotificationStatusFailed
		sentAt = nil
		log.Printf("[NOTIFY:WORKER-%d] Failed %s (%s) to %s: %v", workerID, job.Channel, job.EventType, job.Recipient, sendErr)
	}

	payloadMap := map[string]interface{}{
		"recipient_name": job.RecipientName,
		"subject":        renderedSubject,
		"message":        renderedText,
		"metadata":       job.Metadata,
	}
	if sendErr != nil {
		payloadMap["error"] = sendErr.Error()
	}
	payloadBytes, err := json.Marshal(payloadMap)
	if err != nil {
		payloadBytes = []byte("{}")
	}

	logEntry := &domain.NotificationLog{
		ID:        uuid.New(),
		Recipient: job.Recipient,
		Channel:   strings.ToLower(job.Channel),
		EventType: job.EventType,
		Payload:   payloadBytes,
		Status:    status,
		SentAt:    sentAt,
		CreatedAt: time.Now(),
	}

	if s.repo != nil {
		if err := s.repo.Create(jobCtx, logEntry); err != nil {
			log.Printf("[NOTIFY:WORKER-%d] Failed to persist notification_logs: %v", workerID, err)
		}
	}
}

func (s *notificationService) ListLogs(
	ctx context.Context,
	channel, eventType, status string,
	limit, offset int,
) ([]domain.NotificationLogResponse, error) {
	logs, err := s.repo.ListLogs(ctx, channel, eventType, status, limit, offset)
	if err != nil {
		return nil, err
	}

	res := make([]domain.NotificationLogResponse, 0, len(logs))
	for _, item := range logs {
		res = append(res, domain.NotificationLogResponse{
			ID:        item.ID,
			Recipient: item.Recipient,
			Channel:   item.Channel,
			EventType: item.EventType,
			Payload:   item.Payload,
			Status:    item.Status,
			SentAt:    item.SentAt,
			CreatedAt: item.CreatedAt,
		})
	}
	return res, nil
}

func (s *notificationService) SendTestNotification(ctx context.Context, req *domain.SendTestNotificationRequest) error {
	eventType := strings.TrimSpace(req.EventType)
	if eventType == "" {
		eventType = domain.EventRegistrationWelcome
	}
	name := strings.TrimSpace(req.RecipientName)
	if name == "" {
		name = "Mitra Anidar"
	}

	s.Enqueue(domain.NotificationJob{
		Channel:       strings.ToLower(req.Channel),
		Recipient:     strings.TrimSpace(req.Recipient),
		RecipientName: name,
		EventType:     eventType,
		Message:       req.Message,
		Metadata: map[string]interface{}{
			"is_test": true,
		},
	})
	return nil
}

func formatWhatsAppTemplate(job domain.NotificationJob) string {
	if strings.TrimSpace(job.Message) != "" {
		return job.Message
	}
	name := job.RecipientName
	if name == "" {
		name = "Mitra"
	}
	meta := job.Metadata

	switch job.EventType {
	case domain.EventRegistrationWelcome:
		refCode, _ := meta["referral_code"].(string)
		return fmt.Sprintf(
			"Assalamu'alaikum %s,\nSelamat bergabung di Keluarga Besar Anidar Travel! Kode Referral Anda: %s. Silakan selesaikan DP Keagenan Rp 1.000.000 untuk mengaktifkan kemitraan & Tabungan Umroh Anda.",
			name, refCode,
		)
	case domain.EventPaymentInvoiceCreated:
		invNo, _ := meta["invoice_no"].(string)
		channel, _ := meta["payment_channel"].(string)
		payCode, _ := meta["payment_code"].(string)
		amount := getFloatMeta(meta, "amount", 1000000)
		return fmt.Sprintf(
			"Assalamu'alaikum %s,\nTagihan DP Keagenan Anidar Travel telah terbit:\nNo. Invoice: %s\nNominal: Rp %.0f\nKanal: %s (%s)\nMohon selesaikan pembayaran sebelum 24 jam. Jazakumullahu khairan.",
			name, invNo, amount, channel, payCode,
		)
	case domain.EventPaymentSettled:
		invNo, _ := meta["invoice_no"].(string)
		amount := getFloatMeta(meta, "amount", 1000000)
		return fmt.Sprintf(
			"Alhamdulillah %s,\nPembayaran DP Keagenan (Invoice %s) sebesar Rp %.0f telah LUNAS. e-Kwitansi & Akad Wakalah bil Ujrah telah dikirim ke email Anda.",
			name, invNo, amount,
		)
	case domain.EventUjrohCredited:
		amount := getFloatMeta(meta, "amount", 0)
		genLevel := getIntMeta(meta, "generation_level", 1)
		invNo, _ := meta["invoice_no"].(string)
		return fmt.Sprintf(
			"Alhamdulillah, Ujroh Rp %.0f telah masuk ke dompet Anda! (Generasi G%d dari transaksi %s). Barakallahu fiikum, %s.",
			amount, genLevel, invNo, name,
		)
	case domain.EventDisbursementSuccess:
		wdNo, _ := meta["withdrawal_no"].(string)
		netAmount := getFloatMeta(meta, "net_amount", 0)
		bankCode, _ := meta["bank_code"].(string)
		return fmt.Sprintf(
			"Alhamdulillah %s,\nPencairan dana Ujroh (%s) sebesar Rp %.0f ke rekening %s telah BERHASIL ditransfer. Barakallahu fiikum.",
			name, wdNo, netAmount, bankCode,
		)
	case domain.EventDisbursementFailed:
		wdNo, _ := meta["withdrawal_no"].(string)
		amount := getFloatMeta(meta, "amount", 0)
		return fmt.Sprintf(
			"Assalamu'alaikum %s,\nMohon maaf, pencairan dana (%s) gagal diproses oleh bank tujuan. Saldo sebesar Rp %.0f telah dikembalikan (refund) secara penuh ke Dompet Ujroh Anda.",
			name, wdNo, amount,
		)
	default:
		return fmt.Sprintf("Assalamu'alaikum %s, ada pembaruan transaksi pada akun Anidar Travel Anda (%s).", name, job.EventType)
	}
}

func formatEmailTemplate(job domain.NotificationJob) (subject string, htmlBody string, textBody string) {
	name := job.RecipientName
	if name == "" {
		name = "Mitra Anidar"
	}
	meta := job.Metadata

	switch job.EventType {
	case domain.EventRegistrationWelcome:
		refCode, _ := meta["referral_code"].(string)
		subject = "Selamat Datang di Anidar Travel — Pesan Resmi dari CS Anidar"
		textBody = fmt.Sprintf(
			"Assalamu'alaikum %s,\n\nSelamat bergabung bersama keluarga besar Anidar Travel Smart Ecosystem!\n\n"+
				"Detail Akun Anda:\n"+
				"- Nama: %s\n"+
				"- Kode Referral Mitra: %s\n\n"+
				"Langkah Berikutnya:\n"+
				"1. Lakukan pembayaran DP Keagenan / Umroh Rp 1.000.000 melalui Portal (BSI VA / QRIS / Transfer).\n"+
				"2. Jelajahi Paket Umroh Reguler, VIP Ramadhan, dan Plus Turki di https://anidar.tofan.my.id.\n\n"+
				"Jika membutuhkan bantuan, hubungi Customer Service kami:\n"+
				"- Email: cs@anidartravel.com\n"+
				"- WhatsApp CS: 0822-9230-1999 (https://wa.me/6282292301999)\n\n"+
				"Salam hangat,\nCS Anidar Travel",
			name, name, refCode,
		)
		htmlBody = fmt.Sprintf(
			`<div style="font-family:Segoe UI,Arial,sans-serif;max-width:600px;margin:auto;background:#FBF9F4;border:1px solid #E4DEC9;border-radius:16px;padding:28px;color:#2A261E;">
				<h2 style="margin-top:0;color:#2A261E;">Assalamu'alaikum %s, Selamat Datang di Anidar Travel!</h2>
				<p>Terima kasih telah mendaftar di <strong>Anidar Travel Smart Ecosystem</strong>. Akun Anda telah aktif dan siap digunakan.</p>
				<div style="background:#FFFFFF;border:1px solid #E4DEC9;border-radius:12px;padding:16px;margin:18px 0;">
					<p style="margin:4px 0;"><strong>Kode Referral Mitra Anda:</strong> <span style="color:#8A6100;font-weight:bold;">%s</span></p>
					<p style="margin:4px 0;"><strong>Portal Resmi:</strong> <a href="https://anidar.tofan.my.id" style="color:#0F6B46;">anidar.tofan.my.id</a></p>
				</div>
				<p>Silakan lanjutkan pembayaran DP Rp 1.000.000 untuk mengaktifkan Tabungan Umroh &amp; hak Ujroh 5-Pos Zero-Deficit Anda.</p>
				<hr style="border:none;border-top:1px solid #E4DEC9;margin:20px 0;" />
				<p style="font-size:13px;color:#6F685A;">Butuh bantuan? Hubungi <strong>CS Anidar Travel</strong>:<br/>
				Email: cs@anidartravel.com • WhatsApp: <a href="https://wa.me/6282292301999" style="color:#0F6B46;">0822-9230-1999</a></p>
			</div>`,
			name, refCode,
		)
	case domain.EventPaymentSettled:
		invNo, _ := meta["invoice_no"].(string)
		receiptNo := "KWT-" + invNo
		amount := getFloatMeta(meta, "amount", 1000000)
		savingsAcc, _ := meta["savings_account"].(string)
		subject = fmt.Sprintf("e-Kwitansi Resmi & Akad Wakalah bil Ujrah - %s", invNo)
		textBody = fmt.Sprintf(
			"e-KWITANSI RESMI ANIDAR TRAVEL\nNo. Kwitansi: %s\nNo. Invoice: %s\nNama Mitra: %s\nNominal Diterima: Rp %.0f\nRekening Tabungan Umroh: %s\n\nRINGKASAN AKAD SYARIAH (WAKALAH BIL UJRAH):\nDengan pelunasan DP Rp 1.000.000 ini, telah sah akad Wakalah bil Ujrah antara PT Anidar Travel (Muwakkil) dan Mitra (Wakil) dengan pembagian alokasi transparan: Tabungan Umroh Rp 100.000, Starter Kit Merchandise, Cadangan Reward, serta Ujroh Syiar sesuai ketentuan syariah tanpa gharar.",
			receiptNo, invNo, name, amount, savingsAcc,
		)
		htmlBody = fmt.Sprintf(
			"<h2>e-Kwitansi Resmi Anidar Travel</h2><p><strong>No. Kwitansi:</strong> %s<br><strong>No. Invoice:</strong> %s<br><strong>Nama:</strong> %s<br><strong>Nominal:</strong> Rp %.0f<br><strong>Tabungan Umroh:</strong> %s</p><hr><h3>Akad Syariah: Wakalah bil Ujrah</h3><p>Sah akad Wakalah bil Ujrah untuk penyaluran syiar perjalanan Umroh dengan alokasi dana 5-Pos Zero-Deficit yang transparan dan bebas riba/gharar.</p>",
			receiptNo, invNo, name, amount, savingsAcc,
		)
	default:
		subject = job.Subject
		if subject == "" {
			subject = fmt.Sprintf("Notifikasi Anidar Travel - %s", job.EventType)
		}
		textBody = job.Message
		if textBody == "" {
			textBody = formatWhatsAppTemplate(job)
		}
		htmlBody = fmt.Sprintf("<p>%s</p>", textBody)
	}
	return subject, htmlBody, textBody
}

func getFloatMeta(meta map[string]interface{}, key string, fallback float64) float64 {
	if meta == nil {
		return fallback
	}
	if v, ok := meta[key].(float64); ok {
		return v
	}
	if v, ok := meta[key].(int); ok {
		return float64(v)
	}
	return fallback
}

func getIntMeta(meta map[string]interface{}, key string, fallback int) int {
	if meta == nil {
		return fallback
	}
	if v, ok := meta[key].(int); ok {
		return v
	}
	if v, ok := meta[key].(float64); ok {
		return int(v)
	}
	return fallback
}
