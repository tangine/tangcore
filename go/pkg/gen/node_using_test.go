//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestNodeUsing — own using wins; any checking clause has none; otherwise the Rules entry's using, or nil
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestNodeUsing(t *testing.T) {
	ruleRef := &ast.Ref{Alias: "auth", Name: "Verify"}
	own := &ast.Ref{Name: "local"}
	gc := &genContext{
		Doc: &ast.Document{Cases: []ast.Case{{Name: "here"}}},
		Rules: map[string]ast.InlineRule{
			"n":    {Name: "n", Using: ruleRef},
			"bare": {Name: "bare"},
		},
	}
	cases := []struct {
		name string
		n    ast.Node
		want *ast.Ref
	}{
		{"own using", ast.Node{Name: "n", Using: own}, own},
		{"alias checking", ast.Node{Name: "n", Checking: &ast.Ref{Alias: "a", Name: "x"}}, nil},
		{"local checking", ast.Node{Name: "n", Checking: &ast.Ref{Name: "here"}}, nil},
		{"same-package checking of another document", ast.Node{Name: "n", Checking: &ast.Ref{Name: "elsewhere"}}, nil},
		{"rule using", ast.Node{Name: "n"}, ruleRef},
		{"rule without host function", ast.Node{Name: "bare"}, nil},
		{"plain", ast.Node{Name: "p"}, nil},
	}
	for _, c := range cases {
		if got := nodeUsing(gc, c.n); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
