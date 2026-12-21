//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestReadFuncEntry — keyed, positional, non-literal and odd-keyed FuncEntry values
package gen

import (
	"go/parser"
	"reflect"
	"testing"
)

func TestReadFuncEntry(t *testing.T) {
	cases := map[string]funcsEntry{
		`x`:                                   {},
		`T{F, "in:\n"}`:                       {},
		`T{"Fn": F}`:                          {UsageKnown: true},
		`T{Fn: F, Usage: u}`:                  {},
		`T{Other: 1, Usage: "in:\n  a: t\n"}`: {In: []string{"a"}, UsageKnown: true},
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := readFuncEntry(e, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %#v, want %#v", src, got, want)
		}
	}
}
