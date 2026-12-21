//ff:func feature=custom type=test control=iteration dimension=1
//ff:what selectorKey — 파일의 tangine 이름으로 한정된 타입만 열쇠로, X가 식별자가 아니거나 다른 패키지면 ?
package custom

import (
	"go/ast"
	"go/parser"
	"testing"
)

func TestSelectorKey(t *testing.T) {
	q := qualifiers{tangine: "tm"}
	cases := map[string]string{
		"tm.Context":  "tangine.Context",
		"tm.Backing":  "tangine.Backing",
		"ctx.Context": "?",
		"x.Context":   "?",
		"a.b.Context": "?",
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := selectorKey(e.(*ast.SelectorExpr), q); got != want {
			t.Errorf("selectorKey(%s) = %q, want %q", src, got, want)
		}
	}
}
