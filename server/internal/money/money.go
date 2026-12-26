package money

import (
	"math"
	"strconv"
	"strings"
)

var digits = map[string]int{
	"BIF": 0, "CLP": 0, "DJF": 0, "GNF": 0, "ISK": 0, "JPY": 0, "KMF": 0, "KRW": 0, "PYG": 0, "RWF": 0, "UGX": 0, "UYI": 0, "VND": 0, "VUV": 0, "XAF": 0, "XOF": 0, "XPF": 0,
	"BHD": 3, "IQD": 3, "JOD": 3, "KWD": 3, "LYD": 3, "OMR": 3, "TND": 3,
}

func Digits(currency string) int {
	if n, ok := digits[currency]; ok {
		return n
	}
	return 2
}

func Text(amount int, currency string) string {
	sign := ""
	if amount < 0 {
		sign, amount = "-", -amount
	}
	n := Digits(currency)
	text := strconv.Itoa(amount)
	text = strings.Repeat("0", max(0, n+1-len(text))) + text
	whole, part := text[:len(text)-n], text[len(text)-n:]
	var out strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(r)
	}
	if part != "" {
		out.WriteString("." + part)
	}
	return currency + " " + sign + out.String()
}

func Number(amount int, currency string) float64 {
	return float64(amount) / math.Pow10(Digits(currency))
}
