package strutil

import (
	"strings"
	"unicode"
)

// Length returns how many characters a reader sees. A letter with its accents, a flag or a joined
// emoji is one. All functions of this package count this way, except for Distance.
func Length(text string) int {
	count := 0
	for ; text != ""; text = text[charSize(text):] {
		count++
	}
	return count
}

// PadLeft puts pad before text until it has length characters: PadLeft("7", 3, "0") is "007".
func PadLeft(text string, length int, pad string) string {
	return padding(length-Length(text), pad) + text
}

// PadRight puts pad after text until it has length characters.
func PadRight(text string, length int, pad string) string {
	return text + padding(length-Length(text), pad)
}

// Center puts pad on both sides of text until it has length characters. If the sides cannot be
// equal, the right one is longer.
func Center(text string, length int, pad string) string {
	missing := max(0, length-Length(text))
	return padding(missing/2, pad) + text + padding(missing-missing/2, pad)
}

func padding(count int, pad string) string {
	size := Length(pad)
	if count <= 0 || size == 0 {
		return ""
	}
	last, _ := prefix(pad, count%size)
	return strings.Repeat(pad, count/size) + last
}

// Wrap breaks text into lines of at most width characters, at spaces and tabs. The line breaks of
// text stay, and several spaces become one. A word that is longer than width gets its own line
// and is not cut, so that a link still works.
func Wrap(text string, width int) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		var out strings.Builder
		used := 0
		for _, word := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' || r == '\r' }) {
			length := Length(word)
			if used > 0 && used+1+length > width {
				out.WriteByte('\n')
				used = 0
			} else if used > 0 {
				out.WriteByte(' ')
				used++
			}
			out.WriteString(word)
			used += length
		}
		lines[i] = out.String()
	}
	return strings.Join(lines, "\n")
}

// Dedent removes the white space that all lines start with, so that a raw string can be indented
// like the code around it. Lines with only white space become empty and do not count.
func Dedent(text string) string {
	lines := strings.Split(text, "\n")
	indent, found := "", false
	for i, line := range lines {
		rest := strings.TrimLeft(line, " \t")
		if strings.TrimRight(rest, "\r") == "" {
			lines[i] = rest
			continue
		}
		own := line[:len(line)-len(rest)]
		if !found {
			indent, found = own, true
		}
		for !strings.HasPrefix(own, indent) {
			indent = indent[:len(indent)-1]
		}
	}
	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, indent)
	}
	return strings.Join(lines, "\n")
}

// Title makes the first letter of each word upper case and leaves the others as they are. Words
// are separated by white space, so "don't" becomes "Don't".
func Title(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for text != "" {
		end := strings.IndexFunc(text, unicode.IsSpace)
		if end < 0 {
			end = len(text)
		}
		out.WriteString(UpperFirst(text[:end]))
		text = text[end:]
		space := len(text) - len(strings.TrimLeftFunc(text, unicode.IsSpace))
		out.WriteString(text[:space])
		text = text[space:]
	}
	return out.String()
}
