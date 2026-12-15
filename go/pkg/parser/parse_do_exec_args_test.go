//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoExecArgs — do edges with once/with/into, and the misplaced-clause and malformed-clause errors
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoExecArgs checks the EN do edge's with/into clauses (nested
// object/array arguments, several outputs) after the optional once, with and without a certainty clause, and rejects a leading
// once, once after with/into, into before with, the retired from clause, the KO
// spelling 맥락[...], a quoted output key without {…}, the removed
// `into ctx["k"] as name` form, an empty with block, a malformed array, and a three-level ctx path for an argument or the output; a
// two-level path is accepted for both.
func TestParseDoExecArgs(t *testing.T) {
	sum := &ast.Ref{Alias: "math", Name: "Sum"}
	args := []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "key", Kind: ast.StringArg, Value: "money"}}
	ok := []struct {
		in   string
		want ast.Exec
	}{
		{"`math`.`Sum` with {list: ctx[\"list\"], key: \"money\"} into {total: ctx[\"total\"]} when `X`",
			ast.Exec{Func: sum, Args: args, Outputs: []ast.DoOutput{{Key: "total", Name: "total"}}}},
		{"`math`.`Sum` once with {list:ctx[\"list\"],key:\"money\"} when `X` if at least 75% certain",
			ast.Exec{Func: sum, Once: true, Args: args, Certainty: &ast.Certainty{Op: "at least", Percent: 75}}},
		{"`math`.`Sum` into {now: ctx[\"now\"], at: ctx[\"clock\"][\"at\"]} when `X`", ast.Exec{Func: sum, Outputs: []ast.DoOutput{{Key: "now", Name: "now"}, {Key: "clock", Sub: "at", Name: "at"}}}},
		{"`math`.`Sum` with {id: ctx[\"user\"][\"id\"]} into {token: ctx[\"user\"][\"token\"]} when `X`",
			ast.Exec{Func: sum, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}, Outputs: []ast.DoOutput{{Key: "user", Sub: "token", Name: "token"}}}},
		{"`auth`.`IssueToken` with {claims: {id: ctx[\"user\"][\"id\"], roles: [\"admin\", 2, {a: ctx[\"x\"]}, []], meta: {}}} when `X`",
			ast.Exec{Func: &ast.Ref{Alias: "auth", Name: "IssueToken"}, Args: []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{
				{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"},
				{Name: "roles", Kind: ast.ArrayArg, Items: []ast.DoArg{
					{Kind: ast.StringArg, Value: "admin"}, {Kind: ast.NumberArg, Value: "2"},
					{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "x"}}}, {Kind: ast.ArrayArg}}},
				{Name: "meta", Kind: ast.ObjectArg}}}}}},
	}
	for _, c := range ok {
		got, matched, err := parseDoExec(c.in, textAt{line: 3}, "t.md")
		if !matched || err != nil {
			t.Errorf("%q: matched=%v err=%v", c.in, matched, err)
			continue
		}
		c.want.Kind, c.want.Node, c.want.Line = ast.DoExec, "X", 3
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.in, got, c.want)
		}
	}
	for _, in := range []string{
		"once `F` when `X`",
		"`F` with {a: 1} once when `X`",
		"`F` into {k: ctx[\"k\"]} with {a: 1} when `X`",
		"`F` from \"a\" when `X`",
		"`F` with {a: 맥락[\"a\"]} when `X`",
		"`F` into \"k\" when `X`",
		"`F` into {a: ctx[\"a\"][\"b\"][\"c\"]} when `X`",
		"`F` with {a: ctx[\"a\"][\"b\"][\"c\"]} when `X`",
		"`F` into ctx[\"k\"] as k when `X`",
		"`F` with {} when `X`",
		"`F` with {a: [1 2]} when `X`",
		"`F` with {a: 1} into when `X`",
	} {
		if _, matched, err := parseDoExec(in, textAt{line: 1}, "t.md"); !matched || err == nil {
			t.Errorf("%q: expected matched error, got matched=%v err=%v", in, matched, err)
		}
	}
}
