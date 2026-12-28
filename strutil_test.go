package strutil

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

// testdata/php_vectors.json was written by PHP 8.4 with testdata/vectors.php.
func TestSameAsPHP(t *testing.T) {
	data, err := os.ReadFile("testdata/php_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][5]string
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
		if err != nil {
			t.Fatal(err)
		}
		got := [4]string{StripTags(row[0]), URLDecode(row[0]), CSVLine([]string{"x", row[0]}), quoted}
		for i, name := range []string{"StripTags", "URLDecode", "CSVLine", "JSONQuote"} {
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
