//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckSeeAliasIdents — a See alias with a space or punctuation is TGV-011; Hangul, keyword and empty aliases are not
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckSeeAliasIdents(t *testing.T) {
	doc := &ast.Document{Path: "s.md", Sees: []ast.See{
		{Alias: "계정 함수", Package: "internal/account", Line: 3},
		{Alias: "팔", Package: "robot/arm", Line: 4},
		{Alias: "error", Package: "x/errors", Line: 5},
		{Alias: "a-b", Package: "x/ab", Line: 6},
		{Alias: "_", Package: "x/u", Line: 7},
		{Alias: "", Package: "x/e", Line: 8},
		{Alias: "1x", Package: "x/n", Line: 9},
	}}
	errs := checkSeeAliasIdents(doc)
	want := []int{3, 6, 7, 9}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want lines %v", errs, want)
	}
	for i, e := range errs {
		d := e.(diag.Diagnostic)
		if d.Pos.Line != want[i] || d.Code != diag.CodeAliasIdent {
			t.Errorf("error %d = %#v, want line %d", i, d, want[i])
		}
	}
}
