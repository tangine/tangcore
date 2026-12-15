//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestDefIdent — struct type, list / file / SpecRef Spec var, plain const
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDefIdent(t *testing.T) {
	cases := []struct {
		d    ast.Definition
		want string
	}{
		{ast.Definition{Name: "app form", Kind: ast.StructDef}, "AppForm"},
		{ast.Definition{Name: "domains", Kind: ast.StringListDef}, "domainsSpec"},
		{ast.Definition{Name: "max", Kind: ast.ConstDef, SpecRef: &ast.Ref{Name: "f"}}, "maxSpec"},
		{ast.Definition{Name: "limit", Kind: ast.ConstDef}, "limit"},
	}
	for _, tc := range cases {
		if got := defIdent(tc.d); got != tc.want {
			t.Errorf("defIdent(%v) = %q, want %q", tc.d.Name, got, tc.want)
		}
	}
}
