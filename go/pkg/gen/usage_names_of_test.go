//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestUsageNamesOf — non-literal Usage, readable literal concatenation, literal outside the subset
package gen

import (
	"go/parser"
	"reflect"
	"testing"
)

func TestUsageNamesOf(t *testing.T) {
	type result struct {
		in, out []string
		ok      bool
	}
	cases := map[string]result{
		`u`:                                     {},
		`"in:\n" + "  a: t\n" + "out:\n  b: t"`: {in: []string{"a"}, out: []string{"b"}, ok: true},
		`"in: {}"`:                              {},
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		in, out, ok := usageNamesOf(e)
		if got := (result{in, out, ok}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", src, got, want)
		}
	}
}
