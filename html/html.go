// Package html is the runtime that compiled pages call. Its output must match
// react-dom/server byte for byte, or React cannot hydrate the page.
package html

import (
	"math"
	"strconv"
)

// AppendText appends s escaped the way React escapes text and attribute values.
func AppendText(b []byte, s string) []byte {
	last := 0
	for i := 0; i < len(s); i++ {
		var r string
		switch s[i] {
		case '&':
			r = "&amp;"
		case '<':
			r = "&lt;"
		case '>':
			r = "&gt;"
		case '"':
			r = "&quot;"
		case '\'':
			r = "&#x27;"
		default:
			continue
		}
		b = append(b, s[last:i]...)
		b = append(b, r...)
		last = i + 1
	}
	return append(b, s[last:]...)
}

// AppendNumber appends f formatted like JavaScript's String(number).
func AppendNumber(b []byte, f float64) []byte {
	switch {
	case math.IsNaN(f):
		return append(b, "NaN"...)
	case math.IsInf(f, 1):
		return append(b, "Infinity"...)
	case math.IsInf(f, -1):
		return append(b, "-Infinity"...)
	case f == 0:
		return append(b, '0') // JavaScript prints -0 as 0.
	}
	if a := math.Abs(f); a >= 1e-6 && a < 1e21 {
		return strconv.AppendFloat(b, f, 'f', -1, 64)
	}
	start := len(b)
	b = strconv.AppendFloat(b, f, 'e', -1, 64)
	// Go pads exponents to two digits (1e-07). JavaScript does not (1e-7).
	for i := start; i < len(b); i++ {
		if b[i] == 'e' && i+3 < len(b) && b[i+2] == '0' {
			return append(b[:i+2], b[i+3:]...)
		}
	}
	return b
}

// AppendInt appends i as JavaScript prints it. JavaScript numbers are float64,
// so integers beyond 2^53 lose precision in the browser and must do so here.
func AppendInt(b []byte, i int64) []byte {
	if i > 1<<53 || i < -1<<53 {
		return AppendNumber(b, float64(i))
	}
	return strconv.AppendInt(b, i, 10)
}

// Number returns f formatted like JavaScript's String(number).
func Number(f float64) string { return string(AppendNumber(nil, f)) }

// Fixed returns f formatted like JavaScript's f.toFixed(digits).
func Fixed(f float64, digits int) string {
	if math.IsNaN(f) || math.Abs(f) >= 1e21 {
		return Number(f)
	}
	if f == 0 {
		f = 0 // drop the sign of -0
	}
	// Go rounds exact ties to even and JavaScript rounds them away from zero.
	// A tie has a finite expansion that ends in 5 one digit further on.
	if scaled := math.Ldexp(f, digits+1); scaled == math.Trunc(scaled) {
		long := strconv.FormatFloat(f, 'f', digits+1, 64)
		if long[len(long)-1] == '5' {
			return roundUp(long[:len(long)-1])
		}
	}
	return strconv.FormatFloat(f, 'f', digits, 64)
}

// roundUp adds one to the last digit of a decimal number.
func roundUp(s string) string {
	b := []byte(s)
	if b[len(b)-1] == '.' {
		b = b[:len(b)-1]
	}
	for i := len(b) - 1; i >= 0; i-- {
		switch {
		case b[i] == '9':
			b[i] = '0'
		case b[i] >= '0' && b[i] < '9':
			b[i]++
			return string(b)
		}
	}
	if b[0] == '-' {
		return "-1" + string(b[1:])
	}
	return "1" + string(b)
}

// AppendURL appends an escaped URL attribute. Like React, it replaces
// javascript: URLs, which would let a value from a user run as code.
func AppendURL(b []byte, url string) []byte {
	if isJavaScriptURL(url) {
		url = "javascript:throw new Error('React has blocked a javascript: URL as a security precaution.')"
	}
	return AppendText(b, url)
}

func isJavaScriptURL(url string) bool {
	i := 0
	for i < len(url) && url[i] <= ' ' {
		i++
	}
	const scheme = "javascript:"
	matched := 0
	for ; i < len(url) && matched < len(scheme); i++ {
		c := url[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		switch {
		case c == scheme[matched]:
			matched++
		case matched > 0 && (c == '\r' || c == '\n' || c == '\t'):
		default:
			return false
		}
	}
	return matched == len(scheme)
}
