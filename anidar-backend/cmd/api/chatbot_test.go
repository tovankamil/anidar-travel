package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicChatbotEndpoint_HajiUmrohAndWhatsAppRedirect(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "") // Test deterministic fallback without external network dependency
	t.Setenv("WHATSAPP_CS_NUMBER", "6282292301999")

	router, _ := setupTestEngine(t)

	// 1. In-scope Umroh question -> answers directly without WhatsApp redirect
	inScopeBody, _ := json.Marshal(map[string]string{
		"message": "Apa saja paket umroh di Anidar?",
		"locale":  "id",
	})
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/public/chatbot", bytes.NewReader(inScopeBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 on in-scope chatbot query, got %d (%s)", w1.Code, w1.Body.String())
	}

	var resp1 struct {
		Success bool `json:"success"`
		Data    struct {
			Reply            string `json:"reply"`
			RedirectWhatsApp bool   `json:"redirect_whatsapp"`
			WhatsAppURL      string `json:"whatsapp_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &resp1); err != nil {
		t.Fatalf("failed to unmarshal chatbot response: %v", err)
	}
	if resp1.Data.RedirectWhatsApp {
		t.Fatalf("expected redirect_whatsapp=false for Umroh question, got true")
	}
	if !strings.Contains(resp1.Data.Reply, "Umroh") {
		t.Fatalf("expected Umroh answer, got: %s", resp1.Data.Reply)
	}

	// 2. Out-of-scope question -> redirects to WhatsApp 6282292301999
	outScopeBody, _ := json.Marshal(map[string]string{
		"message": "Berapa harga saham emas hari ini?",
		"locale":  "id",
	})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/public/chatbot", bytes.NewReader(outScopeBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on out-of-scope chatbot query, got %d (%s)", w2.Code, w2.Body.String())
	}
	var resp2 struct {
		Success bool `json:"success"`
		Data    struct {
			Reply            string `json:"reply"`
			RedirectWhatsApp bool   `json:"redirect_whatsapp"`
			WhatsAppURL      string `json:"whatsapp_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("failed to unmarshal out-of-scope chatbot response: %v", err)
	}
	if !resp2.Data.RedirectWhatsApp {
		t.Fatalf("expected redirect_whatsapp=true for out-of-scope question")
	}
	if !strings.Contains(resp2.Data.WhatsAppURL, "https://wa.me/6282292301999?text=") {
		t.Fatalf("expected WhatsApp URL for 6282292301999, got %s", resp2.Data.WhatsAppURL)
	}
}
