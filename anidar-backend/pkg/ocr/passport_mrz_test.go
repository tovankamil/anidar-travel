package ocr

import (
	"fmt"
	"testing"
	"time"
)

// buildTestMRZ constructs a valid 2x44 ICAO 9303 TD3 MRZ string with valid check digits
func buildTestMRZ(country, surname, givenNames, passportNo, nat, dobYYMMDD, sex, expiryYYMMDD, personalNo string) string {
	pad := func(s string, length int) string {
		if len(s) >= length {
			return s[:length]
		}
		for len(s) < length {
			s += "<"
		}
		return s
	}

	namePart := surname + "<<" + givenNames
	line1 := "P<" + pad(country, 3) + pad(namePart, 39)

	pField := pad(passportNo, 9)
	pCD, _ := ComputeICAO9303CheckDigit(pField)

	dCD, _ := ComputeICAO9303CheckDigit(dobYYMMDD)
	eCD, _ := ComputeICAO9303CheckDigit(expiryYYMMDD)

	persField := pad(personalNo, 14)
	persCD, _ := ComputeICAO9303CheckDigit(persField)

	compositeInput := fmt.Sprintf("%s%d%s%d%s%d%s%d",
		pField, pCD, dobYYMMDD, dCD, expiryYYMMDD, eCD, persField, persCD)
	compCD, _ := ComputeICAO9303CheckDigit(compositeInput)

	line2 := fmt.Sprintf("%s%d%s%s%d%s%s%d%s%d%d",
		pField, pCD, pad(nat, 3), dobYYMMDD, dCD, sex, expiryYYMMDD, eCD, persField, persCD, compCD)

	return line1 + "\n" + line2
}

func TestComputeICAO9303CheckDigit(t *testing.T) {
	// Standard ICAO 9303 example: "520727" -> 5*7 + 2*3 + 0*1 + 7*7 + 2*3 + 7*1 = 35+6+0+49+6+7 = 103 -> 3
	cd, err := ComputeICAO9303CheckDigit("520727")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cd != 3 {
		t.Errorf("expected check digit 3 for 520727, got %d", cd)
	}

	// Alphanumeric passport: "AB2134<<<" -> A(10)*7 + B(11)*3 + 2*1 + 1*7 + 3*3 + 4*1 + 0 + 0 + 0 = 70+33+2+7+9+4 = 125 -> 5
	cd2, err := ComputeICAO9303CheckDigit("AB2134<<<")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cd2 != 5 {
		t.Errorf("expected check digit 5 for AB2134<<<, got %d", cd2)
	}
}

func TestParseMRZ_ValidAndUmrahEligible(t *testing.T) {
	parser := NewPassportMRZParser()
	refDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	// Expiry 2028-12-15 (> 6 months from 2026-05-01)
	mrz := buildTestMRZ("IDN", "SANTOSO", "BUDI<AHMAD", "C1234567", "IDN", "850412", "M", "281215", "32010185041201")
	res, err := parser.ParseMRZAt(mrz, refDate)
	if err != nil {
		t.Fatalf("expected valid MRZ parse, got error: %v", err)
	}

	if !res.CheckDigitValid {
		t.Errorf("expected CheckDigitValid=true, got false (p=%v, dob=%v, exp=%v, pers=%v, comp=%v)",
			res.PassportCheckValid, res.DOBCheckValid, res.ExpiryCheckValid, res.PersonalCheckValid, res.CompositeValid)
	}
	if res.ConfidenceScore != 100.0 {
		t.Errorf("expected ConfidenceScore 100.0, got %.2f", res.ConfidenceScore)
	}
	if res.PassportNumber != "C1234567" {
		t.Errorf("expected PassportNumber C1234567, got %s", res.PassportNumber)
	}
	if res.FullName != "BUDI AHMAD SANTOSO" {
		t.Errorf("expected FullName 'BUDI AHMAD SANTOSO', got '%s'", res.FullName)
	}
	if res.IssuingCountry != "IDN" || res.Nationality != "IDN" {
		t.Errorf("expected IDN issuing/nationality, got %s / %s", res.IssuingCountry, res.Nationality)
	}
	if res.Sex != "M" {
		t.Errorf("expected Sex M, got %s", res.Sex)
	}
	if res.DateOfBirth.Format("2006-01-02") != "1985-04-12" {
		t.Errorf("expected DOB 1985-04-12, got %s", res.DateOfBirth.Format("2006-01-02"))
	}
	if res.ExpiryDate.Format("2006-01-02") != "2028-12-15" {
		t.Errorf("expected ExpiryDate 2028-12-15, got %s", res.ExpiryDate.Format("2006-01-02"))
	}
	if !res.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=true for 2028-12-15 vs ref 2026-05-01")
	}
}

