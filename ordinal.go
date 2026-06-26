package arabicwordify

import "fmt"

// Gender selects masculine or feminine grammatical forms.
type Gender int

const (
	Masculine Gender = iota // مذكّر
	Feminine                // مؤنّث
)

// ordinalsMasculine holds the ordinal words 1-19 (مذكّر).
var ordinalsMasculine = map[int64]string{
	1: "الأول", 2: "الثاني", 3: "الثالث", 4: "الرابع", 5: "الخامس",
	6: "السادس", 7: "السابع", 8: "الثامن", 9: "التاسع", 10: "العاشر",
	11: "الحادي عشر", 12: "الثاني عشر", 13: "الثالث عشر", 14: "الرابع عشر",
	15: "الخامس عشر", 16: "السادس عشر", 17: "السابع عشر", 18: "الثامن عشر",
	19: "التاسع عشر",
}

// ordinalsFeminine holds the ordinal words 1-19 (مؤنّث).
var ordinalsFeminine = map[int64]string{
	1: "الأولى", 2: "الثانية", 3: "الثالثة", 4: "الرابعة", 5: "الخامسة",
	6: "السادسة", 7: "السابعة", 8: "الثامنة", 9: "التاسعة", 10: "العاشرة",
	11: "الحادية عشرة", 12: "الثانية عشرة", 13: "الثالثة عشرة", 14: "الرابعة عشرة",
	15: "الخامسة عشرة", 16: "السادسة عشرة", 17: "السابعة عشرة", 18: "الثامنة عشرة",
	19: "التاسعة عشرة",
}

// ordinalTens maps the round tens to their ordinal (definite) forms.
var ordinalTens = map[int64]string{
	20: "العشرون", 30: "الثلاثون", 40: "الأربعون", 50: "الخمسون",
	60: "الستون", 70: "السبعون", 80: "الثمانون", 90: "التسعون",
}

// ordinalUnitsForTens maps the unit ordinals used inside compound tens
// (e.g. الحادي و العشرون).
var ordinalUnitsForTens = map[Gender]map[int64]string{
	Masculine: {1: "الحادي", 2: "الثاني", 3: "الثالث", 4: "الرابع", 5: "الخامس",
		6: "السادس", 7: "السابع", 8: "الثامن", 9: "التاسع"},
	Feminine: {1: "الحادية", 2: "الثانية", 3: "الثالثة", 4: "الرابعة", 5: "الخامسة",
		6: "السادسة", 7: "السابعة", 8: "الثامنة", 9: "التاسعة"},
}

// ConvertOrdinal returns the Arabic ordinal (العدد الترتيبي) for n in the range
// 1-99, in the requested gender.
//
//	ConvertOrdinal(1, Masculine)  // "الأول"
//	ConvertOrdinal(21, Feminine)  // "الحادية و العشرون"
func ConvertOrdinal(n int64, g Gender) (string, error) {
	if n < 1 || n > 99 {
		return "", fmt.Errorf("arabicwordify: ordinals are supported for 1-99, got %d", n)
	}

	table := ordinalsMasculine
	if g == Feminine {
		table = ordinalsFeminine
	}

	if n <= 19 {
		return table[n], nil
	}

	tensWord := ordinalTens[(n/10)*10]
	ones := n % 10
	if ones == 0 {
		return tensWord, nil
	}
	return ordinalUnitsForTens[g][ones] + " و " + tensWord, nil
}
