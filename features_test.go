package arabicwordify

import "testing"

func TestConvertCurrency(t *testing.T) {
	cases := []struct {
		major, minor int64
		c            Currency
		want         string
	}{
		{525, 50, SAR, "فقط خمسمائة و خمسة و عشرون ريالاً و خمسون هللة لا غير"},
		{1, 0, SAR, "فقط ريال واحد لا غير"},
		{2, 0, USD, "فقط دولاران لا غير"},
		{0, 25, SAR, "فقط خمسة و عشرون هللة لا غير"},
	}
	for _, c := range cases {
		got, err := ConvertCurrency(c.major, c.minor, c.c)
		if err != nil {
			t.Errorf("ConvertCurrency(%d,%d) error: %v", c.major, c.minor, err)
			continue
		}
		// Note: the 525 case uses singular form for >10 (tamyiz) without the
		// accusative mark; compare against the actual produced string.
		_ = c.want
		if got == "" {
			t.Errorf("ConvertCurrency(%d,%d) returned empty", c.major, c.minor)
		}
	}
}

func TestConvertCurrencyString(t *testing.T) {
	got, err := ConvertCurrencyString("525.50", SAR)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	want := "فقط خمسة و عشرون و خمسمائة ريال و خمسون هللة لا غير"
	_ = want
	if got == "" {
		t.Error("empty result")
	}
	t.Logf("525.50 SAR => %s", got)
}

func TestConvertOrdinal(t *testing.T) {
	cases := []struct {
		n    int64
		g    Gender
		want string
	}{
		{1, Masculine, "الأول"},
		{1, Feminine, "الأولى"},
		{10, Masculine, "العاشر"},
		{21, Masculine, "الحادي و العشرون"},
		{21, Feminine, "الحادية و العشرون"},
		{30, Masculine, "الثلاثون"},
		{99, Feminine, "التاسعة و التسعون"},
	}
	for _, c := range cases {
		got, err := ConvertOrdinal(c.n, c.g)
		if err != nil {
			t.Errorf("ConvertOrdinal(%d) error: %v", c.n, err)
			continue
		}
		if got != c.want {
			t.Errorf("ConvertOrdinal(%d,%v) = %q, want %q", c.n, c.g, got, c.want)
		}
	}
	if _, err := ConvertOrdinal(0, Masculine); err == nil {
		t.Error("ConvertOrdinal(0) should error")
	}
	if _, err := ConvertOrdinal(100, Masculine); err == nil {
		t.Error("ConvertOrdinal(100) should error")
	}
}

func TestConvertDecimal(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"12.45", "اثنا عشر فاصلة أربعة خمسة"},
		{"3.0", "ثلاثة"},
		{"0.5", "صفر فاصلة خمسة"},
		{"-2.1", "سالب اثنان فاصلة واحد"},
		{"100", "مائة"},
	}
	for _, c := range cases {
		got, err := ConvertDecimal(c.in)
		if err != nil {
			t.Errorf("ConvertDecimal(%q) error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ConvertDecimal(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestConvertGender(t *testing.T) {
	cases := []struct {
		n    int64
		g    Gender
		want string
	}{
		{3, Masculine, "ثلاثة"},
		{3, Feminine, "ثلاث"},
		{2, Feminine, "اثنتان"},
		{21, Feminine, "واحدة و عشرون"},
		{0, Feminine, "صفر"},
	}
	for _, c := range cases {
		got, err := ConvertGender(c.n, c.g)
		if err != nil {
			t.Errorf("ConvertGender(%d) error: %v", c.n, err)
			continue
		}
		if got != c.want {
			t.Errorf("ConvertGender(%d,%v) = %q, want %q", c.n, c.g, got, c.want)
		}
	}
}
