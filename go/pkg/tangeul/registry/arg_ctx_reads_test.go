//ff:func feature=tangdown type=util control=sequence
//ff:what TestArgCtxReads — context references at the top level and inside objects and arrays, constants skipped
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgCtxReads(t *testing.T) {
	args := []ast.DoArg{
		{Name: "a", Kind: ast.CtxArg, Value: "x", Sub: "id", ValueSpan: ast.Span{Line: 3, Col: 7}},
		{Name: "b", Kind: ast.StringArg, Value: "x"},
		{Name: "c", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "d", Kind: ast.CtxArg, Value: "y"}}},
		{Name: "e", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "z"}}},
	}
	got := argCtxReads(args, "via")
	if len(got) != 3 || got[0].Key != "x" || got[0].At.Col != 7 || got[1].Key != "y" || got[2].Key != "z" || got[2].Via != "via" {
		t.Fatalf("argCtxReads = %+v", got)
	}
	if got := argCtxReads(nil, "via"); got != nil {
		t.Fatalf("no arguments: %+v", got)
	}
}
