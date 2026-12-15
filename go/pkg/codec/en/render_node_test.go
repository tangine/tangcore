//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRenderNode — renderNode covers role/article, using+with+qualified+grounds, (alias) checking, bare qualified, level, rule args
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderNode checks the node variants: a bare general rule, a counter rule
// using a function, an except rule (article "an") with `with`+`qualified`, a
// general rule composing another case via `checking`, and counter rules carrying
// a `, level fail` / `, level review` clause, a {…} rule argument block, and
// the error of an unrenderable argument.
func TestRenderNode(t *testing.T) {
	q := 0.8
	cases := []struct {
		n    ast.Node
		want string
	}{
		{ast.Node{Name: "authenticate", Role: ast.GeneralRule},
			"`authenticate` is a general rule"},
		{ast.Node{Name: "block ip", Role: ast.CounterRule, Using: &ast.Ref{Alias: "policy", Name: "IsIPBlocked"}},
			"`block ip` is a counter rule using `policy`.`IsIPBlocked`"},
		{ast.Node{Name: "low temp", Role: ast.ExceptRule, Using: &ast.Ref{Alias: "s", Name: "low"}, With: []string{"a", "b"}, Qualified: &q},
			"`low temp` is an except rule using `s`.`low` with `a` and `b` qualified 0.8"},
		{ast.Node{Name: "renewal allowed", Role: ast.GeneralRule, Checking: &ast.Ref{Name: "can renew loan"}},
			"`renewal allowed` is a general rule checking `can renew loan`"},
		{ast.Node{Name: "overdrawn", Role: ast.CounterRule, Using: &ast.Ref{Alias: "policy", Name: "IsOverdrawn"}, Level: ast.LevelFail},
			"`overdrawn` is a counter rule using `policy`.`IsOverdrawn`, level fail"},
		{ast.Node{Name: "pending", Role: ast.CounterRule, Using: &ast.Ref{Alias: "policy", Name: "IsPending"}, Level: ast.LevelReview},
			"`pending` is a counter rule using `policy`.`IsPending`, level review"},
		{ast.Node{Name: "short", Role: ast.CounterRule, Qualified: &q, Level: ast.LevelFail},
			"`short` is a counter rule qualified 0.8, level fail"},
		{ast.Node{Name: "remote ok", Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "loan", Name: "can renew"}, Qualified: &q},
			"`remote ok` is a general rule checking `loan`.`can renew` qualified 0.8"},
		{ast.Node{Name: "src", Role: ast.CounterRule, Using: &ast.Ref{Alias: "chk", Name: "F"}, Grounds: []string{"body", "mx"}},
			"`src` is a counter rule using `chk`.`F` grounded on `body` and `mx`"},
		{ast.Node{Name: "pw ok", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "auth", Name: "VerifyPassword"}, Args: []ast.DoArg{{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}},
			"`pw ok` is a general rule using `auth`.`VerifyPassword` with {password: ctx[\"request\"][\"password\"]}"},
	}
	for _, tc := range cases {
		if got, err := renderNode(tc.n); err != nil || got != tc.want {
			t.Errorf("renderNode(%+v) = %q, %v, want %q", tc.n, got, err, tc.want)
		}
	}
	bad := ast.Node{Name: "x", Role: ast.GeneralRule, Using: &ast.Ref{Name: "F"}, Args: []ast.DoArg{{Name: "a", Kind: "bool"}}}
	if _, err := renderNode(bad); err == nil {
		t.Error("node with an unrenderable argument: expected error")
	}
}
