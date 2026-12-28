package strutil_test

import (
	"fmt"

	"github.com/lavluda/strutil"
)

func ExampleTruncate() {
	fmt.Println(strutil.Truncate("Hello world", 8, "…"))
	// Output: Hello w…
}

func ExampleTruncateWords() {
	fmt.Println(strutil.TruncateWords("Hello world", 8, "…"))
	// Output: Hello…
}

func ExampleSlug() {
	fmt.Println(strutil.Slug("Café & Bar"))
	// Output: cafe-bar
}

func ExampleSnake() {
	fmt.Println(strutil.Snake("HTTPServer"), strutil.Kebab("userID"), strutil.Camel("user_id"), strutil.Pascal("user id"))
	// Output: http_server user-id userId UserId
}

func ExampleMask() {
	fmt.Println(strutil.Mask("4242424242424242", 4))
	// Output: ************4242
}
