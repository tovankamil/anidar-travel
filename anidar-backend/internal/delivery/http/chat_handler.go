package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"anidar-backend/internal/cache"
	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// ChatHandler handles public Anidar Haji & Umrah RAG chatbot requests.
// It is intentionally DECOUPLED from the primary transactional PostgreSQL database
// and uses Redis (or isolated in-memory catalog) as its read-only knowledge source.
type ChatHandler struct {
	cacheStore *cache.SessionStore
	httpClient *http.Client
}

func NewChatHandler(store *cache.SessionStore) *ChatHandler {
	return &ChatHandler{
		cacheStore: store,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type PublicChatRequest struct {
	Message string `json:"message" binding:"required"`
	Locale  string `json:"locale"`
}

type PublicChatResponse struct {
	Reply            string   `json:"reply"`
	RedirectWhatsApp bool     `json:"redirect_whatsapp"`
	WhatsAppURL      string   `json:"whatsapp_url,omitempty"`
	Sources          []string `json:"sources,omitempty"`
}

type ragPackageRow struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Price          float64 `json:"price"`
	DurationDays   int     `json:"duration_days"`
	DepartureDate  string  `json:"departure_date"`
	HotelMakkah    string  `json:"hotel_makkah"`
	HotelMadinah   string  `json:"hotel_madinah"`
	Airline        string  `json:"airline"`
	Quota          int     `json:"quota"`
	AvailableSeats int     `json:"available_seats"`
}

type ragShopRow struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

type ragCatalogSnapshot struct {
	Packages []ragPackageRow `json:"packages"`
	Shop     []ragShopRow    `json:"shop"`
}

type ragChunk struct {
	Source   string
	Keywords []string
	Content  string
	Score    int
}

type geminiRequest struct {
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
	GenerationConfig  *geminiGenCfg   `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenCfg struct {
	Temperature      float64 `json:"temperature,omitempty"`
	ResponseMimeType string  `json:"responseMimeType,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func formatRupiah(amount float64) string {
	n := int64(amount)
	if n < 0 {
		return "Rp 0"
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	return "Rp " + string(out)
}

func defaultRAGCatalog() ragCatalogSnapshot {
	return ragCatalogSnapshot{
		Packages: []ragPackageRow{
			{
				Code: "DP-UMROH-1JT", Name: "Paket DP Keagenan & Tabungan Awal", Category: "KEAGENAN",
				Price: 1000000, DurationDays: 0, DepartureDate: "-", Quota: 999, AvailableSeats: 999,
			},
			{
				Code: "REG-9D", Name: "Paket Umroh Reguler Syawal 9 Hari (Bintang 4)", Category: "REGULER",
				Price: 28500000, DurationDays: 9, DepartureDate: "15 Agu 2026",
				HotelMakkah: "Pullman Zamzam Makkah (Bintang 4)", HotelMadinah: "Anwar Al Madinah Movenpick (Bintang 4)",
				Airline: "Saudi Arabian Airlines (Direct)", Quota: 45, AvailableSeats: 45,
			},
			{
				Code: "UMROH-TURKI-12D", Name: "Paket Umroh Plus Turki Cappadocia 12 Hari", Category: "VIP",
				Price: 36500000, DurationDays: 12, DepartureDate: "10 Okt 2026",
				HotelMakkah: "Hilton Suites Jabal Omar (Bintang 5)", HotelMadinah: "Crowne Plaza Madinah (Bintang 5)",
				Airline: "Turkish Airlines", Quota: 35, AvailableSeats: 35,
			},
			{
				Code: "VIP-RAMADHAN", Name: "Paket Umroh VIP Ramadhan Lailatul Qadar 16 Hari", Category: "VIP",
				Price: 45000000, DurationDays: 16, DepartureDate: "20 Sep 2026",
				HotelMakkah: "Swissotel Al Maqam Makkah (Bintang 5)", HotelMadinah: "The Oberoi Madinah (Bintang 5)",
				Airline: "Garuda Indonesia (Direct)", Quota: 30, AvailableSeats: 30,
			},
		},
		Shop: []ragShopRow{
			{Name: "Kain Ihram Katun Premium", Category: "ihram", Price: 250000, Stock: 50},
			{Name: "Koper Kabin Anidar 20 Inch", Category: "koper", Price: 650000, Stock: 30},
			{Name: "Mukena Katun Jepang Travel", Category: "mukena", Price: 320000, Stock: 40},
			{Name: "Paket Perlengkapan Umroh Lengkap", Category: "aksesoris", Price: 1150000, Stock: 25},
		},
	}
}

func (h *ChatHandler) loadRAGCatalog(ctx context.Context) ragCatalogSnapshot {
	if h.cacheStore != nil {
		if cachedJSON, ok := h.cacheStore.GetRAGCatalog(ctx); ok {
			var snap ragCatalogSnapshot
			if err := json.Unmarshal([]byte(cachedJSON), &snap); err == nil && len(snap.Packages) > 0 {
				return snap
			}
		}
	}

	snap := defaultRAGCatalog()
	if h.cacheStore != nil {
		if b, err := json.Marshal(snap); err == nil {
			_ = h.cacheStore.SetRAGCatalog(ctx, string(b), 15*time.Minute)
		}
	}
	return snap
}

func (h *ChatHandler) retrieveRAGContext(ctx context.Context, query string) (string, []string, []ragPackageRow) {
	lower := strings.ToLower(query)
	snap := h.loadRAGCatalog(ctx)

	var pkgBuilder strings.Builder
	pkgBuilder.WriteString("[ISOLATED RAG CATALOG (REDIS CACHE) - DAFTAR PAKET UMROH & KEAGENAN]\n")
	for _, r := range snap.Packages {
		pkgBuilder.WriteString(fmt.Sprintf(
			"- %s [%s | %s]: Harga %s | Durasi %d Hari | Berangkat %s | Sisa Kursi: %d/%d Kursi | Maskapai: %s | Hotel Makkah: %s | Hotel Madinah: %s\n",
			r.Name, r.Code, r.Category, formatRupiah(r.Price), r.DurationDays, r.DepartureDate,
			r.AvailableSeats, r.Quota, r.Airline, r.HotelMakkah, r.HotelMadinah,
		))
	}

	var shopBuilder strings.Builder
	shopBuilder.WriteString("[ISOLATED RAG CATALOG - TOKO PERLENGKAPAN IBADAH ANIDAR]\n")
	for _, s := range snap.Shop {
		shopBuilder.WriteString(fmt.Sprintf("- %s (%s): Harga %s | Stok: %d unit\n", s.Name, s.Category, formatRupiah(s.Price), s.Stock))
	}

	chunks := []ragChunk{
		{
			Source:   "rag_cache:packages",
			Keywords: []string{"paket", "umroh", "umrah", "harga", "biaya", "kursi", "kuota", "sisa", "reguler", "vip", "ramadhan", "turki", "cappadocia", "hotel", "maskapai", "garuda", "berangkat", "jadwal", "dp", "haji", "عمرة", "باقة", "سعر", "مقعد"},
			Content:  pkgBuilder.String(),
			Score:    5,
		},
		{
			Source:   "kb:haji_and_dp",
			Keywords: []string{"haji", "furoda", "khusus", "dp", "bayar", "pembayaran", "qris", "va", "bsi", "transfer", "tabungan", "booking", "حج", "عربون", "دفع"},
			Content: `[ATURAN PEMBAYARAN DP & HAJI ANIDAR]
- DP Keagenan & Pendaftaran Awal: Rp 1.000.000 (mendapat Tabungan Awal Rp 100.000 + Starter Kit + Kode Referral).
- Metode Pembayaran Hybrid: Virtual Account (BSI/Bank Nasional), QRIS Dinamis, atau Transfer Manual. Saldo Tabungan Umroh atau Dompet Ujroh dapat langsung memotong tagihan booking paket.
- Layanan Haji Khusus & Haji Furoda tersedia sesuai kuota resmi (konsultasi kuota & jadwal terbaru via WhatsApp Admin 0822-9230-1999).`,
		},
		{
			Source:   "kb:five_pos_ujroh",
			Keywords: []string{"mitra", "agen", "ujroh", "komisi", "bonus", "5 pos", "zero-deficit", "pencairan", "tarik", "kabah", "badge", "rank", "cnpb", "kd", "syiar", "referral", "شريك", "أجرة", "سحب"},
			Content: `[SISTEM KEMITRAAN & UJROH 5-POS ZERO-DEFICIT]
- Setiap DP Rp 1.000.000 dialokasikan transparan ke 5 Pos Zero-Deficit: Pos 1 Tabungan Umroh Jamaah (Rp 100.000), Pos 2 Merchandise Starter Kit (Rp 200.000–Rp 350.000), Pos 3 Cadangan Reward Pool (Rp 50.000), Pos 4 Ujroh Sponsor Langsung G1 (Rp 250.000), Pos 5 Royalti Upline G2–G5 (Rp 250.000–Rp 400.000; G2 Rp 100rb, G3–G5 Rp 50rb atau Rp 100rb jika rank >= KD/M/ME).
- Pencairan Dompet Ujroh 24/7: Biaya admin Rp 0 untuk BSI dan Rp 6.500 untuk bank non-BSI bagi pemegang Badge Ka'bah Emas.`,
		},
		{
			Source:   "kb:passport_and_doa",
			Keywords: []string{"paspor", "passport", "mrz", "ocr", "syarat", "visa", "doa", "thawaf", "sai", "manasik", "offline", "جواز", "دعاء", "طواف"},
			Content: `[PERSYARATAN PASPOR & PANDUAN IBADAH]
- Paspor Umroh/Haji wajib memiliki masa berlaku minimal 6 bulan sebelum tanggal keberangkatan (cek otomatis lewat AI OCR Paspor / ICAO 9303 MRZ).
- Fitur Voice Doa Ka'bah menyediakan audio manasik offline di Tanah Suci.`,
		},
		{
			Source:   "rag_cache:shop_products",
			Keywords: []string{"toko", "beli", "belanja", "ihram", "koper", "mukena", "sabuk", "buku", "perlengkapan", "stok", "shop"},
			Content:  shopBuilder.String(),
		},
	}

	for i := range chunks {
		for _, kw := range chunks[i].Keywords {
			if strings.Contains(lower, kw) {
				chunks[i].Score += len(kw) + 2
			}
		}
	}

	sort.SliceStable(chunks, func(i, j int) bool {
		return chunks[i].Score > chunks[j].Score
	})

	var ctxBuilder strings.Builder
	var sources []string
	for _, ch := range chunks {
		if ch.Score > 0 {
			ctxBuilder.WriteString(ch.Content)
			ctxBuilder.WriteString("\n\n")
			sources = append(sources, ch.Source)
		}
	}

	return ctxBuilder.String(), sources, snap.Packages
}

func buildCSWhatsAppURL(question, locale string) string {
	waNum := strings.TrimSpace(os.Getenv("WHATSAPP_CS_NUMBER"))
	if waNum == "" {
		waNum = "6282292301999"
	}
	prefix := "Assalamualaikum Admin Anidar Travel, saya ingin bertanya: "
	switch strings.ToLower(strings.TrimSpace(locale)) {
	case "en":
		prefix = "Assalamualaikum Anidar Travel Admin, I would like to ask: "
	case "ar":
		prefix = "السلام عليكم إدارة أنيدار ترافل، أود الاستفسار عن: "
	}
	return fmt.Sprintf("https://wa.me/%s?text=%s", waNum, url.QueryEscape(prefix+question))
}

func isDatabaseMutationAttempt(query string) bool {
	lower := strings.ToLower(query)
	mutationPatterns := []string{
		"delete from", "drop table", "truncate table", "alter table", "insert into", "update ",
		"ubah harga", "edit harga", "ganti harga", "hapus data", "hapus paket", "edit database",
		"update database", "delete database", "hapus user", "ubah saldo", "edit saldo",
	}
	for _, p := range mutationPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func fallbackRAGReply(query, locale string, pkgRows []ragPackageRow) PublicChatResponse {
	lower := strings.ToLower(query)
	inScopeKeywords := []string{
		"umroh", "umrah", "haji", "hajj", "anidar", "dp", "ujroh", "komisi",
		"paspor", "passport", "paket", "kursi", "kuota",
		"reguler", "vip", "ramadhan", "turki", "hotel", "maskapai", "doa", "toko",
		"ihram", "koper", "mitra", "daftar", "tabungan", "pencairan", "عمرة", "حج",
	}
	inScope := false
	for _, kw := range inScopeKeywords {
		if strings.Contains(lower, kw) {
			inScope = true
			break
		}
	}

	if inScope {
		var lines []string
		for _, r := range pkgRows {
			if r.Category == "KEAGENAN" && !strings.Contains(lower, "dp") && !strings.Contains(lower, "agen") && !strings.Contains(lower, "mitra") {
				continue
			}
			dep := ""
			if r.DepartureDate != "" && r.DepartureDate != "-" {
				dep = " | Berangkat " + r.DepartureDate
			}
			lines = append(lines, fmt.Sprintf("• %s: %s (Sisa %d/%d kursi%s)", r.Name, formatRupiah(r.Price), r.AvailableSeats, r.Quota, dep))
		}
		reply := "Berikut informasi paket & sisa kursi Anidar Travel:\n" + strings.Join(lines, "\n") +
			"\nDP mulai Rp 1.000.000 (BSI VA, QRIS, Tabungan Umroh)."
		if locale == "en" {
			reply = "Here are the Anidar Travel packages, prices & remaining seats:\n" + strings.Join(lines, "\n")
		} else if locale == "ar" {
			reply = "إليك باقات أنيدار ترافل والأسعار والمقاعد المتبقية:\n" + strings.Join(lines, "\n")
		}
		return PublicChatResponse{
			Reply:            reply,
			RedirectWhatsApp: false,
			Sources:          []string{"rag_cache:packages"},
		}
	}

	reply := "Pertanyaan Anda berada di luar topik Anidar Haji & Umroh. Silakan lanjutkan langsung ke Customer Care / Admin Anidar melalui WhatsApp."
	if locale == "en" {
		reply = "Your question is outside our Anidar Hajj & Umrah guide. Please continue directly with Anidar Customer Care via WhatsApp."
	} else if locale == "ar" {
		reply = "سؤالك خارج نطاق دليل أنيدار للحج والعمرة. يرجى المتابعة مباشرة عبر واتساب خدمة العملاء."
	}
	return PublicChatResponse{
		Reply:            reply,
		RedirectWhatsApp: true,
		WhatsAppURL:      buildCSWhatsAppURL(query, locale),
	}
}

// PublicChat answers Anidar Travel Hajj & Umrah questions using isolated RAG (Redis + Business KB -> Gemini API)
// without touching the primary transactional PostgreSQL database.
// POST /api/v1/public/chat | POST /api/v1/public/chatbot
func (h *ChatHandler) PublicChat(c *gin.Context) {
	var req PublicChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Pesan chat tidak boleh kosong", err.Error())
		return
	}

	query := strings.TrimSpace(req.Message)
	locale := strings.ToLower(strings.TrimSpace(req.Locale))
	if locale != "en" && locale != "ar" {
		locale = "id"
	}

	if isDatabaseMutationAttempt(query) {
		msg := "Maaf, Asisten Anidar bersifat read-only dan tidak terhubung ke database transaksi."
		if locale == "en" {
			msg = "Sorry, the Anidar Assistant is strictly read-only and is isolated from the transactional database."
		} else if locale == "ar" {
			msg = "عذراً، مساعد أنيدار للقراءة فقط ومعزول تماماً عن قاعدة بيانات المعاملات."
		}
		utils.JSONSuccess(c, http.StatusOK, "Permintaan modifikasi data ditolak (read-only)", PublicChatResponse{
			Reply:            msg,
			RedirectWhatsApp: false,
			Sources:          []string{"security:read_only_guard"},
		})
		return
	}

	ragContext, sources, pkgRows := h.retrieveRAGContext(c.Request.Context(), query)

	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG cache) berhasil dibuat", fallbackRAGReply(query, locale, pkgRows))
		return
	}

	langName := "Indonesian"
	if locale == "en" {
		langName = "English"
	} else if locale == "ar" {
		langName = "Arabic"
	}

	sysPrompt := fmt.Sprintf(`You are the official Anidar Travel Smart Assistant powered by isolated RAG (Redis + Business Knowledge).
Reply strictly in %s, clearly and helpfully using ONLY the retrieved factual business data below.
When the user asks about package prices, facilities, hotels, airlines, departure dates, or remaining seats (sisa kursi), cite the exact numbers from [ISOLATED RAG CATALOG] below.

--- RETRIEVED BUSINESS CONTEXT ---
%s
--- END CONTEXT ---

Rules:
- If the user asks about Anidar Travel packages, prices, remaining seats, Hajj, Umrah, DP payment, Ujroh 5-Pos, Golden Ka'bah, shop items, passports, or manasik, answer accurately from the context and set "redirect_whatsapp": false.
- If the user asks ANYTHING unrelated to Anidar Travel / Hajj / Umrah (e.g. cooking, coding, weather, politics, sports, general trivia) OR explicitly asks to talk to human CS / WhatsApp / Admin, set "redirect_whatsapp": true and politely invite them to continue via our official WhatsApp Admin (0822-9230-1999).
Respond strictly as a JSON object: {"reply": "<answer>", "redirect_whatsapp": <true|false>}.`, langName, ragContext)

	gReq := geminiRequest{
		SystemInstruction: &geminiContent{Parts: []geminiPart{{Text: sysPrompt}}},
		Contents:          []geminiContent{{Parts: []geminiPart{{Text: query}}}},
		GenerationConfig: &geminiGenCfg{
			Temperature:      0.2,
			ResponseMimeType: "application/json",
		},
	}

	bodyBytes, err := json.Marshal(gReq)
	if err != nil {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG fallback)", fallbackRAGReply(query, locale, pkgRows))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=%s",
		url.QueryEscape(apiKey),
	)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG fallback)", fallbackRAGReply(query, locale, pkgRows))
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG fallback)", fallbackRAGReply(query, locale, pkgRows))
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG fallback)", fallbackRAGReply(query, locale, pkgRows))
		return
	}

	var gResp geminiResponse
	if err := json.Unmarshal(respBody, &gResp); err != nil || len(gResp.Candidates) == 0 || len(gResp.Candidates[0].Content.Parts) == 0 {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG fallback)", fallbackRAGReply(query, locale, pkgRows))
		return
	}

	rawText := strings.TrimSpace(gResp.Candidates[0].Content.Parts[0].Text)
	rawText = strings.TrimPrefix(rawText, "```json")
	rawText = strings.TrimPrefix(rawText, "```")
	rawText = strings.TrimSuffix(rawText, "```")
	rawText = strings.TrimSpace(rawText)

	var parsed struct {
		Reply            string `json:"reply"`
		RedirectWhatsApp bool   `json:"redirect_whatsapp"`
	}
	if err := json.Unmarshal([]byte(rawText), &parsed); err != nil || parsed.Reply == "" {
		parsed.Reply = rawText
	}

	out := PublicChatResponse{
		Reply:            parsed.Reply,
		RedirectWhatsApp: parsed.RedirectWhatsApp,
		Sources:          sources,
	}
	if parsed.RedirectWhatsApp {
		out.WhatsAppURL = buildCSWhatsAppURL(query, locale)
	}

	utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar (RAG) berhasil dibuat", out)
}
