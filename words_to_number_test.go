package arabicwordify

import "testing"

func TestWordsToNumber(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"صفر", 0},
		{"مائة و ثلاثة عشر", 113},
		{"أربعة ألف و أربعمائة و واحد و عشرون", 4421},
		{"واحد ألف و ثمانمائة و ثمانون", 1880},
		{"اثنان مليون و مئتان و ثلاثة ألف و أربعمائة و اثنان و عشرون", 2203422},
		{"ألف", 1000},
		{"سالب خمسة", -5},
		{"أحد عشر", 11},
		{"ثلاث", 3}, // feminine form
	}
	for _, c := range cases {
		got, err := WordsToNumber(c.in)
		if err != nil {
			t.Errorf("WordsToNumber(%q) error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("WordsToNumber(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestWordsToNumberErrors(t *testing.T) {
	if _, err := WordsToNumber(""); err == nil {
		t.Error("empty string should error")
	}
	if _, err := WordsToNumber("كلمة غير معروفة"); err == nil {
		t.Error("unknown words should error")
	}
}

// TestRoundTrip verifies Convert and WordsToNumber are inverses.
func TestRoundTrip(t *testing.T) {
	nums := []int64{0, 7, 19, 42, 100, 113, 999, 1880, 4421, 1000000, 2203422, 999999999999}
	for _, n := range nums {
		words, err := Convert(n)
		if err != nil {
			t.Fatalf("Convert(%d): %v", n, err)
		}
		back, err := WordsToNumber(words)
		if err != nil {
			t.Errorf("WordsToNumber(%q): %v", words, err)
			continue
		}
		if back != n {
			t.Errorf("round-trip %d -> %q -> %d", n, words, back)
		}
	}
}
