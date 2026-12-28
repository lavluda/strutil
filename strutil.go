// Package strutil has text functions that the Go standard library does not have: cutting, padding
// and wrapping text, slugs, changing between snake_case and camelCase, masking, comparing, and
// removing HTML tags. They work with Unicode text, never fail, and have no dependencies.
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
	count := Length(text)
	if visible < 0 || visible >= count {
		visible = 0
	}
	rest := text
	for range count - visible {
		rest = rest[charSize(rest):]
	}
	return strings.Repeat("*", count-visible) + rest
}

// Between returns the text between the first start and the first end after it. ok is false if one
// of them is missing.
func Between(text, start, end string) (between string, ok bool) {
	_, rest, hasStart := strings.Cut(text, start)
	between, _, hasEnd := strings.Cut(rest, end)
	if !hasStart || !hasEnd {
		return "", false
	}
	return between, true
}

// Initials returns the first letter or digit of each word in upper case: "Ada Lovelace" becomes
// "AL". Words are separated by white space.
func Initials(text string) string {
	var out strings.Builder
	for _, word := range strings.Fields(text) {
		word = strings.TrimLeftFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if word != "" {
			out.WriteString(UpperFirst(word[:charSize(word)]))
		}
	}
	return out.String()
}

// Distance returns how many letters must be added, removed or replaced to make b from a (the
// Levenshtein distance), for example to suggest a name after a typing error. It counts Unicode
// code points. The time grows with len(a) * len(b), so limit the length of text from users.
func Distance(a, b string) int {
	from, to := []rune(a), []rune(b)
	row := make([]int, len(to)+1) // the distances from the start of from to each start of to
	for j := range row {
		row[j] = j
	}
	for i, r := range from {
		diagonal := row[0]
		row[0] = i + 1
		for j, other := range to {
			replaced := diagonal
			if r != other {
				replaced++
			}
			diagonal = row[j+1]
			row[j+1] = min(replaced, row[j]+1, diagonal+1)
		}
	}
	return row[len(to)]
}
