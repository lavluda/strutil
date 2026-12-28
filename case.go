package strutil

import (
	"strings"
	"unicode"
)

// Snake returns the words of text as snake_case. All four functions read words from spaces,
// punctuation and capitals: "userID", "user-id" and "User ID" are the same two words, and
// "HTTPServer" is "http" and "server". A digit stays with the letters before it.
func Snake(text string) string { return strings.Join(words(text), "_") }

// Kebab returns the words of text as kebab-case. See Snake.
func Kebab(text string) string { return strings.Join(words(text), "-") }

// Camel returns the words of text as camelCase: "user_id" becomes "userId". See Snake.
func Camel(text string) string {
	list := words(text)
	for i := 1; i < len(list); i++ {
		list[i] = UpperFirst(list[i])
	}
	return strings.Join(list, "")
}

// Pascal returns the words of text as PascalCase: "user_id" becomes "UserId". See Snake.
func Pascal(text string) string { return UpperFirst(Camel(text)) }

// isCapital leaves out the few capitals that have no lower case, such as "ϒ".
func isCapital(r rune) bool { return unicode.IsUpper(r) && unicode.ToLower(r) != r }

// words returns the words of text in lower case.
func words(text string) []string {
	var list []string
	var word []rune
	hasLetter := false
	end := func() {
		if len(word) > 0 {
			list = append(list, strings.ToLower(string(word)))
		}
		word, hasLetter = word[:0], false
	}
	runes := []rune(text)
	for i, r := range runes {
		isLetter := unicode.IsLetter(r)
		if isApostrophe(r) {
			continue // "don't" is one word
		}
		if !isLetter && !unicode.IsDigit(r) && !(unicode.IsMark(r) && len(word) > 0) {
			end()
			continue
		}
		// "2FA" is one word, so digits alone do not end before a capital.
		if isCapital(r) && hasLetter {
			startsWord := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if !isCapital(word[len(word)-1]) || startsWord {
				end()
			}
		}
		word = append(word, r)
		hasLetter = hasLetter || isLetter
	}
	end()
	return list
}
