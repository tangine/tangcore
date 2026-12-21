//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompile — tests single-rule binding into a rule func and the error path
package eval

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCompile(t *testing.T) {
	fn, err := Compile(ast.InlineRule{Name: "r", Using: &ast.Ref{Alias: "x", Name: "Has"}}, hostResolver())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if b, ev := fn(testCtx(), nil); b != 1 || ev != "1" {
		t.Fatalf("compiled rule should hold with the host evidence, got %v %+v", b, ev)
	}
	if _, err := Compile(ast.InlineRule{Name: "r"}, hostResolver()); err == nil {
		t.Fatal("want compile error for a rule without a host function")
	}
}