func TestParseMRZ_NotUmrahEligibleUnder6Months(t *testing.T) {
	parser := NewPassportMRZParser()
	refDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	// Expiry 2026-09-15 (~4.5 months from 2026-05-01 -> ineligible)
	mrz := buildTestMRZ("IDN", "RAHMAWATI", "SITI", "A9876543", "IDN", "920820", "F", "260915", "")
	res, err := parser.ParseMRZAt(mrz, refDate)
	if err != nil {
		t.Fatalf("expected valid MRZ parse, got error: %v", err)
	}

	if !res.CheckDigitValid {
		t.Errorf("expected CheckDigitValid=true, got false")
	}
	if res.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=false for expiry 2026-09-15 (< 6 months from 2026-05-01)")
	}
}

func TestParseMRZ_Exact6MonthsBoundary(t *testing.T) {
	parser := NewPassportMRZParser()
	refDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	// Exactly 6 months: 2026-11-01 -> eligible
	mrzEligible := buildTestMRZ("IDN", "WIJAYA", "ANDI", "B1122334", "IDN", "900101", "M", "261101", "")
	res1, err := parser.ParseMRZAt(mrzEligible, refDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res1.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=true on exact 6-month boundary 2026-11-01")
	}

	// 1 day less than 6 months: 2026-10-31 -> ineligible
	mrzIneligible := buildTestMRZ("IDN", "WIJAYA", "ANDI", "B1122334", "IDN", "900101", "M", "261031", "")
	res2, err := parser.ParseMRZAt(mrzIneligible, refDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res2.IsUmrahEligible {
		t.Errorf("expected IsUmrahEligible=false on 2026-10-31 (1 day shy of 6 months)")
	}
}

func TestParseMRZ_TamperedCheckDigit(t *testing.T) {
	parser := NewPassportMRZParser()
	refDate := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	mrz := buildTestMRZ("IDN", "SANTOSO", "BUDI", "C1234567", "IDN", "850412", "M", "281215", "")
	// Corrupt the passport check digit (index 9 of line 2)
	bytesMRZ := []byte(mrz)
	line2Start := 45 // 44 + '\n'
	if bytesMRZ[line2Start+9] == '0' {
		bytesMRZ[line2Start+9] = '1'
	} else {
		bytesMRZ[line2Start+9] = '0'
	}

	res, err := parser.ParseMRZAt(string(bytesMRZ), refDate)
	if err != nil {
		t.Fatalf("expected parse to return result with CheckDigitValid=false, got error: %v", err)
	}
	if res.PassportCheckValid {
		t.Errorf("expected PassportCheckValid=false after tampering")
	}
	if res.CheckDigitValid {
		t.Errorf("expected CheckDigitValid=false after tampering")
	}
	if res.ConfidenceScore >= 100.0 {
		t.Errorf("expected ConfidenceScore < 100 after tampering, got %.2f", res.ConfidenceScore)
	}
}

func TestParseMRZ_InvalidFormat(t *testing.T) {
	parser := NewPassportMRZParser()
	if _, err := parser.ParseMRZ("SHORT\nMRZ"); err == nil {
		t.Errorf("expected error for invalid MRZ length")
	}
	if _, err := parser.ParseMRZ("V<IDNSANTOSO<<BUDI<<<<<<<<<<<<<<<<<<<<<<<<<<\nC1234567<8IDN8504125M2812155<<<<<<<<<<<<<<00"); err == nil {
		t.Errorf("expected error for non-passport document type 'V'")
	}
}
