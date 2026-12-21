//ff:func feature=tangdown type=validator control=sequence
//ff:what TestReportIdentCollisions — later owner reported against the first; same owner and repeated pairs skipped
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestReportIdentCollisions(t *testing.T) {
	entries := []goIdentEntry{
		{"x", "rule \"x\"", ast.Span{Line: 1}},
		{"x", "rule \"x\"", ast.Span{Line: 2}},
		{"xGraph", "case \"x\"", ast.Span{Line: 3}},
		{"x", "rule \"X\"", ast.Span{Line: 4}},
		{"X", "rule \"X\"", ast.Span{Line: 4}},
		{"xGraph", "case \"x graph\"", ast.Span{Line: 5}},
		{"xGraph", "case \"x graph\"", ast.Span{Line: 5}},
	}
	errs := reportIdentCollisions("p", "s: ", entries)
	want := []string{
		`p:4: s: rule "X" becomes Go identifier "x", colliding with rule "x"`,
		`p:5: s: case "x graph" becomes Go identifier "xGraph", colliding with case "x"`,
	}
	if len(errs) != 2 || errs[0].Error() != want[0] || errs[1].Error() != want[1] {
		t.Fatalf("got %v", errs)
	}
}
