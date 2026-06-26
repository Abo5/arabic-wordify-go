# Changelog

## غير منشور (Unreleased)
- `WordsToNumber`: العملية العكسية (من الكلمات إلى رقم).
- `Lexicon()` + ملف `LEXICON.md`: المعجم الكامل لمفردات الأعداد، مولّد بـ `go generate`.
- أوضاع CLI جديدة: `-mode=parse` و `-mode=lexicon`.

## v1.0.0

أول إصدار. Go port of the Ruby gem
[arabic-wordify](https://github.com/Abo5/arabic-wordify).

### الميزات
- `Convert` / `ConvertString`: تحويل الأعداد الصحيحة إلى كلمات عربية (حتى ~10^27)،
  مع دعم الأرقام العربية (٠-٩) والإنجليزية والأرقام السالبة.
- `ConvertCurrency` / `ConvertCurrencyString`: التفقيط (تحويل المبالغ المالية)
  مع قواعد التمييز النحوية وتنوين النصب، وعملات جاهزة: SAR, USD, AED, EGP, KWD, QAR.
- `ConvertOrdinal`: الأعداد الترتيبية (1-99) بصيغتي المذكّر والمؤنّث.
- `ConvertDecimal`: الكسور العشرية.
- `ConvertGender`: التذكير والتأنيث للأعداد الأصلية.
- أداة سطر أوامر `cmd/arabic-wordify` بأوضاع متعددة.
- بدون أي اعتماديات خارجية.
