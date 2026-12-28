// Package php has text functions whose results are byte for byte the same as those of PHP,
// for programs that move from PHP to Go or share data with PHP. StripTags and URLDecode of
// the strutil package are the same as strip_tags and urldecode.
package php

import (
	"errors"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ErrUTF8 reports text that is not valid UTF-8.
var ErrUTF8 = errors.New("php: the text is not valid UTF-8")

// URLEncode encodes a value for a URL as urlencode of PHP: a space becomes "+". Unlike
// url.QueryEscape it encodes "~" too.
func URLEncode(text string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '-', c == '_', c == '.':
			out.WriteByte(c)
		case c == ' ':
			out.WriteByte('+')
		default:
			out.Write([]byte{'%', hex[c>>4], hex[c&15]})
		}
	}
	return out.String()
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

// ParseCSVLine returns the fields of one CSV row, as str_getcsv of PHP reads them with its
// default escape character. It never fails: a quote that is not closed ends with the text.
// A line break inside quotes belongs to the field. An empty row gives one empty field.
// Text that is not valid UTF-8 stays as it is, where PHP can lose the last bytes.
func ParseCSVLine(line string) []string {
	rest := trimLineEnd(line)
	lineEnd := line[len(rest):]
	var fields []string
	for {
		field := ""
		quoted := strings.TrimLeft(rest, " \t\n\v\f\r")
		isQuoted := strings.HasPrefix(quoted, `"`)
		if isQuoted {
			var closed bool
			field, rest, closed = cutQuoted(quoted[1:])
			if !closed {
				return append(fields, field+lineEnd)
			}
		}
		text, next, more := strings.Cut(rest, ",")
		if !isQuoted {
			text = trimLineEnd(text)
		}
		fields = append(fields, field+text)
		if !more {
			return fields
		}
		rest = next
	}
}

// cutQuoted reads up to the closing quote. A backslash keeps the quote after it.
func cutQuoted(text string) (field, rest string, closed bool) {
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '\\' && i+1 < len(text):
			out.WriteByte(text[i])
			i++
		case text[i] == '"' && i+1 < len(text) && text[i+1] == '"':
			i++
		case text[i] == '"':
			return out.String(), text[i+1:], true
		}
		out.WriteByte(text[i])
	}
	return out.String(), "", false
}

func trimLineEnd(text string) string {
	if cut, ok := strings.CutSuffix(text, "\n"); ok {
		return strings.TrimSuffix(cut, "\r")
	}
	return strings.TrimSuffix(text, "\r")
}

// UCFirst makes the first letter upper case, as ucfirst of PHP 8: only a to z change.
func UCFirst(text string) string {
	if text == "" || text[0] < 'a' || text[0] > 'z' {
		return text
	}
	return string(text[0]-'a'+'A') + text[1:]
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
	start := 0 // of the text that is not written yet
	for i, r := range text {
		if r >= 0x20 && r < 0x80 && r != '"' && r != '\\' && r != '/' {
			continue
		}
		out.WriteString(text[start:i])
		start = i + utf8.RuneLen(r)
		if short := strings.IndexByte("\"\\/\b\f\n\r\t", byte(r)); r < 0x80 && short >= 0 {
			out.WriteByte('\\')
			out.WriteByte(`"\/bfnrt`[short])
		} else if r >= 0x10000 {
			high, low := utf16.EncodeRune(r)
			writeUnicode(&out, high)
			writeUnicode(&out, low)
		} else {
			writeUnicode(&out, r)
		}
	}
	out.WriteString(text[start:])
	out.WriteByte('"')
	return out.String(), nil
}

func writeUnicode(out *strings.Builder, r rune) {
	const hex = "0123456789abcdef"
	out.Write([]byte{'\\', 'u', hex[r>>12&15], hex[r>>8&15], hex[r>>4&15], hex[r&15]})
}
