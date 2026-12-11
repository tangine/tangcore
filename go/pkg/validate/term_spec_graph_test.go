//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestTermSpecGraph — a definition is no Spec, except a string list, a file list, or a value with a Spec constructor
package validate

import (
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestTermSpecGraph(t *testing.T) {
	cases := []struct {
		d    ast.Definition
		want bool
	}{
		{ast.Definition{Kind: ast.ConstDef}, true},
		{ast.Definition{Kind: ast.StructDef}, true},
		{ast.Definition{Kind: ast.ConstDef, SpecRef: &ast.Ref{Name: "T"}}, false},
		{ast.Definition{Kind: ast.StringListDef}, false},
		{ast.Definition{Kind: ast.FileSpecDef}, false},
	}
	for _, c := range cases {
		if got := violates(termSpecGraph(), c.d); got != c.want {
			t.Errorf("violates(%v) = %v, want %v", c.d.Kind, got, c.want)
		}
	}
}
