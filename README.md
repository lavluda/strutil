# strutil

Text functions for Go that the standard library does not have. They work with Unicode text, never fail, and have
no dependencies.

```sh
go get github.com/lavluda/strutil
```

| Call | Result |
| --- | --- |
| `Truncate("Hello world", 8, "…")` | `Hello w…` |
| `TruncateWords("Hello world", 8, "…")` | `Hello…` |
| `Slug("Café & Bar")` | `cafe-bar` |
| `Snake("HTTPServer")` | `http_server` |
| `Kebab("userID")` | `user-id` |
| `Camel("user_id")` | `userId` |
| `Pascal("user_id")` | `UserId` |
| `UpperFirst("élan")` | `Élan` |
| `LowerFirst("Élan")` | `élan` |
| `Title("don't panic")` | `Don't Panic` |
| `Initials("Ada Lovelace")` | `AL` |
| `RemoveAccents("Łódź")` | `Lodz` |
| `Squish("  a \n b ")` | `a b` |
| `Mask("4242424242424242", 4)` | `************4242` |
| `Between("a [b] c", "[", "]")` | `b`, `true` |
| `Length("👨‍👩‍👧é")` | `2` |
| `PadLeft("7", 3, "0")` | `007` |
| `PadRight("ab", 4, ".")` | `ab..` |
| `Center("ab", 6, "-")` | `--ab--` |
| `Wrap("The quick brown fox", 9)` | `The quick\nbrown fox` |
| `Dedent("\t\ta\n\t\t\tb")` | `a\n\tb` |
| `Distance("kitten", "sitting")` | `3` |
| `StripTags("<p>Hello <b>you</b></p>")` | `Hello you` |
| `URLDecode("100%+caf%C3%A9")` | `100% café` |

- `Truncate`, `Length`, `Wrap` and the padding functions count the characters that a reader sees: a letter with its accents, a flag or a joined emoji is one.
  Wide characters, such as Chinese ones, count as one too.
- The ending of `Truncate` counts, so the result is never longer than the limit.
- `Wrap` breaks only at spaces and tabs, and does not cut a word that is too long.
- `Slug` removes accents from Latin letters and keeps the letters of other scripts.
- `Mask` hides everything when the text is not longer than the part to show.
- `StripTags` does not give safe HTML. Escape the result with `html.EscapeString`.
- `URLDecode` keeps an invalid `%`, where `url.QueryUnescape` fails.

## The same results as PHP

`github.com/lavluda/strutil/php` is for programs that move from PHP to Go, or share data with PHP.

| Function | Same as |
| --- | --- |
| `php.CSVLine(fields)` | `fputcsv` |
| `php.ParseCSVLine(line)` | `str_getcsv` |
| `php.JSONQuote(text)` | `json_encode` of a text |
| `php.URLEncode(text)` | `urlencode` |
| `php.EscapeHTML(text)` | `htmlspecialchars` |
| `php.UCFirst(text)` | `ucfirst` |

`StripTags` and `URLDecode` are the same as `strip_tags` and `urldecode`. The tests compare all eight with 4,000 texts
from PHP 8.4, with the default flags. One exception: `str_getcsv` can lose the last bytes of text that is not valid
UTF-8, and `ParseCSVLine` keeps them.

## From 0.1 to 0.2

`CSVLine`, `JSONQuote` and `ErrUTF8` moved to the `php` package.

## License

[MIT](LICENSE)
