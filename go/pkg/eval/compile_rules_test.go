//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompileRules — tests document-order rule compilation and error propagation
package eval

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCompileRules(t *testing.T) {
	rules := []ast.InlineRule{
		{Name: "b", Using: &ast.Ref{Name: "a"}},
		{Name: "a", Using: &ast.Ref{Alias: "x", Name: "Has"}},
	}
	compiled := map[string]evalFunc{}
	dr := docResolver{host: hostResolver(), ruleSet: map[string]bool{"a": true, "b": true}, compiled: compiled}
	if err := compileRules(rules, dr, compiled); err != nil {
		t.Fatalf("compile: %v", err)
	}
	if len(compiled) != 2 {
		t.Fatalf("want 2 compiled rules, got %d", len(compiled))
	}
	if b, _ := compiled["b"](newScope(testCtx(), nil)); b != 1 {
		t.Fatal("rule b should hold via its sibling rule a")
	}
	if err := compileRules([]ast.InlineRule{{Name: "c"}}, dr, map[string]evalFunc{}); err == nil {
		t.Fatal("want compile error for a rule without a host function")
	}
}
