// Package strutil has text functions that the Go standard library does not have:
// removing HTML tags, lenient URL decoding, and CSV and JSON text that is byte for
// byte the same as that of PHP. It has no dependencies.
package strutil

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ErrUTF8 reports text that is not valid UTF-8.
var ErrUTF8 = errors.New("strutil: the text is not valid UTF-8")

// URLDecode decodes %XX and turns "+" into a space. Unlike url.QueryUnescape it does
// not fail: it keeps a "%" that no two hexadecimal digits follow.
func URLDecode(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '+':
			out.WriteByte(' ')
		case c == '%' && i+2 < len(text) && unhex(text[i+1]) >= 0 && unhex(text[i+2]) >= 0:
			out.WriteByte(byte(unhex(text[i+1])<<4 | unhex(text[i+2])))
			i += 2
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

func unhex(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'f':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// CSVLine returns one CSV row with "\n", as fputcsv of PHP writes it with its default
// escape character. It differs from encoding/csv: a field with a space, a tab or a
// backslash gets quotes too, and a quote after a backslash is not doubled. It does not
// guard against formulas in a spreadsheet.
func CSVLine(fields []string) string {
	var out strings.Builder
	for i, field := range fields {
		if i > 0 {
			out.WriteByte(',')
		}
		if !strings.ContainsAny(field, ",\"\\\n\r\t ") {
			out.WriteString(field)
			continue
		}
		out.WriteByte('"')
		escaped := false
		for j := 0; j < len(field); j++ {
			c := field[j]
			if c == '"' && !escaped {
				out.WriteByte('"')
			}
			escaped = c == '\\'
			out.WriteByte(c)
		}
		out.WriteByte('"')
	}
	out.WriteByte('\n')
	return out.String()
}

// JSONQuote returns text as a JSON string in ASCII, as json_encode of PHP writes it by
// default: "/" becomes "\/" and other letters become \uXXXX.
func JSONQuote(text string) (string, error) {
	if !utf8.ValidString(text) {
		return "", ErrUTF8
	}
	var out strings.Builder
	out.Grow(len(text) + 2)
	out.WriteByte('"')
	for _, r := range text {
		if i := strings.IndexRune("\"\\/\b\f\n\r\t", r); i >= 0 {
			out.WriteByte('\\')
			out.WriteByte(`"\/bfnrt`[i])
			continue
		}
		switch {
		case r >= 0x10000:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&out, `\u%04x\u%04x`, high, low)
		case r < 0x20 || r >= 0x80:
			fmt.Fprintf(&out, `\u%04x`, r)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String(), nil
}
