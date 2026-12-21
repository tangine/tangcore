//ff:func feature=tangdown type=engine control=sequence
//ff:what TestDocResolverPredicate — tests sibling-rule-first predicate resolution vs the host
package eval

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestDocResolverPredicate(t *testing.T) {
	host := fakeResolver{predicates: map[string]func(tangine.Context, tangine.Backing) (float64, any){
		"nlp\x00spam": func(tangine.Context, tangine.Backing) (float64, any) { return 1, "host" },
	}}
	d := docResolver{
		host:    host,
		ruleSet: map[string]bool{"r": true},
		compiled: map[string]evalFunc{
			"r": func(sc *scope) (float64, any) { return 1, "rule" },
		},
	}

	fn, ok := d.Predicate("", "r")
	if !ok {
		t.Fatal("bare rule name should resolve to the sibling rule")
	}
	if b, w := fn(testCtx(), nil); b != 1 || w != "rule" {
		t.Fatalf("sibling rule closure: got %v,%v", b, w)
	}
	fn, ok = d.Predicate("nlp", "spam")
	if !ok {
		t.Fatal("aliased call should delegate to the host")
	}
	if b, w := fn(testCtx(), nil); b != 1 || w != "host" {
		t.Fatalf("host predicate: got %v,%v", b, w)
	}
	if _, ok := d.Predicate("", "unknown"); ok {
		t.Fatal("bare non-rule name should miss via the host")
	}
}
