package arabicwordify

import (
	"fmt"
	"strings"
)

// Reverse lookup tables, built once from the forward tables so the two
// directions can never drift apart.
var (
	smallWordValues = map[string]int64{} // 1-10, tens, hundreds (single tokens)
	teenWordValues  = map[string]int64{} // 11-19 (two-word phrases)
	scaleWordValues = map[string]int64{} // ألف, مليون, ... (up to 10^18)
)

func init() {
	// Units 1-10 (masculine and feminine forms).
	for v := int64(1); v <= 10; v++ {
		smallWordValues[units[v]] = v
		if w := femaleOnes[v]; w != "" {
			smallWordValues[w] = v
		}
	}
	// Teens 11-19 (masculine and feminine two-word phrases).
	for v := int64(11); v <= 19; v++ {
		teenWordValues[units[v]] = v
		teenWordValues[femaleOnes[v]] = v
	}
	// Round tens and hundreds.
	for k, w := range tens {
		smallWordValues[w] = k
	}
	for k, w := range hundreds {
		smallWordValues[w] = k
	}
	// Scales that fit in int64 (ألف..كوينتليون = 10^3..10^18).
	scale := int64(1)
	for i := 1; i < len(thousands); i++ {
		scale *= 1000
		if scale <= 0 { // overflowed int64; stop adding larger scales
			break
		}
		scaleWordValues[thousands[i]] = scale
	}
}

// WordsToNumber parses Arabic number words back into an integer. It is the
// inverse of Convert and understands the output of Convert, ConvertString and
// ConvertGender (including the "سالب" prefix and the "و" conjunction).
//
//	WordsToNumber("أربعة ألف و أربعمائة و واحد و عشرون") // 4421, nil
//	WordsToNumber("صفر")                                  // 0, nil
//
// Note: scales above 10^18 (سكستليون / سبتيليون) cannot be represented in an
// int64 and will return an error.
func WordsToNumber(s string) (int64, error) {
	s = strings.TrimSpace(arabicToEnglishDigits.Replace(s))
	if s == "" {
		return 0, ErrEmpty
	}

	// Drop the conjunction so "أربعمائة و واحد" tokenizes cleanly.
	tokens := strings.Fields(s)
	filtered := tokens[:0]
	for _, t := range tokens {
		if t != "و" {
			filtered = append(filtered, t)
		}
	}

	var total, current int64
	negative := false
	seen := false

	for i := 0; i < len(filtered); i++ {
		t := filtered[i]

		switch {
		case t == "سالب":
			negative = true
		case t == "صفر":
			seen = true // explicit zero
		default:
			// Two-word teen (e.g. "أحد عشر").
			if i+1 < len(filtered) {
				if v, ok := teenWordValues[t+" "+filtered[i+1]]; ok {
					current += v
					seen = true
					i++
					continue
				}
			}
			if v, ok := smallWordValues[t]; ok {
				current += v
				seen = true
				continue
			}
			if scale, ok := scaleWordValues[t]; ok {
				if current == 0 {
					current = 1 // bare scale, e.g. "ألف" == 1000
				}
				total += current * scale
				current = 0
				seen = true
				continue
			}
			return 0, fmt.Errorf("arabicwordify: unrecognized word %q", t)
		}
	}

	if !seen {
		return 0, fmt.Errorf("arabicwordify: no number found in %q", s)
	}

	total += current
	if negative {
		total = -total
	}
	return total, nil
}
