//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckDuplicatesLocations — retain every distinct duplicate's second span and first-declaration line in encounter order
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckDuplicatesLocations(t *testing.T) {
	locs := []nameLoc{
		{Name: "ab", At: ast.Span{Line: 1}},
		{Name: "cd", At: ast.Span{Line: 2}},
		{Name: "cd", At: ast.Span{Line: 3, Col: 7, EndLine: 3, EndCol: 11}},
		{Name: "cd", At: ast.Span{Line: 4}},
		{Name: "AB", At: ast.Span{Line: 5}},
		{Name: "ab", At: ast.Span{Line: 6, Col: 3, EndLine: 6, EndCol: 7}},
	}
	errs := checkDuplicates("names.md", "", "term", locs)
	if len(errs) != 2 {
		t.Fatalf("expected two names, got %v", errs)
	}
	first, second := errs[0].(diag.List)[0], errs[1].(diag.List)[0]
	if first.Code != diag.CodeDuplicateName || first.Message != `duplicate term "cd" (first declared at line 2)` || first.Pos != (diagnostic.Pos{File: "names.md", Line: 3, Col: 7}) || first.End != (diagnostic.Pos{Line: 3, Col: 11}) {
		t.Errorf("first duplicate: %+v", first)
	}
	if second.Code != diag.CodeDuplicateName || second.Message != `duplicate term "ab" (first declared at line 1)` || second.Pos != (diagnostic.Pos{File: "names.md", Line: 6, Col: 3}) || second.End != (diagnostic.Pos{Line: 6, Col: 7}) {
		t.Errorf("second duplicate: %+v", second)
	}
}
