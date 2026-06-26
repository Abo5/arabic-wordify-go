package arabicwordify

import "strings"

// arabicDigitWords spells single digits, used for reading a decimal fraction
// digit by digit after the word "فاصلة".
var arabicDigitWords = map[rune]string{
	'0': "صفر", '1': "واحد", '2': "اثنان", '3': "ثلاثة", '4': "أربعة",
	'5': "خمسة", '6': "ستة", '7': "سبعة", '8': "ثمانية", '9': "تسعة",
}

// ConvertDecimal converts a decimal number string such as "12.45" into Arabic
// words, reading the integer part normally and the fractional part digit by
// digit after the word "فاصلة" (comma/point).
//
//	ConvertDecimal("12.45") // "اثنا عشر فاصلة أربعة خمسة"
func ConvertDecimal(s string) (string, error) {
	s = strings.TrimSpace(arabicToEnglishDigits.Replace(s))
	if s == "" {
		return "", ErrEmpty
	}

	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	// Accept both "." and the Arabic decimal separator "٫".
	s = strings.ReplaceAll(s, "٫", ".")
	intPart, fracPart, hasFrac := strings.Cut(s, ".")
	if intPart == "" {
		intPart = "0"
	}

	intWords, err := ConvertString(intPart)
	if err != nil {
		return "", err
	}

	if hasFrac && strings.Trim(fracPart, "0") != "" {
		var digits []string
		for _, r := range fracPart {
			w, ok := arabicDigitWords[r]
			if !ok {
				return "", ErrEmpty
			}
			digits = append(digits, w)
		}
		intWords += " فاصلة " + strings.Join(digits, " ")
	}

	if negative {
		intWords = "سالب " + intWords
	}
	return intWords, nil
}

// femaleOnes holds the feminine forms of the units 1-19 (used for counting
// feminine nouns: واحدة، اثنتان، ثلاث ...).
var femaleOnes = map[int64]string{
	0: "", 1: "واحدة", 2: "اثنتان", 3: "ثلاث", 4: "أربع", 5: "خمس",
	6: "ست", 7: "سبع", 8: "ثمان", 9: "تسع", 10: "عشر",
	11: "إحدى عشرة", 12: "اثنتا عشرة", 13: "ثلاث عشرة", 14: "أربع عشرة",
	15: "خمس عشرة", 16: "ست عشرة", 17: "سبع عشرة", 18: "ثماني عشرة",
	19: "تسع عشرة",
}

// ConvertGender converts a number 0-999 using gender-correct unit words. For
// Masculine it matches Convert; for Feminine it uses the feminine unit forms
// (e.g. ثلاث instead of ثلاثة).
//
//	ConvertGender(3, Feminine) // "ثلاث"
func ConvertGender(n int64, g Gender) (string, error) {
	if g == Masculine {
		return Convert(n)
	}
	if n == 0 {
		return "صفر", nil
	}
	if n < 0 || n > 999 {
		// Feminine agreement is most meaningful for small counts; fall back
		// to the masculine spelling for larger values.
		return Convert(n)
	}
	return convertHundredsFeminine(n), nil
}

// convertHundredsFeminine mirrors convertHundreds using feminine unit forms.
func convertHundredsFeminine(number int64) string {
	if number <= 19 {
		return femaleOnes[number]
	}

	var words []string
	if h := number / 100; h > 0 {
		words = append(words, hundreds[h*100])
	}
	if t := number % 100; t > 0 {
		if t <= 19 {
			words = append(words, femaleOnes[t])
		} else {
			if ones := t % 10; ones > 0 {
				words = append(words, femaleOnes[ones])
			}
			words = append(words, tens[(t/10)*10])
		}
	}
	return strings.Join(words, " و ")
}
