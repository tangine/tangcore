//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGoImportName — keyword and predeclared aliases get the pkg suffix; ordinary aliases pass through as written
package gen

import "testing"

func TestGoImportName(t *testing.T) {
	cases := map[string]string{
		"error":      "errorpkg",
		"func":       "funcpkg",
		"any":        "anypkg",
		"nil":        "nilpkg",
		"iota":       "iotapkg",
		"max":        "maxpkg",
		"comparable": "comparablepkg",
		"Error":      "errorpkg",
		"bank":       "bank",
		"errors":     "errors",
		"log":        "log",
	}
	for alias, want := range cases {
		if got := goImportName(alias); got != want {
			t.Errorf("goImportName(%q) = %q, want %q", alias, got, want)
		}
	}
}
