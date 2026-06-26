package arabicwordify

//go:generate go run ./internal/genlex LEXICON.md

import "sort"

// Category classifies an entry in the number lexicon.
type Category string

const (
	CatUnit     Category = "unit"     // الآحاد 1-9 (و 10)
	CatTeen     Category = "teen"     // 11-19
	CatTen      Category = "ten"      // العشرات 20-90
	CatHundred  Category = "hundred"  // المئات 100-900
	CatScale    Category = "scale"    // الآلاف والمضاعفات
	CatOrdinal  Category = "ordinal"  // الأعداد الترتيبية
	CatZero     Category = "zero"     // الصفر
	CatCurrency Category = "currency" // وحدات العملات
)

// Entry is a single word in the Arabic number lexicon.
type Entry struct {
	Word     string   // الكلمة العربية
	Value    int64    // القيمة العددية (للمقاييس: قيمة المقياس نفسه)
	Category Category // التصنيف
	Gender   Gender   // التذكير/التأنيث (يُهمل لما لا يتأثر بالجنس)
}

// Lexicon returns the complete dictionary of base number words known to the
// library: zero, units, teens, tens, hundreds, scales and ordinals — in both
// masculine and feminine forms where applicable. Entries are sorted by
// category, then value, then gender.
//
// This is the full "معجم" of the building blocks the converter composes
// larger numbers from.
func Lexicon() []Entry {
	var entries []Entry

	entries = append(entries, Entry{"صفر", 0, CatZero, Masculine})

	// Units 1-10 (masculine + feminine).
	for v := int64(1); v <= 10; v++ {
		entries = append(entries, Entry{units[v], v, CatUnit, Masculine})
		if w := femaleOnes[v]; w != "" && w != units[v] {
			entries = append(entries, Entry{w, v, CatUnit, Feminine})
		}
	}
	// Teens 11-19 (masculine + feminine).
	for v := int64(11); v <= 19; v++ {
		entries = append(entries, Entry{units[v], v, CatTeen, Masculine})
		entries = append(entries, Entry{femaleOnes[v], v, CatTeen, Feminine})
	}
	// Tens 20-90.
	for v := int64(20); v <= 90; v += 10 {
		entries = append(entries, Entry{tens[v], v, CatTen, Masculine})
	}
	// Hundreds 100-900.
	for v := int64(100); v <= 900; v += 100 {
		entries = append(entries, Entry{hundreds[v], v, CatHundred, Masculine})
	}
	// Scales (ألف, مليون, ...).
	scale := int64(1)
	overflow := false
	for i := 1; i < len(thousands); i++ {
		if !overflow {
			scale *= 1000
			if scale <= 0 {
				overflow = true
			}
		}
		val := scale
		if overflow {
			val = -1 // too large for int64; value unavailable
		}
		entries = append(entries, Entry{thousands[i], val, CatScale, Masculine})
	}
	// Ordinals 1-19 (masculine + feminine) plus round tens.
	for v := int64(1); v <= 19; v++ {
		entries = append(entries, Entry{ordinalsMasculine[v], v, CatOrdinal, Masculine})
		entries = append(entries, Entry{ordinalsFeminine[v], v, CatOrdinal, Feminine})
	}
	for v := int64(20); v <= 90; v += 10 {
		entries = append(entries, Entry{ordinalTens[v], v, CatOrdinal, Masculine})
	}

	sortEntries(entries)
	return entries
}

// catOrder gives a stable display order to categories.
var catOrder = map[Category]int{
	CatZero: 0, CatUnit: 1, CatTeen: 2, CatTen: 3,
	CatHundred: 4, CatScale: 5, CatOrdinal: 6, CatCurrency: 7,
}

func sortEntries(e []Entry) {
	sort.SliceStable(e, func(i, j int) bool {
		if a, b := catOrder[e[i].Category], catOrder[e[j].Category]; a != b {
			return a < b
		}
		if e[i].Value != e[j].Value {
			return e[i].Value < e[j].Value
		}
		return e[i].Gender < e[j].Gender
	})
}
