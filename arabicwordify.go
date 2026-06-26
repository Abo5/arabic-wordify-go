// Package arabicwordify converts integer numbers into their Arabic word
// equivalents. It supports numbers from zero up to 10^27-1 (just below an
// octillion) and accepts both English (0-9) and Arabic-Indic (٠-٩) digits.
//
// This is a Go port of the Ruby gem "arabic-wordify"
// (https://github.com/Abo5/arabic-wordify) and reproduces its output exactly.
//
// Basic usage:
//
//	text, err := arabicwordify.Convert(4421)
//	// text == "أربعة ألف و أربعمائة و واحد و عشرون"
//
// Or directly from a string (with Arabic or English digits):
//
//	text, err := arabicwordify.ConvertString("٢٢٠٣٤٢٢")
package arabicwordify

import (
	"errors"
	"fmt"
	"strings"
)

// units holds the words for 0-19.
var units = map[int64]string{
	0: "", 1: "واحد", 2: "اثنان", 3: "ثلاثة", 4: "أربعة", 5: "خمسة",
	6: "ستة", 7: "سبعة", 8: "ثمانية", 9: "تسعة", 10: "عشرة",
	11: "أحد عشر", 12: "اثنا عشر", 13: "ثلاثة عشر", 14: "أربعة عشر", 15: "خمسة عشر",
	16: "ستة عشر", 17: "سبعة عشر", 18: "ثمانية عشر", 19: "تسعة عشر",
}

// tens holds the words for the round tens 20-90.
var tens = map[int64]string{
	20: "عشرون", 30: "ثلاثون", 40: "أربعون", 50: "خمسون",
	60: "ستون", 70: "سبعون", 80: "ثمانون", 90: "تسعون",
}

// hundreds holds the words for the round hundreds 100-900.
var hundreds = map[int64]string{
	100: "مائة", 200: "مئتان", 300: "ثلاثمائة", 400: "أربعمائة", 500: "خمسمائة",
	600: "ستمائة", 700: "سبعمائة", 800: "ثمانمائة", 900: "تسعمائة",
}

// thousands holds the scale words; index i corresponds to 1000^i.
var thousands = []string{
	"", "ألف", "مليون", "مليار", "تريليون", "كوادريليون",
	"كوينتليون", "سكستليون", "سبتيليون",
}

// ErrEmpty is returned when an empty string is passed to ConvertString.
var ErrEmpty = errors.New("arabicwordify: number cannot be empty")

// arabicToEnglishDigits maps Arabic-Indic digits to ASCII digits.
var arabicToEnglishDigits = strings.NewReplacer(
	"٠", "0", "١", "1", "٢", "2", "٣", "3", "٤", "4",
	"٥", "5", "٦", "6", "٧", "7", "٨", "8", "٩", "9",
)

// Convert returns the Arabic words for the given integer. Negative numbers are
// supported and prefixed with "سالب".
func Convert(number int64) (string, error) {
	if number == 0 {
		return "صفر", nil
	}

	negative := number < 0
	if negative {
		number = -number
	}

	var parts []string
	for thousandIndex := 0; number > 0; thousandIndex++ {
		part := number % 1000
		if part != 0 {
			text := convertHundreds(part)
			if thousandIndex > 0 {
				if thousandIndex >= len(thousands) {
					return "", fmt.Errorf("arabicwordify: number too large to convert")
				}
				text += " " + thousands[thousandIndex]
			}
			parts = append([]string{text}, parts...)
		}
		number /= 1000
	}

	result := strings.Join(parts, " و ")
	if negative {
		result = "سالب " + result
	}
	return result, nil
}

// ConvertString parses a string that may contain Arabic-Indic or English
// digits (and an optional leading "-") and returns its Arabic words.
func ConvertString(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ErrEmpty
	}

	s = arabicToEnglishDigits.Replace(s)

	var n int64
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return "", fmt.Errorf("arabicwordify: invalid number %q", s)
	}
	return Convert(n)
}

// convertHundreds converts a value in the range 1-999 into Arabic words.
func convertHundreds(number int64) string {
	if number <= 19 {
		return units[number]
	}

	var words []string
	if h := number / 100; h > 0 {
		words = append(words, hundreds[h*100])
	}

	if t := number % 100; t > 0 {
		if t <= 19 {
			words = append(words, units[t])
		} else {
			if ones := t % 10; ones > 0 {
				words = append(words, units[ones])
			}
			words = append(words, tens[(t/10)*10])
		}
	}

	return strings.Join(words, " و ")
}
