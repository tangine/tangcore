//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestPackageDeclEntries — definitions, cases, endpoints and internals in that order; no host rule, reserved or import entry
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestPackageDeclEntries(t *testing.T) {
	doc := &ast.Document{
		Subject:   "shop",
		Sees:      []ast.See{{Alias: "bank", Package: "x/bank", Line: 1}},
		Rules:     []ast.InlineRule{{Name: "big", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 2}},
		Defs:      []ast.Definition{{Name: "limit", Kind: ast.ConstDef, Line: 3}},
		Cases:     []ast.Case{{Name: "c", Line: 4}},
		Provides:  []ast.Endpoint{{Name: "pay", Line: 5}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Line: 6}},
	}
	var got []string
	for _, e := range packageDeclEntries(doc) {
		got = append(got, e.Ident)
	}
	want := []string{"limit", "newCGraph", "cGraph", "CheckingC", "Pay", "onShopStart0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
