//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompileRule — host rules need a host function, a resolver and a resolvable predicate
package eval

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCompileRule(t *testing.T) {
	if _, err := compileRule(ast.InlineRule{Name: "bare"}, fakeResolver{}); err == nil || !strings.Contains(err.Error(), `rule "bare" has no host function`) {
		t.Fatalf("rule without host function: err = %v", err)
	}
	host := ast.InlineRule{Name: "spam", Using: &ast.Ref{Alias: "nlp", Name: "isSpam"}}
	if _, err := compileRule(host, nil); err == nil || !strings.Contains(err.Error(), "no resolver") {
		t.Fatalf("host rule without resolver: err = %v", err)
	}
	if _, err := compileRule(host, fakeResolver{}); err == nil || !strings.Contains(err.Error(), "unresolved host predicate nlp.isSpam") {
		t.Fatalf("unresolved host predicate: err = %v", err)
	}
	res := fakeResolver{predicates: map[string]func(tangine.Context, tangine.Backing) (float64, any){
		"nlp\x00isSpam": func(c tangine.Context, s tangine.Backing) (float64, any) {
			if len(s) != 1 {
				return -1, "host"
			}
			return 1, "host"
		},
	}}
	fn, err := compileRule(host, res)
	if err != nil {
		t.Fatalf("resolved host rule: %v", err)
	}
	if got, ev := fn(newScope(testCtx(), tangine.Backing{&testSpec{Name: "s"}})); got != 1 || ev != "host" {
		t.Fatalf("host closure must forward ctx and backing: got %v,%v", got, ev)
	}
}
