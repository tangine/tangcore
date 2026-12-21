//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestImportNamesExport — import names follow the same gates as docImports, a keyword alias under its pkg-suffixed name
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestImportNamesExport(t *testing.T) {
	if got := ImportNames(&ast.Document{}); !reflect.DeepEqual(got, []string{"tangine"}) {
		t.Fatalf("empty: %v", got)
	}
	doc := &ast.Document{
		Sees:      []ast.See{{Alias: "arm", Package: "x/arm"}, {Alias: "other", Package: "x/o"}},
		Cases:     []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a", Using: &ast.Ref{Alias: "arm", Name: "f"}, Checking: nil}}}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "1s", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Log"}, Node: "c", Once: true}}}},
	}
	want := []string{"arm", "errorpkg", "tangdown", "tangine", "time"}
	if got := ImportNames(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	doc.Cases[0].Nodes = append(doc.Cases[0].Nodes, ast.Node{Name: "b", Checking: &ast.Ref{Alias: "other", Name: "x"}})
	if got := ImportNames(doc); len(got) != 6 {
		t.Fatalf("checking alias: %v", got)
	}
}
