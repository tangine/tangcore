//ff:func feature=tangdown type=validator control=sequence
//ff:what TestFuncsLoadErrs — one TGV-040 per looked-up alias with a Problem, at its first See; others are skipped
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestFuncsLoadErrs gives Sees for an alias never looked up, one with a
// readable table, one with a Problem declared twice and one with a Problem
// whose package path has no position.
func TestFuncsLoadErrs(t *testing.T) {
	doc := &ast.Document{Path: "a.md", Sees: []ast.See{
		{Alias: "u", Line: 1},
		{Alias: "ok", Line: 2},
		{Alias: "bad", Line: 3, PackageSpan: ast.Span{Line: 3, Col: 9, EndLine: 3, EndCol: 20}},
		{Alias: "bad", Line: 4},
		{Alias: "gone", Line: 5, Col: 1, EndLine: 5, EndCol: 30},
	}}
	cache := map[string]*funcsTable{
		"ok":   {},
		"bad":  {Problem: "cannot parse"},
		"gone": {Problem: "cannot locate"},
	}
	errs := funcsLoadErrs(doc, cache)
	if len(errs) != 2 {
		t.Fatalf("funcsLoadErrs = %v, want two", errs)
	}
	if errs[0].Code != diag.CodeFuncsLoad || errs[0].Pos != (diagnostic.Pos{File: "a.md", Line: 3, Col: 9}) || errs[1].Pos != (diagnostic.Pos{File: "a.md", Line: 5, Col: 1}) || errs[1].End != (diagnostic.Pos{Line: 5, Col: 30}) {
		t.Errorf("funcsLoadErrs = %+v", errs)
	}
}
