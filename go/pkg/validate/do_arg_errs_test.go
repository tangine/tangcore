//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDoArgErrs — each argument/output violation of one execution statement, prefixed by its owner
package validate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDoArgErrs checks doArgErrs directly: a clean do statement yields nothing,
// and each violation (arguments on a non-do, empty output name, empty output
// key, empty argument name, empty ctx key, second-level key off a ctx
// reference, nesting too deep, repeated output path, overlapping output paths, repeated name) yields one error carrying the owner prefix.
func TestDoArgErrs(t *testing.T) {
	ref := &ast.Ref{Name: "f"}
	cases := []struct {
		name string
		e    ast.Exec
		want []string
	}{
		{"clean", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "k", Sub: "s"}, {Name: "b", Kind: ast.StringArg, Value: "v"}}, Outputs: []ast.DoOutput{{Key: "k", Name: "o"}, {Key: "m", Sub: "s", Name: "p"}, {Key: "m", Sub: "t", Name: "q"}}}, nil},
		{"args on undo", ast.Exec{Kind: ast.UndoExec, Func: ref, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}}, []string{`provides "p": UndoExec edge carries arguments/output`}},
		{"output on run", ast.Exec{Kind: ast.RunExec, Outputs: []ast.DoOutput{{Key: "k", Name: "o"}}}, []string{`provides "p": RunExec edge carries arguments/output`}},
		{"empty output name", ast.Exec{Kind: ast.DoExec, Func: ref, Outputs: []ast.DoOutput{{Key: "k"}}}, []string{`provides "p": do output has an empty name`}},
		{"empty output key", ast.Exec{Kind: ast.DoExec, Func: ref, Outputs: []ast.DoOutput{{Name: "o"}}}, []string{`provides "p": do output "o" has an empty ctx key`}},
		{"empty arg name", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Kind: ast.StringArg, Value: "v"}}}, []string{`provides "p": do argument has an empty name`}},
		{"empty ctx key", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg}}}, []string{`provides "p": do argument "a" has an empty ctx key`}},
		{"sub off ctx", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Name: "a", Kind: ast.StringArg, Value: "v", Sub: "s"}}}, []string{`provides "p": do argument "a" has a second-level key but is not a ctx reference`}},
		{"nested too deep", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Name: "c", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "d", Kind: ast.ArrayArg}}}}}, []string{`provides "p": do argument "c.d" nests an array too deeply`}},
		{"duplicate output path", ast.Exec{Kind: ast.DoExec, Func: ref, Outputs: []ast.DoOutput{{Key: "k", Name: "o"}, {Key: "k", Name: "q"}}}, []string{`provides "p": do outputs write ctx["k"] twice`}},
		{"overlapping output paths", ast.Exec{Kind: ast.DoExec, Func: ref, Outputs: []ast.DoOutput{{Key: "k", Name: "o"}, {Key: "k", Sub: "s", Name: "p"}, {Key: "m", Sub: "s", Name: "q"}, {Key: "m", Name: "r"}, {Key: "", Name: "e"}}}, []string{`provides "p": do output "e" has an empty ctx key`, `provides "p": do outputs write ctx["k"] and ctx["k"]["s"], which overlap`, `provides "p": do outputs write ctx["m"] and ctx["m"]["s"], which overlap`}},
		{"duplicate", ast.Exec{Kind: ast.DoExec, Func: ref, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}, {Name: "a", Kind: ast.NumberArg, Value: "2"}}}, []string{`provides "p": duplicate do argument name "a"`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := doArgErrs("d.md", `provides "p"`, c.e)
			got := fmt.Sprint(errs)
			if len(errs) != len(c.want) || (len(c.want) == 1 && !strings.Contains(got, c.want[0])) {
				t.Fatalf("got %s, want %q", got, c.want)
			}
		})
	}
}
