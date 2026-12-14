//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.entryKind — 키와 같은 이름의 공개 rule·do 함수는 종류, Fn 없음·이름 아님·키 불일치·없는 함수·비공개·value 꼴은 까닭
package custom

import (
	"go/ast"
	"strings"
	"testing"
)

func TestPkgBuilderEntryKind(t *testing.T) {
	b, _ := builderOf(t, "func Rule(c tm.Context, s tm.Backing) (float64, any) { return 0, nil }\n"+
		"func Do(c tm.Context, s tm.Backing) error { return nil }\n"+
		"func do(c tm.Context, s tm.Backing) error { return nil }\n"+
		"func Fee(c tm.Context, s tm.Backing) (any, error) { return nil, nil }\n"+
		"var V = 1\n")
	cases := []struct {
		key, fn string
		kind    Kind
		why     string
	}{
		{"Rule", "Rule", KindRule, ""},
		{"Do", "Do", KindDo, ""},
		{"Do", "", "", "has no Fn"},
		{"Do", "x.Do", "", "not the name"},
		{"Pay", "Do", "", "key must be the function name"},
		{"V", "V", "", "not a function declared"},
		{"do", "do", "", "not exported"},
		{"Fee", "Fee", "", "deprecated value"},
	}
	for _, c := range cases {
		var fn ast.Expr
		if c.fn != "" {
			fn = mustExpr(t, c.fn)
		}
		kind, why := b.entryKind(c.key, fn)
		if kind != c.kind || (why == "") != (c.why == "") || !strings.Contains(why, c.why) {
			t.Errorf("%s %s: %q %q", c.key, c.fn, kind, why)
		}
	}
}
