//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestCheckingTarget — the key of a checked case in the same or an aliased package, "" when unresolvable
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckingTarget(t *testing.T) {
	lib := &tangdownPackage{Dir: "lib", Abs: "/x/lib"}
	lib.Docs = []*packageDoc{{Path: "lib/l.md", AST: &ast.Document{Cases: []ast.Case{{Name: "far"}}}}}
	d := &packageDoc{Path: "app/a.md", AST: &ast.Document{Cases: []ast.Case{{Name: "near"}}},
		Tangdown: map[string]*tangdownPackage{"lib": lib}}
	p := &tangdownPackage{Dir: "app", Abs: "/x/app", Docs: []*packageDoc{d}}
	cases := []struct {
		node ast.Node
		want string
	}{
		{ast.Node{Name: "plain"}, ""},
		{ast.Node{Checking: &ast.Ref{Name: "near"}}, "/x/app/a.md#near"},
		{ast.Node{Checking: &ast.Ref{Name: "missing"}}, ""},
		{ast.Node{Checking: &ast.Ref{Alias: "lib", Name: "far"}}, "/x/lib/l.md#far"},
		{ast.Node{Checking: &ast.Ref{Alias: "gopkg", Name: "far"}}, ""},
	}
	for _, c := range cases {
		if got := checkingTarget(p, d, c.node); got != c.want {
			t.Errorf("checkingTarget(%+v) = %q, want %q", c.node, got, c.want)
		}
	}
}
