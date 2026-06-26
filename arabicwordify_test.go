package arabicwordify

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "صفر"},
		{113, "مائة و ثلاثة عشر"},
		{1880, "واحد ألف و ثمانمائة و ثمانون"},
		{4421, "أربعة ألف و أربعمائة و واحد و عشرون"},
		{1000000, "واحد مليون"},
		{2203422, "اثنان مليون و مئتان و ثلاثة ألف و أربعمائة و اثنان و عشرون"},
		{-5, "سالب خمسة"},
	}

	for _, c := range cases {
		got, err := Convert(c.in)
		if err != nil {
			t.Errorf("Convert(%d) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Convert(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestConvertString(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"113", "مائة و ثلاثة عشر"},
		{"٢٢٠٣٤٢٢", "اثنان مليون و مئتان و ثلاثة ألف و أربعمائة و اثنان و عشرون"},
		{"  42  ", "اثنان و أربعون"},
	}

	for _, c := range cases {
		got, err := ConvertString(c.in)
		if err != nil {
			t.Errorf("ConvertString(%q) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ConvertString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestConvertStringErrors(t *testing.T) {
	if _, err := ConvertString(""); err == nil {
		t.Error("ConvertString(\"\") should return an error")
	}
	if _, err := ConvertString("abc"); err == nil {
		t.Error("ConvertString(\"abc\") should return an error")
	}
}
