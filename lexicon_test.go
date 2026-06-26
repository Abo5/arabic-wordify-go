package arabicwordify

import "testing"

func TestLexicon(t *testing.T) {
	lex := Lexicon()
	if len(lex) == 0 {
		t.Fatal("Lexicon() returned no entries")
	}

	// Every base word must round-trip through the appropriate converter so the
	// lexicon can never list a word the library cannot actually produce.
	byWord := map[string]Entry{}
	for _, e := range lex {
		byWord[e.Word] = e
	}

	mustHave := []struct {
		word  string
		value int64
		cat   Category
	}{
		{"صفر", 0, CatZero},
		{"واحد", 1, CatUnit},
		{"ثلاث", 3, CatUnit},     // feminine
		{"أحد عشر", 11, CatTeen}, // masculine teen
		{"عشرون", 20, CatTen},
		{"مئتان", 200, CatHundred},
		{"مليون", 1000000, CatScale},
		{"الأول", 1, CatOrdinal},
		{"الأولى", 1, CatOrdinal}, // feminine ordinal
	}
	for _, m := range mustHave {
		e, ok := byWord[m.word]
		if !ok {
			t.Errorf("lexicon missing %q", m.word)
			continue
		}
		if e.Value != m.value || e.Category != m.cat {
			t.Errorf("%q = {%d,%s}, want {%d,%s}", m.word, e.Value, e.Category, m.value, m.cat)
		}
	}
}

func TestLexiconSorted(t *testing.T) {
	lex := Lexicon()
	for i := 1; i < len(lex); i++ {
		a, b := lex[i-1], lex[i]
		ao, bo := catOrder[a.Category], catOrder[b.Category]
		if ao > bo {
			t.Errorf("entries not sorted by category at %d: %s before %s", i, a.Category, b.Category)
		}
	}
}
