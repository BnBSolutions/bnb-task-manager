// Package format renders amounts and durations the same way everywhere:
// in Telegram messages and in PDF documents.
package format

import (
	"fmt"
	"strconv"
	"strings"
)

// Minutes renders a duration as "5h 30m".
func Minutes(m int) string {
	h, rest := m/60, m%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", rest)
	case rest == 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dh %dm", h, rest)
	}
}

// Money renders cents as "1 250.50 EUR".
func Money(cents int64, currency string) string {
	whole, frac := cents/100, cents%100
	s := fmt.Sprintf("%d", whole)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	if frac != 0 {
		fmt.Fprintf(&b, ".%02d", frac)
	}
	return b.String() + " " + currency
}

// Percent renders 40 as "40" and 12.5 as "12.5".
func Percent(p float64) string {
	return strconv.FormatFloat(p, 'f', -1, 64)
}
