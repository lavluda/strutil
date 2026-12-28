package strutil

import (
	"strings"
	"unicode"
)

// Slug makes text ready for a URL: lower case words with "-" between them. Latin letters lose
// their accents ("ä" becomes "a", "ß" becomes "ss"). Letters of other scripts stay as they are.
// The result is empty when text has no letter or digit.
func Slug(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	gap := false   // a "-" is due before the next letter
	latin := false // the last letter was Latin
	for _, r := range text {
		r = unicode.ToLower(r)
		plain, hasAccent := withoutAccent[r]
		switch {
		case unicode.IsMark(r):
			// An accent that is a character of its own. Other scripts need their marks.
			if out.Len() > 0 && !gap && !latin {
				out.WriteRune(r)
			}
			continue
		case isApostrophe(r) || unicode.Is(unicode.Cf, r):
			continue // "don't" is one word, and invisible characters are not wanted
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			gap = out.Len() > 0
			continue
		}
		if gap {
			out.WriteByte('-')
			gap = false
		}
		latin = hasAccent || r < unicode.MaxASCII
		if hasAccent {
			out.WriteString(plain)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func isApostrophe(r rune) bool { return r == '\'' || r == '’' }

var withoutAccent = func() map[rune]string {
	letters := make(map[rune]string)
	for plain, accented := range accents {
		for _, r := range accented {
			letters[r] = plain
		}
	}
	return letters
}()

// The lower case Latin letters of Unicode (U+00C0 to U+024F and U+1E00 to U+1EFF) that have a
// decomposition to a to z, and the usual spelling of some others.
var accents = map[string]string{
	"a":  "àáâãäåāăąǎǟǡǻȁȃȧḁạảấầẩẫậắằẳẵặ",
	"ae": "æǣǽ",
	"b":  "ḃḅḇ",
	"c":  "çćĉċčḉ",
	"d":  "ðďđḋḍḏḑḓ",
	"dz": "ǆǳ",
	"e":  "èéêëēĕėęěȅȇȩəḕḗḙḛḝẹẻẽếềểễệ",
	"f":  "ƒḟ",
	"g":  "ĝğġģǧǵḡ",
	"h":  "ĥħȟḣḥḧḩḫẖ",
	"i":  "ìíîïĩīĭįıǐȉȋḭḯỉị",
	"ij": "ĳ",
	"j":  "ĵǰ",
	"k":  "ķĸǩḱḳḵ",
	"l":  "ĺļľłḷḹḻḽ",
	"lj": "ǉ",
	"m":  "ḿṁṃ",
	"n":  "ñńņňŋǹṅṇṉṋ",
	"nj": "ǌ",
	"o":  "òóôõöøōŏőơǒǫǭǿȍȏȫȭȯȱṍṏṑṓọỏốồổỗộớờởỡợ",
	"oe": "œ",
	"p":  "ṕṗ",
	"r":  "ŕŗřȑȓṙṛṝṟ",
	"s":  "śŝşšſșṡṣṥṧṩẛ",
	"ss": "ß",
	"t":  "ţťŧțṫṭṯṱẗ",
	"th": "þ",
	"u":  "ùúûüũūŭůűųưǔǖǘǚǜȕȗṳṵṷṹṻụủứừửữự",
	"v":  "ṽṿ",
	"w":  "ŵẁẃẅẇẉẘ",
	"x":  "ẋẍ",
	"y":  "ýÿŷȳẏẙỳỵỷỹ",
	"z":  "źżžẑẓẕ",
}
