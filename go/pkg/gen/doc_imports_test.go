//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestDocImports — tangine always; tangdown and time by flag; used See aliases last; no helper import
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocImports(t *testing.T) {
	paths := func(specs []importSpec) []string {
		out := make([]string, len(specs))
		for i, s := range specs {
			out[i] = s.Path
		}
		return out
	}
	if got := paths(docImports(&genContext{Doc: &ast.Document{}, Flags: genFlags{NeedsCaseHelper: true}})); !reflect.DeepEqual(got, []string{"github.com/tangine/tangine/go/pkg/tangine"}) {
		t.Errorf("helper flags only = %v", got)
	}
	doc := &ast.Document{
		Sees:     []ast.See{{Alias: "bank", Package: "shop/bank"}},
		Provides: []ast.Endpoint{{Name: "pay", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}}}}},
	}
	got := paths(docImports(&genContext{Doc: doc, Flags: genFlags{NeedsTangdown: true, NeedsTime: true}}))
	want := []string{"github.com/tangine/tangine/go/pkg/tangine", "github.com/tangine/tangcore/go/pkg/tangdown", "time", "shop/bank"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("all = %v, want %v", got, want)
	}
}
