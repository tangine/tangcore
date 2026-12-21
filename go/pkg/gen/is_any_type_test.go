//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestIsAnyType — any, empty interface, interface with methods, other identifiers
package gen

import (
	"go/parser"
	"testing"
)

func TestIsAnyType(t *testing.T) {
	cases := map[string]bool{
		"any":              true,
		"interface{}":      true,
		"interface{ M() }": false,
		"int":              false,
		"pkg.any":          false,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := isAnyType(e); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}
