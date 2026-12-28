# strutil

Text functions for Go that the standard library does not have. No dependencies.

| Function | Does |
| --- | --- |
| `StripTags(text)` | Removes HTML tags and comments. The result is not safe HTML: escape it. |
| `URLDecode(text)` | Decodes `%XX` and `+`, and keeps an invalid `%` |
| `CSVLine(fields)` | One CSV row, as `fputcsv` writes it |
| `JSONQuote(text)` | A JSON string in ASCII, as `json_encode` writes it |

The results are the same as those of `strip_tags`, `urldecode`, `fputcsv` and `json_encode`
of PHP 8.4. The tests compare 4,000 generated texts.

## License

[MIT](LICENSE)
