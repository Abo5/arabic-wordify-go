// Command arabic-wordify converts numbers into Arabic words.
//
// Usage:
//
//	arabic-wordify [flags] <number>...
//
// Flags:
//
//	-mode   one of: cardinal (default), currency, ordinal, decimal, parse
//	-cur    currency code for -mode=currency: SAR USD AED EGP KWD QAR (default SAR)
//	-fem    use feminine forms (for ordinal/cardinal)
//
// Examples:
//
//	arabic-wordify 4421 ٢٢٠٣٤٢٢
//	arabic-wordify -mode=currency -cur=SAR 525.50
//	arabic-wordify -mode=ordinal -fem 21
//	arabic-wordify -mode=decimal 12.45
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"

	arabicwordify "github.com/Abo5/arabic-wordify-go"
)

var currencies = map[string]arabicwordify.Currency{
	"SAR": arabicwordify.SAR, "USD": arabicwordify.USD, "AED": arabicwordify.AED,
	"EGP": arabicwordify.EGP, "KWD": arabicwordify.KWD, "QAR": arabicwordify.QAR,
}

func main() {
	mode := flag.String("mode", "cardinal", "cardinal|currency|ordinal|decimal|parse|lexicon")
	cur := flag.String("cur", "SAR", "currency code for -mode=currency")
	fem := flag.Bool("fem", false, "use feminine forms")
	flag.Parse()

	if *mode == "lexicon" {
		for _, e := range arabicwordify.Lexicon() {
			g := "م"
			if e.Gender == arabicwordify.Feminine {
				g = "ث"
			}
			fmt.Printf("%-12d %-10s %s\t%s\n", e.Value, e.Category, g, e.Word)
		}
		return
	}

	args := flag.Args()
	if len(args) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			emit(scanner.Text(), *mode, *cur, *fem)
		}
		return
	}
	for _, arg := range args {
		emit(arg, *mode, *cur, *fem)
	}
}

func emit(s, mode, cur string, fem bool) {
	g := arabicwordify.Masculine
	if fem {
		g = arabicwordify.Feminine
	}

	var (
		text string
		err  error
	)
	switch mode {
	case "currency":
		c, ok := currencies[cur]
		if !ok {
			err = fmt.Errorf("unknown currency %q", cur)
			break
		}
		text, err = arabicwordify.ConvertCurrencyString(s, c)
	case "ordinal":
		var n int64
		if n, err = strconv.ParseInt(s, 10, 64); err == nil {
			text, err = arabicwordify.ConvertOrdinal(n, g)
		}
	case "decimal":
		text, err = arabicwordify.ConvertDecimal(s)
	case "parse":
		var n int64
		if n, err = arabicwordify.WordsToNumber(s); err == nil {
			text = strconv.FormatInt(n, 10)
		}
	default:
		if fem {
			var n int64
			if n, err = strconv.ParseInt(s, 10, 64); err == nil {
				text, err = arabicwordify.ConvertGender(n, g)
			}
		} else {
			text, err = arabicwordify.ConvertString(s)
		}
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Println(text)
}
