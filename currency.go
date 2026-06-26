package arabicwordify

import (
	"fmt"
	"math"
	"strings"
)

// Currency describes how an amount of money is spelled out in Arabic, including
// the grammatical forms of the main unit and the subunit (تفقيط).
type Currency struct {
	// Singular/Dual/Plural are the main-unit forms used for counts of
	// 1, 2 and 3-10 respectively (المفرد/المثنى/الجمع).
	Singular string
	Dual     string
	Plural   string

	// SubSingular/SubDual/SubPlural are the subunit forms (e.g. هللة).
	SubSingular string
	SubDual     string
	SubPlural   string

	// SubunitDigits is the number of decimal digits in the subunit
	// (2 for هللة/سنت, 3 for فلس in دينار).
	SubunitDigits int
}

// Predefined common Arabic currencies.
var (
	SAR = Currency{"ريال", "ريالان", "ريالات", "هللة", "هللتان", "هللات", 2}  // سعودي
	AED = Currency{"درهم", "درهمان", "دراهم", "فلس", "فلسان", "فلوس", 2}      // إماراتي
	QAR = Currency{"ريال", "ريالان", "ريالات", "درهم", "درهمان", "دراهم", 2}  // قطري
	EGP = Currency{"جنيه", "جنيهان", "جنيهات", "قرش", "قرشان", "قروش", 2}     // مصري
	KWD = Currency{"دينار", "ديناران", "دنانير", "فلس", "فلسان", "فلوس", 3}   // كويتي
	USD = Currency{"دولار", "دولاران", "دولارات", "سنت", "سنتان", "سنتات", 2} // أمريكي
)

// unitForm returns the correct noun form for counting n items, following the
// Arabic tamyiz rules: 1 → singular, 2 → dual, 3-10 → plural, 11+ → singular.
func unitForm(n int64, singular, dual, plural string) string {
	switch {
	case n == 1:
		return singular
	case n == 2:
		return dual
	case n >= 3 && n <= 10:
		return plural
	default:
		return singular
	}
}

// accusative returns the accusative (منصوب) singular form used for the tamyiz
// of numbers 11-99, e.g. "ريال" → "ريالاً", "هللة" → "هللةً".
func accusative(word string) string {
	switch {
	case strings.HasSuffix(word, "ة"),
		strings.HasSuffix(word, "ا"),
		strings.HasSuffix(word, "ى"),
		strings.HasSuffix(word, "ء"):
		return word + "ً"
	default:
		return word + "اً"
	}
}

// countWithUnit spells a count together with its noun, e.g. "خمسة ريالات".
func countWithUnit(n int64, singular, dual, plural string) (string, error) {
	noun := unitForm(n, singular, dual, plural)
	switch n {
	case 1:
		return noun + " واحد", nil
	case 2:
		return noun, nil
	default:
		words, err := Convert(n)
		if err != nil {
			return "", err
		}
		// Numbers whose last two digits are 11-99 take an accusative
		// singular tamyiz (e.g. ...و عشرون ريالاً).
		if r := n % 100; r >= 11 && r <= 99 {
			noun = accusative(noun)
		}
		return words + " " + noun, nil
	}
}

// ConvertCurrency spells out an amount of money, where major is the whole part
// and minor is the fractional (subunit) part. The result is wrapped with the
// classic "فقط ... لا غير" framing used on invoices and cheques.
//
//	ConvertCurrency(525, 50, SAR)
//	// "فقط خمسمائة و خمسة و عشرون ريالاً و خمسون هللة لا غير"
func ConvertCurrency(major, minor int64, c Currency) (string, error) {
	if major < 0 || minor < 0 {
		return "", fmt.Errorf("arabicwordify: currency amounts cannot be negative")
	}

	var parts []string
	if major > 0 {
		mj, err := countWithUnit(major, c.Singular, c.Dual, c.Plural)
		if err != nil {
			return "", err
		}
		parts = append(parts, mj)
	}
	if minor > 0 {
		mn, err := countWithUnit(minor, c.SubSingular, c.SubDual, c.SubPlural)
		if err != nil {
			return "", err
		}
		parts = append(parts, mn)
	}

	if len(parts) == 0 {
		return "صفر " + c.Singular + " لا غير", nil
	}
	return "فقط " + strings.Join(parts, " و ") + " لا غير", nil
}

// ConvertCurrencyString parses an amount such as "525.50" and spells it out in
// the given currency, respecting the currency's number of subunit digits.
func ConvertCurrencyString(amount string, c Currency) (string, error) {
	amount = strings.TrimSpace(arabicToEnglishDigits.Replace(amount))
	if amount == "" {
		return "", ErrEmpty
	}

	f, err := parseAmount(amount)
	if err != nil {
		return "", err
	}

	digits := c.SubunitDigits
	if digits <= 0 {
		digits = 2
	}
	scale := int64(math.Pow10(digits))
	total := int64(math.Round(f * float64(scale)))
	return ConvertCurrency(total/scale, total%scale, c)
}

// parseAmount parses a non-negative decimal amount string into a float64.
func parseAmount(s string) (float64, error) {
	var f float64
	if _, err := fmt.Sscanf(s, "%g", &f); err != nil || f < 0 {
		return 0, fmt.Errorf("arabicwordify: invalid amount %q", s)
	}
	return f, nil
}
