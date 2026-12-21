//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestInternalFuncNameExport — tick runner name for every, handler name for on, both carrying the document name
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestInternalFuncNameExport(t *testing.T) {
	if got := InternalFuncName("shop", ast.Internal{Kind: ast.EveryTick, Execs: []ast.Exec{{Kind: ast.DoExec, Node: "c"}}}, 1); got != "tickShopC1" {
		t.Fatalf("every: %q", got)
	}
	if got := InternalFuncName("shop", ast.Internal{Kind: ast.OnEvent, Event: "start"}, 0); got != "onShopStart0" {
		t.Fatalf("on: %q", got)
	}
}
