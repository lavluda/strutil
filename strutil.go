// Package strutil has text functions that the Go standard library does not have: cutting text
// at a length, slugs, changing between snake_case and camelCase, masking, and removing HTML tags.
// They work with Unicode text, never fail, and have no dependencies.
//
// The package strutil/php has functions with the same results as those of PHP.
package strutil

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// UpperFirst makes the first letter upper case.
func UpperFirst(text string) string { return mapFirst(text, unicode.ToTitle) }

// LowerFirst makes the first letter lower case.
func LowerFirst(text string) string { return mapFirst(text, unicode.ToLower) }

func mapFirst(text string, change func(rune) rune) string {
	r, size := utf8.DecodeRuneInString(text)
	changed := change(r)
	if changed == r {
		return text // also when text is empty or not valid UTF-8
	}
	return string(changed) + text[size:]
}

// Squish removes the white space at both ends, and makes one space of all other white space.
func Squish(text string) string { return strings.Join(strings.Fields(text), " ") }

// Mask replaces all but the last visible characters with "*". A text that has no more than
// visible characters is masked completely, so that a short secret is never shown.
func Mask(text string, visible int) string {
	count := 0
	for rest := text; rest != ""; rest = rest[charSize(rest):] {
		count++
	}
	if visible < 0 || visible >= count {
		visible = 0
	}
	rest := text
	for range count - visible {
		rest = rest[charSize(rest):]
	}
	return strings.Repeat("*", count-visible) + rest
}
