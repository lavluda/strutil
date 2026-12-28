package php

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/lavluda/strutil"
)

// testdata/php_vectors.json was written by PHP 8.4 with testdata/vectors.php.
func TestSameAsPHP(t *testing.T) {
	data, err := os.ReadFile("testdata/php_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][9]string
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		t.Fatal(len(rows), err)
	}
	for _, row := range rows {
		for i := range row {
			text, err := base64.StdEncoding.DecodeString(row[i])
			if err != nil {
				t.Fatal(err)
			}
			row[i] = string(text)
		}
		quoted, err := JSONQuote(row[0])
		// PHP gives false, which is empty here.
		if (err != nil) != (row[4] == "") {
			t.Fatalf("JSONQuote(%q): %v", row[0], err)
		}
		got := [8]string{strutil.StripTags(row[0]), strutil.URLDecode(row[0]), CSVLine([]string{"x", row[0]}), quoted,
			URLEncode(row[0]), EscapeHTML(row[0]), UCFirst(row[0]), strings.Join(ParseCSVLine(row[0]), "|")}
		for i, name := range []string{"StripTags", "URLDecode", "CSVLine", "JSONQuote", "URLEncode", "EscapeHTML", "UCFirst", "ParseCSVLine"} {
			if name == "ParseCSVLine" && !utf8.ValidString(row[0]) {
				continue // PHP can lose the last bytes.
			}
			if got[i] != row[i+1] {
				t.Errorf("%s(%q) = %q, PHP gives %q", name, row[0], got[i], row[i+1])
			}
		}
	}
}

func TestJSONQuoteRefusesInvalidUTF8(t *testing.T) {
	if _, err := JSONQuote("\xff"); !errors.Is(err, ErrUTF8) {
		t.Error(err)
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add("a b~<é\x00\"\\/\xff")
	f.Fuzz(func(t *testing.T, text string) {
		if got := strutil.URLDecode(URLEncode(text)); got != text {
			t.Errorf("URL: %q became %q", text, got)
		}
		if got := strutil.StripTags(text); len(got) > len(text) {
			t.Errorf("StripTags(%q) = %q", text, got)
		}
		if got := EscapeHTML(text); strings.ContainsAny(got, `<>"'`) || !utf8.ValidString(got) {
			t.Errorf("EscapeHTML(%q) = %q", text, got)
		}
		ParseCSVLine(text)
		if quoted, err := JSONQuote(text); err == nil {
			var got string
			if err := json.Unmarshal([]byte(quoted), &got); err != nil || got != text {
				t.Errorf("JSON: %q became %q: %v", text, got, err)
			}
		}
	})
}
