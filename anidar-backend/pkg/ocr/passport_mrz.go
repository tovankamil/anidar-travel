package ocr

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidMRZFormat = errors.New("format MRZ TD3 tidak valid: harus terdiri dari 2 baris masing-masing 44 karakter")
	ErrInvalidMRZType   = errors.New("jenis dokumen MRZ bukan paspor (harus diawali 'P')")
	ErrInvalidMRZDate   = errors.New("format tanggal YYMMDD pada MRZ tidak valid")
)

// PassportMRZResult holds structured fields parsed from an ICAO 9303 TD3 (2x44) passport MRZ
type PassportMRZResult struct {
	DocumentCode       string    `json:"document_code"`
	IssuingCountry     string    `json:"issuing_country"`
	Surname            string    `json:"surname"`
	GivenNames         string    `json:"given_names"`
	FullName           string    `json:"full_name"`
	PassportNumber     string    `json:"passport_number"`
	Nationality        string    `json:"nationality"`
	DateOfBirth        time.Time `json:"date_of_birth"`
	Sex                string    `json:"sex"`
	ExpiryDate         time.Time `json:"expiry_date"`
	PersonalNumber     string    `json:"personal_number,omitempty"`
	MRZLine1           string    `json:"mrz_line1"`
	MRZLine2           string    `json:"mrz_line2"`
	PassportCheckValid bool      `json:"passport_check_valid"`
	DOBCheckValid      bool      `json:"dob_check_valid"`
	ExpiryCheckValid   bool      `json:"expiry_check_valid"`
	PersonalCheckValid bool      `json:"personal_check_valid"`
	CompositeValid     bool      `json:"composite_valid"`
	CheckDigitValid    bool      `json:"check_digit_valid"`
	IsUmrahEligible    bool      `json:"is_umrah_eligible"`
	MonthsUntilExpiry  float64   `json:"months_until_expiry"`
	ConfidenceScore    float64   `json:"confidence_score"`
}

// PassportMRZParser parses ICAO 9303 TD3 Machine Readable Passports
type PassportMRZParser struct{}

// NewPassportMRZParser creates a new PassportMRZParser instance
func NewPassportMRZParser() *PassportMRZParser {
	return &PassportMRZParser{}
}

// ComputeICAO9303CheckDigit computes the ICAO 9303 mod-10 check digit using repeating weights 7, 3, 1.
// Mapping: '<' = 0, '0'-'9' = 0-9, 'A'-'Z' = 10-35.
func ComputeICAO9303CheckDigit(input string) (int, error) {
	weights := [3]int{7, 3, 1}
	sum := 0

	for i, ch := range input {
		var val int
		switch {
		case ch == '<':
			val = 0
		case ch >= '0' && ch <= '9':
			val = int(ch - '0')
		case ch >= 'A' && ch <= 'Z':
			val = int(ch-'A') + 10
		default:
			return 0, fmt.Errorf("karakter MRZ tidak valid '%c' pada posisi %d", ch, i)
		}
		sum += val * weights[i%3]
	}

	return sum % 10, nil
}

// VerifyCheckDigit verifies a field against its expected check digit character ('0'-'9' or '<' as 0).
func VerifyCheckDigit(field string, checkChar byte) bool {
	computed, err := ComputeICAO9303CheckDigit(field)
	if err != nil {
		return false
	}

	var expected int
	switch {
	case checkChar == '<':
		// Per ICAO 9303, '<' in an empty optional data check digit position represents 0
		expected = 0
	case checkChar >= '0' && checkChar <= '9':
		expected = int(checkChar - '0')
	default:
		return false
	}

	return computed == expected
}

// ParseMRZ parses a 2-line TD3 MRZ string using time.Now() as reference date for Umrah eligibility.
func (p *PassportMRZParser) ParseMRZ(mrzText string) (*PassportMRZResult, error) {
	return p.ParseMRZAt(mrzText, time.Now())
}

