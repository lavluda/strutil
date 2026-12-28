package strutil

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Truncate cuts text that has more than limit characters and adds ending, such as "…" or "".
// The result never has more than limit characters, with the ending. If the ending does not fit,
// it is left out. A letter with its accents, a flag or a joined emoji counts as one character.
func Truncate(text string, limit int, ending string) string {
	kept, ending, _ := truncate(text, limit, ending)
	return kept + ending
}

// TruncateWords is like Truncate, but does not cut inside a word, unless the first word is
// already too long. White space before the ending is removed.
func TruncateWords(text string, limit int, ending string) string {
	kept, ending, isCut := truncate(text, limit, ending)
	if !isCut {
		return text
	}
	next, _ := utf8.DecodeRuneInString(text[len(kept):])
	if !unicode.IsSpace(next) {
		if i := strings.LastIndexFunc(kept, unicode.IsSpace); i >= 0 && strings.TrimSpace(kept[:i]) != "" {
			kept = kept[:i]
		}
	}
	return strings.TrimRightFunc(kept, unicode.IsSpace) + ending
}

func truncate(text string, limit int, ending string) (kept, end string, isCut bool) {
	if _, fits := prefix(text, limit); fits {
		return text, "", false
	}
	room := limit
	for rest := ending; rest != ""; rest = rest[charSize(rest):] {
		room--
	}
	if room < 0 {
		room, ending = limit, ""
	}
	kept, _ = prefix(text, room)
	return kept, ending, true
}

// prefix returns the first count characters, and if that is all of text.
func prefix(text string, count int) (string, bool) {
	size := 0
	for ; count > 0 && size < len(text); count-- {
		size += charSize(text[size:])
	}
	return text[:size], size == len(text)
}

const joiner = '\u200D'

// charSize returns the bytes of the first character that a reader sees. text is not empty.
//
// shortcut: covers accents, emoji, flags and Korean, not every rule of Unicode (UAX #29); use its
// tables when a script is cut wrongly.
func charSize(text string) int {
	last, size := utf8.DecodeRuneInString(text)
	if last == '\r' && strings.HasPrefix(text[size:], "\n") {
		return size + 1
	}
	if unicode.IsControl(last) {
		return size
	}
	if next, more := utf8.DecodeRuneInString(text[size:]); isFlagLetter(last) && isFlagLetter(next) {
		size += more
	}
	for size < len(text) {
		next, more := utf8.DecodeRuneInString(text[size:])
		if !extends(next) && !(last == joiner && next >= 0x2000) {
			break
		}
		last = next
		size += more
	}
	return size
}

func isFlagLetter(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// extends reports if r belongs to the character before it.
func extends(r rune) bool {
	return unicode.IsMark(r) || r == joiner || r == '\u200C' ||
		r == '\u0E33' || r == '\u0EB3' || // the vowel am of Thai and Lao
		r >= 0x1F3FB && r <= 0x1F3FF || // skin colours
		r >= 0xE0020 && r <= 0xE007F || // flags of regions, such as Scotland
		r >= 0x1160 && r <= 0x11FF // Korean vowels and final consonants
}
