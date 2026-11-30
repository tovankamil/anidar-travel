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
	"strings"
	"time"

	"anidar-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ChatbotRequest struct {
	Message string `json:"message" binding:"required"`
	Locale  string `json:"locale"`
}

type ChatbotResponse struct {
	Reply            string `json:"reply"`
	RedirectWhatsApp bool   `json:"redirect_whatsapp"`
	WhatsAppURL      string `json:"whatsapp_url,omitempty"`
	Source           string `json:"source"`
}

type ChatbotHandler struct {
	httpClient *http.Client
}

func NewChatbotHandler() *ChatbotHandler {
	return &ChatbotHandler{
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

func buildWhatsAppRedirectURL(question string) string {
	num := strings.TrimSpace(os.Getenv("WHATSAPP_CS_NUMBER"))
	if num == "" {
		num = "6282292301999"
	}
	var clean strings.Builder
	for _, r := range num {
		if r >= '0' && r <= '9' {
			clean.WriteRune(r)
		}
	}
	waNum := clean.String()
	if strings.HasPrefix(waNum, "0") {
		waNum = "62" + waNum[1:]
	}
	msg := url.QueryEscape("Assalamu'alaikum Admin Anidar Travel, saya ingin bertanya: " + strings.TrimSpace(question))
	return fmt.Sprintf("https://wa.me/%s?text=%s", waNum, msg)
}

func fallbackChatbotReply(question, locale string) ChatbotResponse {
	q := strings.ToLower(strings.TrimSpace(question))
	wantsWA := strings.Contains(q, "whatsapp") || q == "wa" || strings.Contains(q, "wa ") ||
		strings.Contains(q, "cs") || strings.Contains(q, "admin") || strings.Contains(q, "واتساب")

	type kb struct {
		keys []string
		id   string
		en   string
		ar   string
	}
	entries := []kb{
		{
			keys: []string{"umroh", "umrah", "paket", "vip", "reguler", "ramadhan", "turki", "hotel", "package", "عمرة", "باقة"},
			id:   "Anidar Travel menyediakan Paket Umroh Reguler, Umroh VIP Ramadhan, Umroh Plus Turki, dan Paket DP Keagenan. Cek jadwal & ketersediaan kursi di menu Paket Umroh.",
			en:   "Anidar Travel offers Regular Umrah, VIP Ramadhan Umrah, Umrah Plus Turkey, and Agency DP Packages. Check schedules and seat availability in the Umrah Packages menu.",
			ar:   "توفر أنيدار ترافل باقات العمرة العادية، عمرة رمضان VIP، عمرة مع تركيا، وباقة عربون الوكالة في قائمة باقات العمرة.",
		},
		{
			keys: []string{"haji", "hajj", "furoda", "khusus", "حج"},
			id:   "Untuk layanan Haji Khusus / Haji Furoda Anidar Travel, pendaftaran mengikuti kuota resmi dan verifikasi paspor minimal 6 bulan berlaku.",
			en:   "For Anidar Travel Special Hajj / Hajj Furoda services, registration follows official quotas and requires a passport valid for at least 6 months.",
			ar:   "لخدمات الحج الخاص / حج فرودة في أنيدار ترافل، يخضع التسجيل للحصص الرسمية ويتطلب جواز سفر سارياً لمدة 6 أشهر على الأقل.",
		},
		{
			keys: []string{"dp", "bayar", "pembayaran", "transfer", "qris", "va", "tabungan", "payment", "دفع", "عربون"},
			id:   "Pembayaran DP Umroh & Keagenan dapat melalui Virtual Account (BSI/Bank Nasional), QRIS Dinamis, atau Transfer Manual di menu Pembayaran DP.",
			en:   "Umrah & Agency DP payments support Virtual Account, Dynamic QRIS, or Manual Transfer in the DP Payment menu.",
			ar:   "يمكن دفع عربون العمرة والوكالة عبر الحساب الافتراضي أو QRIS أو التحويل اليدوي في قائمة دفع العربون.",
		},
		{
			keys: []string{"mitra", "agen", "ujroh", "komisi", "bonus", "pencairan", "tarik", "bsi", "شريك", "أجرة"},
			id:   "Mitra Syiar Anidar mendapatkan Ujroh transparan skema 5-Pos Zero-Deficit (G1–G5). Pencairan 24/7 tersedia di menu Pencairan & Tabungan (admin Rp 0 untuk BSI).",
			en:   "Anidar Syiar Partners earn transparent 5-Post Zero-Deficit Ujroh (G1–G5). 24/7 withdrawals are available in Disbursement & Savings (Rp 0 fee for BSI).",
			ar:   "يحصل شركاء أنيدار على أجرة شفافة وفق نظام 5 بنود (G1–G5) مع سحب على مدار الساعة (رسوم 0 لبنك BSI).",
		},
		{
			keys: []string{"paspor", "passport", "mrz", "doa", "thawaf", "manasik", "kabah", "جواز", "دعاء"},
			id:   "Paspor Umroh/Haji wajib berlaku minimal 6 bulan (dapat dicek dengan AI OCR Paspor), dan panduan doa tersedia offline di menu Voice Doa Ka'bah.",
			en:   "Umrah/Hajj passports must be valid for at least 6 months (verifiable via AI Passport OCR), and offline prayers are available in Ka'bah Voice Dua.",
			ar:   "يشترط صلاحية الجواز لمدة 6 أشهر على الأقل (عبر قارئ الجواز بالذكاء الاصطناعي)، وتتوفر الأدعية دون إنترنت في صوت دعاء الكعبة.",
		},
		{
			keys: []string{"assalamualaikum", "salam", "halo", "hai", "hello", "anidar", "السلام", "مرحبا"},
			id:   "Wa'alaikumussalam! Saya Asisten Anidar Haji & Umroh. Silakan tanya seputar Paket Umroh, Haji, Pembayaran DP, Kemitraan/Ujroh, atau Paspor.",
			en:   "Wa'alaikumussalam! I am the Anidar Hajj & Umrah Assistant. Feel free to ask about Umrah Packages, Hajj, DP Payment, Partnership/Ujroh, or Passports.",
			ar:   "وعليكم السلام! أنا مساعد أنيدار للحج والعمرة. تفضل بالسؤال عن باقات العمرة والحج والدفع والشراكة والجواز.",
		},
	}

	if !wantsWA {
		for _, e := range entries {
			for _, kw := range e.keys {
				if strings.Contains(q, kw) {
					reply := e.id
					if locale == "en" {
						reply = e.en
					} else if locale == "ar" {
						reply = e.ar
					}
					return ChatbotResponse{Reply: reply, RedirectWhatsApp: false, Source: "knowledge_base"}
				}
			}
		}
	}

	waURL := buildWhatsAppRedirectURL(question)
	reply := "Pertanyaan Anda berada di luar cakupan informasi Anidar Haji & Umroh atau memerlukan bantuan CS langsung. Silakan lanjutkan melalui WhatsApp resmi kami:"
	if locale == "en" {
		reply = "This question is outside the Anidar Hajj & Umrah assistant scope or requires direct CS support. Please continue via our official WhatsApp:"
	} else if locale == "ar" {
		reply = "هذا السؤال خارج نطاق مساعد أنيدار للحج والعمرة أو يتطلب مساعدة مباشرة من خدمة العملاء. يرجى المتابعة عبر واتساب الرسمي:"
	}
	return ChatbotResponse{
		Reply:            reply,
		RedirectWhatsApp: true,
		WhatsAppURL:      waURL,
		Source:           "whatsapp_redirect",
	}
}

func (h *ChatbotHandler) callGemini(ctx context.Context, apiKey, question, locale string) (ChatbotResponse, error) {
	langInstruction := "Indonesian"
	if locale == "en" {
		langInstruction = "English"
	} else if locale == "ar" {
		langInstruction = "Arabic"
	}

	systemPrompt := fmt.Sprintf(
		"You are the official smart assistant for Anidar Travel (Smart Syariah Umrah & Hajj Ecosystem). "+
			"ONLY answer questions related to Anidar Travel, Umroh packages (Reguler, VIP Ramadhan, Plus Turki, DP Keagenan), "+
			"Hajj (Haji Khusus / Furoda), DP payment & savings (VA, QRIS, Manual Transfer), Partnership/Mitra Ujroh 5-Pos Zero-Deficit & 24/7 withdrawal (BSI Rp 0 fee), "+
			"Passport MRZ 6-month requirement, and Voice Doa Ka'bah. "+
			"Reply concisely and politely in %s. "+
			"CRITICAL RULE: If the user asks about ANYTHING outside Anidar Travel, Hajj, or Umroh (for example general trivia, weather, sports, coding, politics, unrelated businesses), "+
			"OR if they ask to speak with human CS/Admin/WhatsApp, "+
			"you MUST start your response with the exact tag [OUT_OF_SCOPE] followed by a short polite sentence directing them to Anidar's official WhatsApp Admin.",
		langInstruction,
	)

	payload := map[string]interface{}{
		"systemInstruction": map[string]interface{}{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]interface{}{
			{
				"role":  "user",
				"parts": []map[string]string{{"text": question}},
			},
		},
		"generationConfig": map[string]interface{}{
			"temperature":     0.3,
			"maxOutputTokens": 350,
		},
	}

	bodyBytes, _ := json.Marshal(payload)
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + url.QueryEscape(apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return ChatbotResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return ChatbotResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return ChatbotResponse{}, fmt.Errorf("gemini status %d: %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return ChatbotResponse{}, err
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return ChatbotResponse{}, fmt.Errorf("empty gemini response")
	}

	text := strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
	if strings.Contains(text, "[OUT_OF_SCOPE]") {
		clean := strings.TrimSpace(strings.ReplaceAll(text, "[OUT_OF_SCOPE]", ""))
		return ChatbotResponse{
			Reply:            clean,
			RedirectWhatsApp: true,
			WhatsAppURL:      buildWhatsAppRedirectURL(question),
			Source:           "gemini",
		}, nil
	}

	return ChatbotResponse{
		Reply:            text,
		RedirectWhatsApp: false,
		Source:           "gemini",
	}, nil
}

// HandleChat handles POST /api/v1/public/chatbot using Gemini AI with WhatsApp fallback.
func (h *ChatbotHandler) HandleChat(c *gin.Context) {
	var req ChatbotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, "Pertanyaan tidak boleh kosong", err.Error())
		return
	}

	locale := strings.ToLower(strings.TrimSpace(req.Locale))
	if locale != "en" && locale != "ar" {
		locale = "id"
	}

	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey != "" {
		if res, err := h.callGemini(c.Request.Context(), apiKey, req.Message, locale); err == nil && res.Reply != "" {
			utils.JSONSuccess(c, http.StatusOK, "Berhasil memproses pertanyaan chatbot", res)
			return
		}
	}

	res := fallbackChatbotReply(req.Message, locale)
	utils.JSONSuccess(c, http.StatusOK, "Berhasil memproses pertanyaan chatbot", res)
}