// ParseMRZAt parses a 2-line TD3 MRZ string using a specific reference time (useful for deterministic testing).
func (p *PassportMRZParser) ParseMRZAt(mrzText string, referenceTime time.Time) (*PassportMRZResult, error) {
	line1, line2, err := extractTD3Lines(mrzText)
	if err != nil {
		return nil, err
	}

	if line1[0] != 'P' {
		return nil, ErrInvalidMRZType
	}

	docCode := cleanMRZField(line1[0:2])
	issuingCountry := cleanMRZField(line1[2:5])
	surname, givenNames, fullName := parseMRZName(line1[5:44])

	passportField := line2[0:9]
	passportNo := cleanMRZField(passportField)
	passportCD := line2[9]
	nationality := cleanMRZField(line2[10:13])

	dobField := line2[13:19]
	dobCD := line2[19]
	sex := cleanMRZField(line2[20:21])
	if sex == "" {
		sex = "X"
	}

	expiryField := line2[21:27]
	expiryCD := line2[27]
	personalField := line2[28:42]
	personalNo := cleanMRZField(personalField)
	personalCD := line2[42]
	compositeCD := line2[43]

	dob, err := parseMRZDate(dobField, referenceTime, true)
	if err != nil {
		return nil, fmt.Errorf("%w (tanggal lahir: %s)", ErrInvalidMRZDate, dobField)
	}

	expiry, err := parseMRZDate(expiryField, referenceTime, false)
	if err != nil {
		return nil, fmt.Errorf("%w (tanggal kadaluarsa: %s)", ErrInvalidMRZDate, expiryField)
	}

	passportValid := VerifyCheckDigit(passportField, passportCD)
	dobValid := VerifyCheckDigit(dobField, dobCD)
	expiryValid := VerifyCheckDigit(expiryField, expiryCD)
	personalValid := VerifyCheckDigit(personalField, personalCD)

	// ICAO 9303 composite check digit covers positions 1-10, 14-20, 22-43 (1-indexed)
	compositeInput := line2[0:10] + line2[13:20] + line2[21:43]
	compositeValid := VerifyCheckDigit(compositeInput, compositeCD)

	allCheckDigitsValid := passportValid && dobValid && expiryValid && personalValid && compositeValid

	// Saudi Arabia Umrah rule: passport must be valid for at least 6 months from today
	refDate := time.Date(referenceTime.Year(), referenceTime.Month(), referenceTime.Day(), 0, 0, 0, 0, time.UTC)
	minExpiryDate := refDate.AddDate(0, 6, 0)
	isUmrahEligible := !expiry.Before(minExpiryDate)

	monthsUntilExpiry := expiry.Sub(refDate).Hours() / (24.0 * 30.4375)

	// Confidence score (0 - 100)
	confidence := 40.0
	if passportValid {
		confidence += 15.0
	}
	if dobValid {
		confidence += 15.0
	}
	if expiryValid {
		confidence += 15.0
	}
	if personalValid {
		confidence += 5.0
	}
	if compositeValid {
		confidence += 10.0
	}

	return &PassportMRZResult{
		DocumentCode:       docCode,
		IssuingCountry:     issuingCountry,
		Surname:            surname,
		GivenNames:         givenNames,
		FullName:           fullName,
		PassportNumber:     passportNo,
		Nationality:        nationality,
		DateOfBirth:        dob,
		Sex:                sex,
		ExpiryDate:         expiry,
		PersonalNumber:     personalNo,
		MRZLine1:           line1,
		MRZLine2:           line2,
		PassportCheckValid: passportValid,
		DOBCheckValid:      dobValid,
		ExpiryCheckValid:   expiryValid,
		PersonalCheckValid: personalValid,
		CompositeValid:     compositeValid,
		CheckDigitValid:    allCheckDigitsValid,
		IsUmrahEligible:    isUmrahEligible,
		MonthsUntilExpiry:  monthsUntilExpiry,
		ConfidenceScore:    confidence,
	}, nil
}

func extractTD3Lines(raw string) (string, string, error) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")

	var candidates []string
	for _, l := range rawLines {
		cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(l), " ", ""))
		if cleaned != "" {
			candidates = append(candidates, cleaned)
		}
	}

	if len(candidates) == 2 && len(candidates[0]) == 44 && len(candidates[1]) == 44 {
		return candidates[0], candidates[1], nil
	}

	// Fallback: search for two consecutive 44-char lines where the first starts with 'P'
	for i := 0; i < len(candidates)-1; i++ {
		if len(candidates[i]) == 44 && len(candidates[i+1]) == 44 && strings.HasPrefix(candidates[i], "P") {
			return candidates[i], candidates[i+1], nil
		}
	}

	return "", "", ErrInvalidMRZFormat
}

func cleanMRZField(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "<", ""))
}

func parseMRZName(nameField string) (surname, givenNames, fullName string) {
	parts := strings.SplitN(nameField, "<<", 2)
	surname = normalizeNamePart(parts[0])
	if len(parts) > 1 {
		givenNames = normalizeNamePart(parts[1])
	}

	switch {
	case givenNames != "" && surname != "":
		fullName = givenNames + " " + surname
	case surname != "":
		fullName = surname
	default:
		fullName = givenNames
	}
	return surname, givenNames, fullName
}

func normalizeNamePart(s string) string {
	replaced := strings.ReplaceAll(s, "<", " ")
	fields := strings.Fields(replaced)
	return strings.Join(fields, " ")
}

func parseMRZDate(yymmdd string, ref time.Time, isDOB bool) (time.Time, error) {
	if len(yymmdd) != 6 {
		return time.Time{}, ErrInvalidMRZDate
	}

	yy, err := strconv.Atoi(yymmdd[0:2])
	if err != nil {
		return time.Time{}, ErrInvalidMRZDate
	}
	mm, err := strconv.Atoi(yymmdd[2:4])
	if err != nil {
		return time.Time{}, ErrInvalidMRZDate
	}
	dd, err := strconv.Atoi(yymmdd[4:6])
	if err != nil {
		return time.Time{}, ErrInvalidMRZDate
	}

	currentYY := ref.Year() % 100
	var year int
	if isDOB {
		if yy > currentYY {
			year = 1900 + yy
		} else {
			year = 2000 + yy
		}
	} else {
		// Expiry date: allow up to +20 years in future, otherwise 1900s
		if yy > currentYY+20 {
			year = 1900 + yy
		} else {
			year = 2000 + yy
		}
	}

	parsed := time.Date(year, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
	if parsed.Year() != year || int(parsed.Month()) != mm || parsed.Day() != dd {
		return time.Time{}, ErrInvalidMRZDate
	}

	return parsed, nil
}
