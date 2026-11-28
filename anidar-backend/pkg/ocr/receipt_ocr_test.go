package ocr

import (
	"testing"
)

func TestReceiptOCR_ComprehensiveScenarios(t *testing.T) {
	parser := NewReceiptParser()

	t.Run("Scenario 1: BSI Mobile Banking Receipt", func(t *testing.T) {
		raw := `
========================================
       BANK SYARIAH INDONESIA
          BUKTI TRANSFER
========================================
Tanggal     : 24/11/2026 14:35:10
No. Ref     : BSI-TRX-88991234
Pengirim    : AHMAD FAUZI
Bank Tujuan : BANK SYARIAH INDONESIA
Nominal     : Rp 1.000.000,00
Biaya Admin : Rp 0
Total       : Rp 1.000.000,00
Status      : BERHASIL
========================================
      Terima kasih telah bertransaksi
`
		res := parser.ParseReceiptText(raw, 1000000.00)

		if res.DetectedBank != "BSI" {
			t.Errorf("Expected Bank BSI, got '%s'", res.DetectedBank)
		}
		if res.DetectedAmount != 1000000.00 {
			t.Errorf("Expected amount 1000000, got %.2f", res.DetectedAmount)
		}
		if !res.AmountMatched {
			t.Errorf("Expected AmountMatched to be true")
		}
		if res.DetectedRefNo != "BSI-TRX-88991234" {
			t.Errorf("Expected ref 'BSI-TRX-88991234', got '%s'", res.DetectedRefNo)
		}
		if res.SenderName != "AHMAD FAUZI" {
			t.Errorf("Expected sender 'AHMAD FAUZI', got '%s'", res.SenderName)
		}
		if !res.IsSuccess {
			t.Errorf("Expected IsSuccess to be true")
		}
		if res.ConfidenceScore < 0.90 {
			t.Errorf("Expected ConfidenceScore >= 0.90, got %.2f", res.ConfidenceScore)
		}
		if res.TransferDate == nil {
			t.Errorf("Expected TransferDate to be parsed")
		} else {
			expectedYear := 2026
			if res.TransferDate.Year() != expectedYear {
				t.Errorf("Expected year %d, got %d", expectedYear, res.TransferDate.Year())
			}
		}
	})

	t.Run("Scenario 2: BCA ATM Slip Receipt", func(t *testing.T) {
		raw := `
        ATM BANK CENTRAL ASIA
          24/11/26 10:15:00
          RECORD 90123
DARI REKENING  : 0123456789
PENGIRIM       : SITI AMINAH
NO REF         : FT2632810992
TRANSFER KE    : 77071987654321
JUMLAH         : Rp. 1.000.000
STATUS         : TRANSAKSI BERHASIL
`
		res := parser.ParseReceiptText(raw, 1000000.00)

		if res.DetectedBank != "BCA" {
			t.Errorf("Expected Bank BCA, got '%s'", res.DetectedBank)
		}
		if res.DetectedAmount != 1000000.00 {
			t.Errorf("Expected amount 1000000, got %.2f", res.DetectedAmount)
		}
		if !res.AmountMatched {
			t.Errorf("Expected AmountMatched to be true")
		}
		if res.DetectedRefNo == "" {
			t.Errorf("Expected ref to be detected")
		}
		if !res.IsSuccess {
			t.Errorf("Expected IsSuccess to be true")
		}
		if res.ConfidenceScore < 0.80 {
			t.Errorf("Expected high confidence score, got %.2f", res.ConfidenceScore)
		}
	})

	t.Run("Scenario 3: Mandiri / BRI / BNI Detection", func(t *testing.T) {
		banks := []struct {
			name   string
			text   string
			expect string
		}{
			{"Mandiri", "LIVIN BY MANDIRI TRANSFER SUKSES NOMINAL: Rp 1000000 REF: MANDIRI-991", "MANDIRI"},
			{"BRI", "BRImo TRANSFER BERHASIL BANK RAKYAT INDONESIA JUMLAH Rp 1.000.000 REF: BRIMO-123", "BRI"},
			{"BNI", "BNI Mobile Banking TRANSAKSI BERHASIL Rp 1.000.000 NO REF: BNI-771", "BNI"},
		}

		for _, b := range banks {
			res := parser.ParseReceiptText(b.text, 1000000.00)
			if res.DetectedBank != b.expect {
				t.Errorf("[%s] Expected %s, got %s", b.name, b.expect, res.DetectedBank)
			}
			if res.DetectedAmount != 1000000.00 {
				t.Errorf("[%s] Expected amount 1000000, got %.2f", b.name, res.DetectedAmount)
			}
			if !res.AmountMatched {
				t.Errorf("[%s] Expected AmountMatched = true", b.name)
			}
		}
	})

	t.Run("Scenario 4: Mismatched Nominal Detection", func(t *testing.T) {
		raw := `
BANK SYARIAH INDONESIA
JUMLAH: Rp 500.000
NO REF: 12345
STATUS: BERHASIL
`
		res := parser.ParseReceiptText(raw, 1000000.00)

		if res.DetectedAmount != 500000.00 {
			t.Errorf("Expected detected amount 500000, got %.2f", res.DetectedAmount)
		}
		if res.AmountMatched {
			t.Errorf("Expected AmountMatched to be false because 500k != 1000k")
		}
	})

	t.Run("Scenario 5: Byte input / Binary receipt", func(t *testing.T) {
		raw := []byte("BUKTI TRANSFER BANK BSI NOMINAL: Rp 1.000.000 STATUS: BERHASIL REF: 99881122")
		res := parser.ParseReceipt(raw, "", 1000000.00)

		if res.DetectedBank != "BSI" {
			t.Errorf("Expected BSI, got %s", res.DetectedBank)
		}
		if res.DetectedAmount != 1000000.00 {
			t.Errorf("Expected 1000000, got %.2f", res.DetectedAmount)
		}
		if !res.AmountMatched {
			t.Errorf("Expected AmountMatched = true")
		}
	})
}
