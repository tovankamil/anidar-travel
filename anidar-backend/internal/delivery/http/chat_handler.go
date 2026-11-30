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

type ChatHandler struct {
	httpClient *http.Client
}

func NewChatHandler() *ChatHandler {
	return &ChatHandler{
		httpClient: &http.Client{Timeout: 8 * time.Second},
	}
}

type PublicChatRequest struct {
	Message string `json:"message" binding:"required"`
	Locale  string `json:"locale"`
}

type PublicChatResponse struct {
	Reply            string `json:"reply"`
	RedirectWhatsApp bool   `json:"redirect_whatsapp"`
	WhatsAppURL      string `json:"whatsapp_url,omitempty"`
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

func fallbackChatReply(query, locale string) PublicChatResponse {
	lower := strings.ToLower(query)
	isHajiUmroh := strings.Contains(lower, "umroh") ||
		strings.Contains(lower, "umrah") ||
		strings.Contains(lower, "haji") ||
		strings.Contains(lower, "hajj") ||
		strings.Contains(lower, "anidar") ||
		strings.Contains(lower, "dp") ||
		strings.Contains(lower, "ujroh") ||
		strings.Contains(lower, "paspor") ||
		strings.Contains(lower, "paket") ||
		strings.Contains(lower, "doa") ||
		strings.Contains(lower, "عمرة") ||
		strings.Contains(lower, "حج")

	if isHajiUmroh {
		reply := "Anidar Travel menyediakan Paket Umroh Reguler, VIP Ramadhan, Plus Turki, Paket DP Keagenan, serta layanan Haji Khusus/Furoda. DP Umroh sebesar Rp 1.000.000 dengan sistem 5-Pos Zero-Deficit, AI OCR Paspor (minimal berlaku 6 bulan), dan Voice Doa Ka'bah."
		if locale == "en" {
			reply = "Anidar Travel offers Regular Umrah, VIP Ramadhan, Plus Turkey, Agency DP Packages, and Special/Furoda Hajj. Umrah DP is Rp 1,000,000 under the 5-Pos Zero-Deficit model, with AI Passport OCR (>= 6 months validity) and Ka'bah Voice Dua."
		} else if locale == "ar" {
			reply = "توفر أنيدار ترافل باقات العمرة العادية وعمرة رمضان VIP وتركيا والحج الخاص. العربون مليون روبية بنظام 5 بنود مع فحص الجواز بالذكاء الاصطناعي وأدعية الكعبة الصوتية."
		}
		return PublicChatResponse{
			Reply:            reply,
			RedirectWhatsApp: false,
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

// PublicChat answers Anidar Travel Hajj & Umrah questions via Gemini API and redirects off-topic queries to WhatsApp.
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

	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar berhasil dibuat (fallback)", fallbackChatReply(query, locale))
		return
	}

	langName := "Indonesian"
	if locale == "en" {
		langName = "English"
	} else if locale == "ar" {
		langName = "Arabic"
	}

	sysPrompt := fmt.Sprintf(`You are the official Anidar Travel Smart Assistant for Hajj, Umrah, and Shariah Partnership (Kemitraan Syiar).
Reply strictly in %s.
ONLY answer questions related to:
- Anidar Travel, Umrah packages (Reguler, VIP Ramadhan, Plus Turki, DP Keagenan)
- Hajj (Haji Khusus / Furoda), manasik, Voice Doa Ka'bah
- DP payment (Rp 1,000,000), Umrah savings, Virtual Account, QRIS, manual transfer
- 5-Pos Zero-Deficit partnership/Ujroh system, Golden Ka'bah Badge, 24/7 withdrawal (BSI free, non-BSI Rp 6,500)
- Passport requirements (minimum 6 months validity, ICAO 9303 MRZ OCR)

If the user asks ANYTHING outside Anidar Travel / Hajj / Umrah (e.g., cooking, coding, weather, politics, sports, math, general trivia), OR explicitly asks to talk to human CS / WhatsApp / Admin, set "redirect_whatsapp": true and politely tell them to continue via our official WhatsApp Admin.
Respond strictly as a JSON object: {"reply": "<concise helpful answer>", "redirect_whatsapp": <true|false>}.`, langName)

	gReq := geminiRequest{
		SystemInstruction: &geminiContent{Parts: []geminiPart{{Text: sysPrompt}}},
		Contents:          []geminiContent{{Parts: []geminiPart{{Text: query}}}},
		GenerationConfig: &geminiGenCfg{
			Temperature:      0.3,
			ResponseMimeType: "application/json",
		},
	}

	bodyBytes, err := json.Marshal(gReq)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal menyusun permintaan AI", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=%s",
		url.QueryEscape(apiKey),
	)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "Gagal membuat request Gemini", err.Error())
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		utils.JSONError(c, http.StatusBadGateway, "Gagal menghubungi Gemini API", err.Error())
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		utils.JSONError(c, http.StatusBadGateway, "Gemini API mengembalikan status non-2xx", string(respBody))
		return
	}

	var gResp geminiResponse
	if err := json.Unmarshal(respBody, &gResp); err != nil || len(gResp.Candidates) == 0 || len(gResp.Candidates[0].Content.Parts) == 0 {
		utils.JSONError(c, http.StatusBadGateway, "Respon Gemini API tidak valid", nil)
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
	}
	if parsed.RedirectWhatsApp {
		out.WhatsAppURL = buildCSWhatsAppURL(query, locale)
	}

	utils.JSONSuccess(c, http.StatusOK, "Respon asisten Anidar berhasil dibuat", out)
}
