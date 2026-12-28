package strutil

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func check(t *testing.T, call, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", call, got, want)
	}
}

func TestTruncate(t *testing.T) {
	const family, scotland = "👨‍👩‍👧", "🏴󠁧󠁢󠁳󠁣󠁴󠁿"
	for _, c := range []struct {
		text         string
		limit        int
		ending       string
		plain, words string
	}{
		{"", 0, "…", "", ""},
		{"Hello", 5, "…", "Hello", "Hello"},
		{"Hello world", 11, "…", "Hello world", "Hello world"},
		{"Hello world", 8, "…", "Hello w…", "Hello…"},
		{"Hello world", 6, "…", "Hello…", "Hello…"},
		{"Hello world", 7, "…", "Hello …", "Hello…"},
		{"Hello world", 3, "…", "He…", "He…"},
		{"  Hello", 4, "", "  He", "  He"},
		{"Hello world", 8, "...", "Hello...", "Hello..."},
		{"Hello", 2, "...", "He", "He"},
		{"Hello", 0, "…", "", ""},
		{"Hello", -1, "", "", ""},
		{"e\u0301e\u0301e\u0301", 2, "", "e\u0301e\u0301", "e\u0301e\u0301"},
		{family + family + "x", 2, "…", family + "…", family + "…"},
		{"🇧🇩🇫🇷🇩🇪", 2, "", "🇧🇩🇫🇷", "🇧🇩🇫🇷"},
		{"👍🏽👍🏽", 1, "", "👍🏽", "👍🏽"},
		{scotland + "ab", 2, "", scotland + "a", scotland + "a"},
		{"a\r\nb", 2, "", "a\r\n", "a"},
		{"น้ำน้ำ", 1, "", "น้ำ", "น้ำ"},
		{"日本語テキスト", 4, "…", "日本語…", "日本語…"},
		{"\xff\xfe\xfd", 2, "", "\xff\xfe", "\xff\xfe"},
	} {
		check(t, "Truncate "+c.text, Truncate(c.text, c.limit, c.ending), c.plain)
		check(t, "TruncateWords "+c.text, TruncateWords(c.text, c.limit, c.ending), c.words)
	}
}

func TestSlug(t *testing.T) {
	for text, want := range map[string]string{
		"Café & Bar":                "cafe-bar",
		"  --Hello,   World!-- ":    "hello-world",
		"Don't stop, it’s OK":       "dont-stop-its-ok",
		"Straße ÆØÅ Łódź İstanbul":  "strasse-aeoa-lodz-istanbul",
		"Cafe\u0301 Tiếng Việt":     "cafe-tieng-viet",
		"বাংলা ভাষা":                "বাংলা-ভাষা",
		"Привет, мир":               "привет-мир",
		"日本語 2026":                  "日本語-2026",
		"soft\u00ADhyphen v1.2 a_b": "softhyphen-v1-2-a-b",
		"🎉 \xff!":                   "",
	} {
		check(t, "Slug "+text, Slug(text), want)
	}
}

func TestCases(t *testing.T) {
	for text, want := range map[string][3]string{
		"userID":            {"user_id", "userId", "UserId"},
		"HTTPServer":        {"http_server", "httpServer", "HttpServer"},
		"getHTTPResponse2":  {"get_http_response2", "getHttpResponse2", "GetHttpResponse2"},
		"User  name-of_it.": {"user_name_of_it", "userNameOfIt", "UserNameOfIt"},
		"base64Encode":      {"base64_encode", "base64Encode", "Base64Encode"},
		"enable 2FA":        {"enable_2fa", "enable2fa", "Enable2fa"},
		"don't":             {"dont", "dont", "Dont"},
		"écoleÉtéΩmega":     {"école_été_ωmega", "écoleÉtéΩmega", "ÉcoleÉtéΩmega"},
		"ID":                {"id", "id", "Id"},
		"":                  {"", "", ""},
		"--":                {"", "", ""},
	} {
		check(t, "Snake "+text, Snake(text), want[0])
		check(t, "Kebab "+text, Kebab(text), strings.ReplaceAll(want[0], "_", "-"))
		check(t, "Camel "+text, Camel(text), want[1])
		check(t, "Pascal "+text, Pascal(text), want[2])
	}
}

func TestSmallFunctions(t *testing.T) {
	check(t, "UpperFirst", UpperFirst("élan Vital"), "Élan Vital")
	check(t, "LowerFirst", LowerFirst("Élan Vital"), "élan Vital")
	check(t, "UpperFirst", UpperFirst("")+UpperFirst("\xffa"), "\xffa")
	check(t, "Squish", Squish(" a \n\t b\u00A0 c "), "a b c")
	check(t, "Mask", Mask("4242424242424242", 4), "************4242")
	check(t, "Mask", Mask("naïve👍🏽", 2), "****e👍🏽")
	for _, visible := range []int{-1, 0, 4, 9} {
		check(t, "Mask", Mask("1234", visible), "****")
	}
	check(t, "StripTags", StripTags("<p>1 < 2 <b>ok</b></p>"), "1 < 2 ok")
	check(t, "URLDecode", URLDecode("100%+caf%C3%A9%4"), "100% café%4")
}

func Fuzz(f *testing.F) {
	f.Add("Hello wörld 👨‍👩‍👧 userID", 5)
	f.Add("e\u0301\r\n🇧🇩🇫🇷\xff", 2)
	f.Fuzz(func(t *testing.T, text string, limit int) {
		for _, cut := range []string{Truncate(text, limit, ""), TruncateWords(text, limit, "")} {
			if _, fits := prefix(cut, max(limit, 0)); !fits || !strings.HasPrefix(text, cut) {
				t.Errorf("cut of %q at %d is %q", text, limit, cut)
			}
		}
		for name, change := range map[string]func(string) string{"Slug": Slug, "Snake": Snake, "Kebab": Kebab, "Squish": Squish} {
			once := change(text)
			if again := change(once); name != "Squish" && !utf8.ValidString(once) || again != once {
				t.Errorf("%s(%q) = %q, and again %q", name, text, once, again)
			}
		}
		Camel(text)
		Mask(text, limit)
	})
}
