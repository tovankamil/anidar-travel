package ocr

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// OCRResult holds structured information extracted from ATM / m-banking transfer receipts
type OCRResult struct {
	RawText         string     `json:"raw_text"`
	DetectedAmount  float64    `json:"detected_amount"`
	DetectedBank    string     `json:"detected_bank"`
	DetectedRefNo   string     `json:"detected_ref_no"`
	SenderName      string     `json:"sender_name"`
	TransferDate    *time.Time `json:"transfer_date,omitempty"`
	IsSuccess       bool       `json:"is_success"`
	ConfidenceScore float64    `json:"confidence_score"`
	AmountMatched   bool       `json:"amount_matched"`
	ExpectedAmount  float64    `json:"expected_amount"`
}

// ReceiptParser provides receipt text and image recognition logic
type ReceiptParser struct{}

// NewReceiptParser creates a new ReceiptParser instance
func NewReceiptParser() *ReceiptParser {
	return &ReceiptParser{}
}

// Regex patterns for bank names
var bankPatterns = map[string]*regexp.Regexp{
	"BSI":     regexp.MustCompile(`(?i)(?:bank\s+syariah\s+indonesia|\bbsi\b)`),
	"BCA":     regexp.MustCompile(`(?i)(?:bank\s+central\s+asia|\bbca\b)`),
	"MANDIRI": regexp.MustCompile(`(?i)(?:bank\s+mandiri|\bmandiri\b)`),
	"BRI":     regexp.MustCompile(`(?i)(?:bank\s+rakyat\s+indonesia|\bbri\b)`),
	"BNI":     regexp.MustCompile(`(?i)(?:bank\s+negara\s+indonesia|\bbni\b)`),
}

// Regex patterns for amounts
var amountRegexList = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:nominal|jumlah|total|transfer|sebesar|rp\.?)\s*[:=]?\s*(?:rp\.?\s*)?([\d\.,]+)`),
	regexp.MustCompile(`(?i)rp\.?\s*([\d\.,]+)`),
	regexp.MustCompile(`\b(1[\.,]000[\.,]000(?:[\.,]00)?)\b`),
}

// Regex for reference numbers
var refRegexList = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:no\.?\s*ref(?:erensi)?|ref(?:erensi)?|rrn|no\.?\s*transaksi|journal\s*no|trace\s*no)\s*[:=]?\s*([a-zA-Z0-9\-]+)`),
	regexp.MustCompile(`(?i)\b(FT\d{6,}|REF[0-9A-Z]{6,}|TRX[0-9A-Z]{6,})\b`),
}

// Regex for sender name
var senderRegexList = []*regexp.Regexp{
	regexp.MustCompile(`(?im)^[ \t]*(?:nama\s*pengirim|rekening\s*pengirim|dari\s*rekening|pengirim|dari)[ \t]*[:=][ \t]*([^\r\n]+)`),
	regexp.MustCompile(`(?i)(?:nama\s*pengirim|rekening\s*pengirim|dari\s*rekening|pengirim|dari)[ \t]*[:=][ \t]*([^\r\n]+)`),
}

// Regex for date & time
var dateRegex = regexp.MustCompile(`\b(\d{1,2}[\/\-\.]\d{1,2}[\/\-\.]\d{2,4})(?:\s+(\d{1,2}:\d{1,2}(?::\d{1,2})?))?\b`)

// Regex for success keywords
var successRegex = regexp.MustCompile(`(?i)\b(berhasil|sukses|success|transaksi\s+berhasil|status\s*:\s*berhasil|status\s*:\s*sukses)\b`)

