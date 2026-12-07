package audit

import (
	"math"
	"strconv"
	"strings"
)

// vnNum formats v the Vietnamese way: decimal comma (a dot reads as a
// thousands separator) and the true minus sign U+2212 for negatives.
func vnNum(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	s = strings.ReplaceAll(s, ".", ",")
	if strings.HasPrefix(s, "-") {
		// A negative that rounds to zero reads as plain zero.
		if strings.Trim(s[1:], "0,") == "" {
			return s[1:]
		}
		return "−" + s[1:]
	}
	return s
}

// change renders a fractional change as "tăng X%" or "giảm X%" (0 decimals);
// the direction follows the rounded value, so a 0% move reads "đi ngang".
func change(g float64) string {
	r := math.Round(g * 100)
	switch {
	case r < 0:
		return "giảm " + vnNum(-r, 0) + "%"
	case r > 0:
		return "tăng " + vnNum(r, 0) + "%"
	}
	return "đi ngang"
}
