package strutil

import "strings"

// StripTags removes HTML and PHP tags and comments, with the rules of strip_tags of PHP.
// A "<" before a space stays. The result is not safe HTML: escape it before you show it.
func StripTags(text string) string {
	// Without these two, every byte stays.
	if !strings.ContainsAny(text, "<\x00") {
		return text
	}
	return string(stripTags([]byte(text)))
}

func cIsspace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == 0x0B || b == 0x0C || b == '\r'
}

func stripTags(input []byte) []byte {
	n := len(input)
	at := func(i int) byte {
		if i >= 0 && i < n {
			return input[i]
		}
		return 0
	}
	out := make([]byte, 0, n)

	// 0 text, 1 inside a tag, 2 inside `<?`, 3 inside `<!`, 4 inside a comment.
	var state uint8
	var depth uint32
	var inQuote byte
	var isXML bool
	var lastChar byte
	var parenBalance int32

	for p := 0; p < n; p++ {
		c := input[p]
		switch state {
		case 0:
			switch c {
			case 0:
			case '<':
				if inQuote != 0 {
					// dropped
				} else if cIsspace(at(p + 1)) {
					out = append(out, c)
				} else {
					lastChar = '<'
					state = 1
				}
			case '>':
				if depth > 0 {
					depth--
				} else if inQuote == 0 {
					out = append(out, c)
				}
			default:
				out = append(out, c)
			}
		case 1:
			switch c {
			case 0:
			case '<':
				if inQuote == 0 && !cIsspace(at(p+1)) {
					depth++
				}
			case '>':
				if depth > 0 {
					depth--
				} else if inQuote != 0 {
					// dropped
				} else {
					lastChar = '>'
					if isXML && p >= 1 && input[p-1] == '-' {
						// `-->` of an XML comment inside `<?xml`
					} else {
						inQuote = 0
						state = 0
						isXML = false
					}
				}
			case '"', '\'':
				if p != 0 && (inQuote == 0 || c == inQuote) {
					if inQuote != 0 {
						inQuote = 0
					} else {
						inQuote = c
					}
				}
			case '!':
				if p >= 1 && input[p-1] == '<' {
					state = 3
					lastChar = c
				}
			case '?':
				if p >= 1 && input[p-1] == '<' {
					parenBalance = 0
					state = 2
				}
			}
		case 2:
			switch c {
			case '(':
				if lastChar != '"' && lastChar != '\'' {
					lastChar = '('
					parenBalance++
				}
			case ')':
				if lastChar != '"' && lastChar != '\'' {
					lastChar = ')'
					parenBalance--
				}
			case '>':
				if depth > 0 {
					depth--
				} else if inQuote != 0 {
					// dropped
				} else if parenBalance == 0 && p >= 1 && lastChar != '"' && input[p-1] == '?' {
					inQuote = 0
					state = 0
				}
			case '"', '\'':
				if p >= 1 && input[p-1] != '\\' {
					if lastChar == c {
						lastChar = 0
					} else if lastChar != '\\' {
						lastChar = c
					}
					if p != 0 && (inQuote == 0 || c == inQuote) {
						if inQuote != 0 {
							inQuote = 0
						} else {
							inQuote = c
						}
					}
				}
			case 'l', 'L':
				if p > 4 &&
					(input[p-1] == 'm' || input[p-1] == 'M') &&
					(input[p-2] == 'x' || input[p-2] == 'X') &&
					input[p-3] == '?' &&
					input[p-4] == '<' {
					state = 1
					isXML = true
				}
			}
		case 3:
			switch c {
			case '>':
				if depth > 0 {
					depth--
				} else if inQuote == 0 {
					inQuote = 0
					state = 0
				}
			case '"', '\'':
				if p != 0 && input[p-1] != '\\' && (inQuote == 0 || c == inQuote) {
					if inQuote != 0 {
						inQuote = 0
					} else {
						inQuote = c
					}
				}
			case '-':
				if p >= 2 && input[p-1] == '-' && input[p-2] == '!' {
					state = 4
				}
			case 'E', 'e':
				if p > 6 {
					doctype := "pytcod"
					match := true
					for offset := 0; offset < len(doctype); offset++ {
						b := input[p-1-offset]
						if b >= 'A' && b <= 'Z' {
							b += 'a' - 'A'
						}
						if b != doctype[offset] {
							match = false
							break
						}
					}
					if match {
						state = 1
					}
				}
			}
		default:
			if c == '>' && inQuote == 0 && p >= 2 && input[p-1] == '-' && input[p-2] == '-' {
				inQuote = 0
				state = 0
			}
		}
	}

	return out
}
