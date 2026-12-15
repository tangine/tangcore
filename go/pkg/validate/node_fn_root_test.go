//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestNodeFnRoot — using ref, checking alias, local Checking wrapper, rule uses ref, own name
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNodeFnRoot(t *testing.T) {
	idx := identIndex{
		rules: map[string]ast.InlineRule{"hosted": {Using: &ast.Ref{Alias: "h", Name: "f"}}},
		cases: map[string]bool{"can go": true},
	}
	cases := []struct {
		n    ast.Node
		want string
	}{
		{ast.Node{Name: "a", Using: &ast.Ref{Alias: "m", Name: "isA"}}, "m"},
		{ast.Node{Name: "a", Checking: &ast.Ref{Alias: "o", Name: "x"}}, "o"},
		{ast.Node{Name: "a", Checking: &ast.Ref{Name: "can go"}}, "CheckingCanGo"},
		{ast.Node{Name: "a", Checking: &ast.Ref{Name: "missing"}}, "a"},
		{ast.Node{Name: "hosted"}, "h"},
		{ast.Node{Name: "order received"}, "orderReceived"},
	}
	for _, tc := range cases {
		if got := nodeFnRoot(tc.n, idx); got != tc.want {
			t.Errorf("nodeFnRoot(%+v) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
