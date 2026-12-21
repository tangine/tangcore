//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRenderExec — renderExec covers do once/with/into/certainty/unless/unconditional, undo, and run edges, and the argument/output errors
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderExec checks the do (plain, once, once+certainty, with/into incl. nested
// arguments and several outputs, unless,
// unconditional), undo, and run forms, and that an unnamed output, an
// unrenderable output key or argument, arguments on an undo edge, a certainty gate
// on an unless do, and an unless without a condition case are errors.
func TestRenderExec(t *testing.T) {
	fn := &ast.Ref{Alias: "arm", Name: "placeCup"}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n"}, "do `arm`.`placeCup` when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Once: true}, "do `arm`.`placeCup` once when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
			"do `arm`.`placeCup` once when `n` if at least 75% certain"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "math", Name: "Sum"}, Node: "X", Once: true,
			Args:    []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "key", Kind: ast.StringArg, Value: "money"}, {Name: "n", Kind: ast.NumberArg, Value: "3"}},
			Outputs: []ast.DoOutput{{Key: "total", Name: "total"}}},
			"do `math`.`Sum` once with {list: ctx[\"list\"], key: \"money\", n: 3} into {total: ctx[\"total\"]} when `X`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "a"}}, Certainty: &ast.Certainty{Op: "above", Percent: 60}},
			"do `arm`.`placeCup` with {a: ctx[\"a\"]} when `n` if above 60% certain"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}},
			Outputs: []ast.DoOutput{{Key: "user", Sub: "token", Name: "token"}, {Key: "user", Sub: "hash", Name: "hash"}}},
			"do `arm`.`placeCup` with {id: ctx[\"user\"][\"id\"]} into {token: ctx[\"user\"][\"token\"], hash: ctx[\"user\"][\"hash\"]} when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Outputs: []ast.DoOutput{{Key: "now", Name: "지금"}}},
			"do `arm`.`placeCup` into {지금: ctx[\"now\"]} when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Args: []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{
			{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}, {Name: "roles", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "a"}}}}}}},
			"do `arm`.`placeCup` with {claims: {id: ctx[\"user\"][\"id\"], roles: [\"a\"]}}"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "can go", Unless: true}, "do `arm`.`placeCup` unless `can go`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "can go", Unless: true, Once: true,
			Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "a"}}},
			"do `arm`.`placeCup` once with {a: ctx[\"a\"]} unless `can go`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn}, "do `arm`.`placeCup`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Once: true, Outputs: []ast.DoOutput{{Key: "cup", Name: "cup"}}},
			"do `arm`.`placeCup` once into {cup: ctx[\"cup\"]}"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "bank", Name: "refund"}, Node: "ok"},
			"undo `bank`.`refund` when `ok`"},
		{ast.Exec{Kind: ast.RunExec, Case: "can deposit", Node: "ok"},
			"run `can deposit` when `ok`"},
	}
	for _, tc := range cases {
		got, err := renderExec(tc.e)
		if err != nil {
			t.Errorf("renderExec(%+v): %v", tc.e, err)
			continue
		}
		if got != tc.want {
			t.Errorf("renderExec = %q, want %q", got, tc.want)
		}
	}

	if _, err := renderExec(ast.Exec{Kind: ast.ExecKind(99), Node: "n"}); err == nil {
		t.Error("renderExec accepted an unknown ExecKind")
	}
	for _, e := range []ast.Exec{
		{Kind: ast.DoExec, Func: fn, Node: "n", Outputs: []ast.DoOutput{{Key: "total"}}},
		{Kind: ast.DoExec, Func: fn, Node: "n", Outputs: []ast.DoOutput{{Key: "a\"b", Name: "n"}}},
		{Kind: ast.DoExec, Func: fn, Node: "n", Outputs: []ast.DoOutput{{Name: "n"}}},
		{Kind: ast.DoExec, Func: fn, Node: "n", Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "x"}}},
		{Kind: ast.UndoExec, Func: fn, Node: "n", Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}},
		{Kind: ast.RunExec, Case: "c", Node: "n", Outputs: []ast.DoOutput{{Key: "k", Name: "n"}}},
		{Kind: ast.DoExec, Func: fn, Node: "n", Unless: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
		{Kind: ast.DoExec, Func: fn, Unless: true},
	} {
		if _, err := renderExec(e); err == nil {
			t.Errorf("renderExec(%+v): expected error", e)
		}
	}
}
