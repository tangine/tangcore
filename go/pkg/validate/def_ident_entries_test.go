//ff:func feature=tango type=validator control=sequence
//ff:what TestDefIdentEntries — a const with SpecRef yields const and Spec var; nameless definitions none
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDefIdentEntries(t *testing.T) {
	doc := &ast.Document{Defs: []ast.Definition{
		{Name: "max", Kind: ast.ConstDef, SpecRef: &ast.Ref{Name: "f"}, Line: 1},
		{Name: "limit", Kind: ast.ConstDef, Line: 2},
		{Name: "中", Kind: ast.ConstDef},
	}}
	want := []goIdentEntry{{"maxSpec", `definition "max"`, ast.Span{Line: 1}}, {"max", `definition "max"`, ast.Span{Line: 1}}, {"limit", `definition "limit"`, ast.Span{Line: 2}}}
	if got := defIdentEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
