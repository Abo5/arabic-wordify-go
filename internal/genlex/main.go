package main

import (
	"fmt"
	"os"
	"strings"

	aw "github.com/Abo5/arabic-wordify-go"
)

func sp(s string, _ error) string { return s }

func main() {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	w("# المعجم الكامل للأعداد العربية\n\n")
	w("ملف مرجعي مولّد آليًا من المكتبة (`go generate`)، يربط الأرقام بكلماتها العربية.\n")
	w("لا تحرّره يدويًا.\n\n")

	// 1) base lexicon, grouped by category.
	w("## المفردات الأساسية\n\n")
	cats := []struct {
		cat   aw.Category
		title string
	}{
		{aw.CatZero, "الصفر"},
		{aw.CatUnit, "الآحاد (1–10)"},
		{aw.CatTeen, "أحد عشر إلى تسعة عشر (11–19)"},
		{aw.CatTen, "العشرات (20–90)"},
		{aw.CatHundred, "المئات (100–900)"},
		{aw.CatScale, "المقاييس (الآلاف فأعلى)"},
		{aw.CatOrdinal, "الأعداد الترتيبية"},
	}
	lex := aw.Lexicon()
	for _, c := range cats {
		w("### %s\n\n", c.title)
		w("| الرقم | مذكّر | مؤنّث |\n|---:|---|---|\n")
		// collect masc/fem per value
		type pair struct{ m, f string }
		order := []int64{}
		seen := map[int64]*pair{}
		for _, e := range lex {
			if e.Category != c.cat {
				continue
			}
			p, ok := seen[e.Value]
			if !ok {
				p = &pair{}
				seen[e.Value] = p
				order = append(order, e.Value)
			}
			if e.Gender == aw.Feminine {
				p.f = e.Word
			} else {
				p.m = e.Word
			}
		}
		for _, v := range order {
			p := seen[v]
			num := fmt.Sprintf("%d", v)
			if v < 0 {
				num = "—" // scale too large for int64
			}
			fem := p.f
			if fem == "" {
				fem = "—"
			}
			w("| %s | %s | %s |\n", num, p.m, fem)
		}
		w("\n")
	}

	// 2) every number 0..100 spelled out.
	w("## الأعداد من 0 إلى 100\n\n")
	w("| الرقم | بالكلمات |\n|---:|---|\n")
	for i := int64(0); i <= 100; i++ {
		w("| %d | %s |\n", i, sp(aw.Convert(i)))
	}
	w("\n")

	// 3) representative large numbers.
	w("## أمثلة على الأعداد الكبيرة\n\n")
	w("| الرقم | بالكلمات |\n|---:|---|\n")
	big := []int64{200, 1000, 1880, 4421, 100000, 1000000, 2203422,
		1000000000, 1000000000000, 999999999999999}
	for _, n := range big {
		w("| %d | %s |\n", n, sp(aw.Convert(n)))
	}
	w("\n")

	// 4) currency forms.
	w("## نماذج التفقيط\n\n")
	w("| المبلغ | بالكلمات |\n|---:|---|\n")
	amts := []string{"1.00", "2.50", "11.00", "525.50", "1000.75"}
	for _, a := range amts {
		w("| %s ريال | %s |\n", a, sp(aw.ConvertCurrencyString(a, aw.SAR)))
	}
	w("\n")

	if err := os.WriteFile(os.Args[1], []byte(b.String()), 0644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", os.Args[1])
}
