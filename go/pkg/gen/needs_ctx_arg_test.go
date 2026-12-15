//ff:func feature=tango type=codegen control=sequence
//ff:what TestNeedsCtxArg — false without nested ctx refs; true for a nested ctx ref in a provides or an internal do

//go:build ignore

package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNeedsCtxArg(t *testing.T) {
	plain := ast.Exec{Kind: ast.DoExec, Args: []ast.DoArg{{Name: "k", Kind: ast.CtxArg, Value: "k"}}}
	nested := ast.Exec{Kind: ast.DoExec, Args: []ast.DoArg{{Name: "o", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "k", Kind: ast.CtxArg, Value: "k"}}}}}
	if needsCtxArg(&ast.Document{Provides: []ast.Endpoint{{Execs: []ast.Exec{plain}}}, Internals: []ast.Internal{{Execs: []ast.Exec{plain}}}}) {
		t.Error("top-level ctx refs only: want false")
	}
	if !needsCtxArg(&ast.Document{Provides: []ast.Endpoint{{Execs: []ast.Exec{plain, nested}}}}) {
		t.Error("nested ctx ref in provides: want true")
	}
	if !needsCtxArg(&ast.Document{Internals: []ast.Internal{{Execs: []ast.Exec{nested}}}}) {
		t.Error("nested ctx ref in internal: want true")
	}
}
