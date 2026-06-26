# arabic-wordify-go

تحويل الأرقام إلى كلمات عربية — مكتبة Go.

A Go library that converts integer numbers into their Arabic word equivalents.
This is a Go port of the Ruby gem [arabic-wordify](https://github.com/Abo5/arabic-wordify)
and reproduces its output exactly.

- يدعم الأرقام من الصفر حتى ‎10^27‎ تقريبًا (سبتيليون).
- يقبل الأرقام بالحروف الإنجليزية (`0-9`) والعربية (`٠-٩`).
- يدعم الأرقام السالبة.
- 💰 **التفقيط** (تحويل المبالغ المالية إلى كلمات) لعملات جاهزة: SAR, USD, AED, EGP, KWD, QAR.
- 🔢 **الأعداد الترتيبية** (الأول، الثانية، الحادي والعشرون...).
- ➗ **الكسور العشرية** (`12.45` → «اثنا عشر فاصلة أربعة خمسة»).
- ♀️♂️ **التذكير والتأنيث** (ثلاثة / ثلاث).
- 🔁 **العملية العكسية**: تحويل الكلمات العربية إلى رقم (`WordsToNumber`).
- 📖 **المعجم الكامل**: قاموس مفردات الأعداد عبر `Lexicon()` وملف مرجعي [`LEXICON.md`](LEXICON.md).
- بدون أي اعتماديات خارجية (standard library only).

## التثبيت / Installation

```bash
go get github.com/Abo5/arabic-wordify-go
```

## الاستخدام / Usage

```go
package main

import (
	"fmt"

	arabicwordify "github.com/Abo5/arabic-wordify-go"
)

func main() {
	// من رقم صحيح
	text, _ := arabicwordify.Convert(4421)
	fmt.Println(text) // أربعة ألف و أربعمائة و واحد و عشرون

	// من نص (يقبل الأرقام العربية أيضًا)
	text, _ = arabicwordify.ConvertString("٢٢٠٣٤٢٢")
	fmt.Println(text) // اثنان مليون و مئتان و ثلاثة ألف و أربعمائة و اثنان و عشرون

	fmt.Println(must(arabicwordify.Convert(0)))    // صفر
	fmt.Println(must(arabicwordify.Convert(-5)))   // سالب خمسة
}

func must(s string, err error) string { return s }
```

## المميزات الإضافية / Extra features

```go
// 💰 التفقيط — تحويل المبالغ إلى كلمات
arabicwordify.ConvertCurrency(525, 50, arabicwordify.SAR)
// "فقط خمسمائة و خمسة و عشرون ريالاً و خمسون هللةً لا غير"

arabicwordify.ConvertCurrencyString("525.50", arabicwordify.SAR)
arabicwordify.ConvertCurrencyString("12.250", arabicwordify.KWD) // الدينار = 3 خانات

// 🔢 الأعداد الترتيبية (1-99)
arabicwordify.ConvertOrdinal(21, arabicwordify.Masculine) // "الحادي و العشرون"
arabicwordify.ConvertOrdinal(1,  arabicwordify.Feminine)  // "الأولى"

// ➗ الكسور العشرية
arabicwordify.ConvertDecimal("12.45") // "اثنا عشر فاصلة أربعة خمسة"

// ♀️ التذكير والتأنيث (0-999)
arabicwordify.ConvertGender(3, arabicwordify.Feminine) // "ثلاث"

// 🔁 العملية العكسية — من الكلمات إلى رقم
arabicwordify.WordsToNumber("أربعة ألف و أربعمائة و واحد و عشرون") // 4421
arabicwordify.WordsToNumber("سالب خمسة")                          // -5
```

العملات الجاهزة: `SAR` `USD` `AED` `EGP` `KWD` `QAR`. ويمكنك تعريف عملتك الخاصة عبر بنية `Currency`.

## الواجهة البرمجية / API

```go
// الأعداد الأساسية
func Convert(number int64) (string, error)
func ConvertString(s string) (string, error)

// المميزات الإضافية
func ConvertCurrency(major, minor int64, c Currency) (string, error)
func ConvertCurrencyString(amount string, c Currency) (string, error)
func ConvertOrdinal(n int64, g Gender) (string, error)
func ConvertDecimal(s string) (string, error)
func ConvertGender(n int64, g Gender) (string, error)

// العملية العكسية: من الكلمات إلى رقم
func WordsToNumber(s string) (int64, error)

// المعجم الكامل لمفردات الأعداد
func Lexicon() []Entry
```

### المعجم / Lexicon

```go
for _, e := range arabicwordify.Lexicon() {
    fmt.Println(e.Value, e.Category, e.Gender, e.Word)
}
// 0 zero ... صفر / 1 unit ... واحد / 11 teen ... أحد عشر / 1000000 scale ... مليون ...
```

المرجع الكامل (كل المفردات + الأعداد 0–100 + أمثلة كبيرة + التفقيط) مولّد في
[`LEXICON.md`](LEXICON.md)، ويُعاد توليده بـ `go generate ./...`.

## أداة سطر الأوامر / CLI

```bash
go install github.com/Abo5/arabic-wordify-go/cmd/arabic-wordify@latest

arabic-wordify 4421 1880 ٢٢٠٣٤٢٢
# أربعة ألف و أربعمائة و واحد و عشرون
# واحد ألف و ثمانمائة و ثمانون
# اثنان مليون و مئتان و ثلاثة ألف و أربعمائة و اثنان و عشرون

# التفقيط / الترتيبي / العشري / المؤنث
arabic-wordify -mode=currency -cur=SAR 525.50
arabic-wordify -mode=ordinal -fem 21
arabic-wordify -mode=decimal 12.45
arabic-wordify -fem 3

# أو من stdin
echo "113" | arabic-wordify   # مائة و ثلاثة عشر
```

## الاختبارات / Tests

```bash
go test ./...
```

## الرخصة / License

MIT
