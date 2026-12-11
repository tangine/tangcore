//ff:func feature=tango type=analyzer control=iteration dimension=1
//ff:what TestIsNamedType — plain and qualified names match, other names and expressions do not
package gen

import (
	"go/parser"
	"testing"
)

func TestIsNamedType(t *testing.T) {
	cases := map[string]bool{
		"Context":         true,
		"toulmin.Context": true,
		"toulmin.Specs":   false,
		"Specs":           false,
		"*Context":        false,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := isNamedType(e, "Context"); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}
