package php

import (
	"strings"
	"unicode/utf8"
)

// EscapeHTML makes text safe inside HTML text and quoted attributes, as htmlspecialchars of
// PHP 8.1 and newer, and {{ }} of Blade. Invalid UTF-8 becomes U+FFFD.
func EscapeHTML(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); {
		size := 1
		switch c := text[i]; {
		case c == '&':
			out.WriteString("&amp;")
		case c == '"':
			out.WriteString("&quot;")
		case c == '\'':
			out.WriteString("&#039;")
		case c == '<':
			out.WriteString("&lt;")
		case c == '>':
			out.WriteString("&gt;")
		case c < utf8.RuneSelf:
			out.WriteByte(c)
		default:
			var r rune
			r, size = utf8.DecodeRuneInString(text[i:])
			if r == utf8.RuneError && size == 1 {
				size = invalidSize(text[i:])
				out.WriteString("\uFFFD")
			} else {
				out.WriteString(text[i : i+size])
			}
		}
		i += size
	}
	return out.String()
}

// invalidSize returns how many bytes PHP replaces with one U+FFFD: those that the first byte
// announces, but not a byte that can start a character.
func invalidSize(text string) int {
	size := 1
	switch c := text[0]; {
	case c >= 0xC2 && c <= 0xDF:
		size = 2
	case c >= 0xE0 && c <= 0xEF:
		size = 3
	case c >= 0xF0 && c <= 0xF4:
		size = 4
	}
	for i := 1; i < size; i++ {
		if i == len(text) || text[i] < 0x80 || text[i] >= 0xC2 && text[i] <= 0xF4 {
			return i
		}
	}
	return size
}
