//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestUsageString — literal concatenation and each unreadable operand
package gen

import (
	"go/parser"
	"testing"
)

func TestUsageString(t *testing.T) {
	cases := []struct {
		src  string
		want string
		ok   bool
	}{
		{`"a" + "b" + ` + "`c`", "abc", true},
		{`"a" - "b"`, "", false},
		{`x + "b"`, "", false},
		{`"a" + x`, "a", false},
		{`1`, "", false},
	}
	for _, c := range cases {
		e, err := parser.ParseExpr(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if got, ok := usageString(e); got != c.want || ok != c.ok {
			t.Errorf("%s: got %q %v, want %q %v", c.src, got, ok, c.want, c.ok)
		}
	}
}