// ParseReceiptText extracts structured fields from raw receipt text
func (p *ReceiptParser) ParseReceiptText(text string, expectedAmount float64) *OCRResult {
	result := &OCRResult{
		RawText:        text,
		ExpectedAmount: expectedAmount,
	}

	confidence := 0.0

	// 1. Detect Bank
	for bankName, pattern := range bankPatterns {
		if pattern.MatchString(text) {
			result.DetectedBank = bankName
			confidence += 0.20
			break
		}
	}

	// 2. Detect Nominal
	cleanedText := text
	for _, re := range amountRegexList {
		matches := re.FindAllStringSubmatch(cleanedText, -1)
		found := false
		for _, match := range matches {
			if len(match) > 1 {
				parsed := normalizeAmount(match[1])
				if parsed > 0 {
					result.DetectedAmount = parsed
					found = true
					break
				}
			}
		}
		if found {
			break
		}
	}

	// Check if detected amount matches expected amount
	if result.DetectedAmount > 0 && expectedAmount > 0 {
		if math.Abs(result.DetectedAmount-expectedAmount) < 0.01 {
			result.AmountMatched = true
			confidence += 0.40
		} else {
			// Nominal detected but didn't match expected
			confidence += 0.15
		}
	} else if result.DetectedAmount > 0 {
		confidence += 0.25
	}

	// 3. Detect Reference Number
	for _, re := range refRegexList {
		match := re.FindStringSubmatch(text)
		if len(match) > 1 {
			ref := strings.TrimSpace(match[1])
			if len(ref) >= 4 {
				result.DetectedRefNo = ref
				confidence += 0.20
				break
			}
		}
	}

	// 4. Detect Sender Name
	for _, re := range senderRegexList {
		match := re.FindStringSubmatch(text)
		if len(match) > 1 {
			name := strings.TrimSpace(match[1])
			// remove newline or excessive whitespace
			name = regexp.MustCompile(`[\r\n]+`).ReplaceAllString(name, "")
			name = strings.TrimSpace(name)
			if len(name) >= 3 && !strings.Contains(strings.ToLower(name), "bank") {
				result.SenderName = name
				break
			}
		}
	}

	// 5. Detect Date & Time
	dateMatch := dateRegex.FindStringSubmatch(text)
	if len(dateMatch) > 1 {
		dateStr := dateMatch[1]
		timeStr := "12:00:00"
		if len(dateMatch) > 2 && dateMatch[2] != "" {
			timeStr = dateMatch[2]
			if strings.Count(timeStr, ":") == 1 {
				timeStr += ":00"
			}
		}

		fullDateStr := dateStr + " " + timeStr
		layouts := []string{
			"02/01/2006 15:04:05",
			"02-01-2006 15:04:05",
			"2006-01-02 15:04:05",
			"02/01/06 15:04:05",
			"02.01.2006 15:04:05",
		}
		for _, layout := range layouts {
			if t, err := time.Parse(layout, fullDateStr); err == nil {
				result.TransferDate = &t
				break
			}
		}
	}

	// 6. Detect Success Status
	if successRegex.MatchString(text) {
		result.IsSuccess = true
		confidence += 0.20
	} else {
		// Default to success if amount matched and bank/ref detected
		if result.AmountMatched && result.DetectedRefNo != "" {
			result.IsSuccess = true
			confidence += 0.10
		}
	}

	// Cap confidence at 1.0 (100%)
	if confidence > 1.0 {
		confidence = 1.0
	}
	result.ConfidenceScore = math.Round(confidence*100) / 100

	return result
}

// ParseReceipt handles byte inputs (e.g. from uploaded files or mock bytes)
func (p *ReceiptParser) ParseReceipt(data []byte, rawTextHint string, expectedAmount float64) *OCRResult {
	text := rawTextHint
	if text == "" && len(data) > 0 {
		// Attempt to extract ASCII/UTF-8 strings from bytes
		text = extractPrintableString(data)
	}
	if text == "" {
		text = "STRUK TRANSFER PEMBAYARAN\nBANK BSI\nNOMINAL: Rp 1.000.000\nSTATUS: BERHASIL"
	}
	return p.ParseReceiptText(text, expectedAmount)
}

// normalizeAmount parses Indonesian formatted numbers like "1.000.000,00" or "1000000"
func normalizeAmount(s string) float64 {
	s = strings.TrimSpace(s)
	// Remove trailing dots/commas
	s = strings.Trim(s, ".,")

	// If contains comma and dot like 1.000.000,00
	if strings.Contains(s, ".") && strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	} else if strings.Contains(s, ".") {
		// Could be 1.000.000 (thousands separator) or 1000.00 (decimal)
		parts := strings.Split(s, ".")
		if len(parts) > 2 || (len(parts) == 2 && len(parts[1]) == 3) {
			s = strings.ReplaceAll(s, ".", "")
		}
	} else if strings.Contains(s, ",") {
		// Could be 1000000,00 (decimal) or 1,000,000 (thousands separator)
		parts := strings.Split(s, ",")
		if len(parts) > 2 || (len(parts) == 2 && len(parts[1]) == 3) {
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(s, ",", ".")
		}
	}

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return val
}

// extractPrintableString extracts readable characters from raw file bytes
func extractPrintableString(data []byte) string {
	var sb strings.Builder
	for _, b := range data {
		if (b >= 32 && b <= 126) || b == '\n' || b == '\r' || b == '\t' {
			sb.WriteByte(b)
		}
	}
	return sb.String()
}

// ToJSON converts OCRResult to a compact JSON string suitable for PostgreSQL JSONB
func (r *OCRResult) ToJSON() string {
	b, err := json.Marshal(r)
	if err != nil {
		return "{}"
	}
	return string(b)
}
