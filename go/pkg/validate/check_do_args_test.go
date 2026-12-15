//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckDoArgs — duplicate/empty argument names, empty output name, empty ctx keys, a second-level key off a ctx reference, and arguments on undo/run are rejected, in a case, a provides or an internal body
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestCheckDoArgs checks that checkDoArgs accepts a do edge with distinct named
// arguments and an output, and reports each syntax-level violation with its
// path, line, and owner (the case, the provides endpoint of a provides-body
// do, or the internal trigger of an internal-body do).
func TestCheckDoArgs(t *testing.T) {
	f := &ast.Ref{Name: "F"}
	arg := func(n string) ast.DoArg { return ast.DoArg{Name: n, Kind: ast.CtxArg, Value: n} }
	doc := func(e ast.Exec) *ast.Document {
		e.Line = 9
		return &ast.Document{Path: "t.md", Cases: []ast.Case{{Name: "c", Execs: []ast.Exec{e}}}}
	}
	ok := ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{arg("a"), arg("b")}, Outputs: []ast.DoOutput{{Key: "k", Name: "total"}}}
	if errs := checkDoArgs(doc(ok)); len(errs) != 0 {
		t.Fatalf("valid do rejected: %v", errs)
	}

	bad := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{arg("a"), arg("a")}}, `duplicate do argument name "a"`},
		{ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{arg("")}}, "do argument has an empty name"},
		{ast.Exec{Kind: ast.DoExec, Func: f, Outputs: []ast.DoOutput{{Key: "k"}}}, "do output has an empty name"},
		{ast.Exec{Kind: ast.DoExec, Func: f, Outputs: []ast.DoOutput{{Name: "n"}}}, `do output "n" has an empty ctx key`},
		{ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1", Sub: "x"}}}, `do argument "a" has a second-level key but is not a ctx reference`},
		{ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg}}}, `do argument "a" has an empty ctx key`},
		{ast.Exec{Kind: ast.UndoExec, Func: f, Args: []ast.DoArg{arg("a")}}, "UndoExec edge carries arguments/output"},
		{ast.Exec{Kind: ast.RunExec, Case: "d", Outputs: []ast.DoOutput{{Key: "k", Name: "n"}}}, "RunExec edge carries arguments/output"},
	}
	for _, c := range bad {
		errs := checkDoArgs(doc(c.e))
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), `t.md:9: case "c": `+c.want) {
			t.Errorf("%+v: got %v, want %q", c.e, errs, c.want)
		}
	}

	ep := &ast.Document{Path: "t.md", Provides: []ast.Endpoint{{Name: "p", Execs: []ast.Exec{
		{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{arg("a"), arg("a")}, Line: 12},
	}}}, Internals: []ast.Internal{{Line: 13, Execs: []ast.Exec{
		{Kind: ast.DoExec, Func: f, Outputs: []ast.DoOutput{{Key: "k"}}, Line: 14},
	}}}}
	errs := checkDoArgs(ep)
	if len(errs) != 2 || errs[0].Error() != `t.md:12: provides "p": duplicate do argument name "a"` ||
		errs[1].Error() != `t.md:14: internal line 13: do output has an empty name` {
		t.Errorf("provides/internal do: got %v, want the provides- and internal-prefixed errors", errs)
	}
}
