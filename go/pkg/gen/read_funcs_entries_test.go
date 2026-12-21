//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestReadFuncsEntries — readable map literal vs. non-literal, positional and non-string keys
package gen

import (
	"go/parser"
	"testing"
)

func TestReadFuncsEntries(t *testing.T) {
	cases := map[string]bool{
		`x`:                   false,
		`T{1}`:                false,
		`T{k: T{}}`:           false,
		`T{"A": T{}, "B": x}`: true,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		entries, ok := readFuncsEntries(e, nil)
		if ok != want || (ok && len(entries) != 2) {
			t.Errorf("%s: got %v %v, want ok=%v", src, entries, ok, want)
		}
	}
}
