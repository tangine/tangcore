//ff:func feature=tango type=validator control=sequence
//ff:what TestSeeImportEntries — seeImportEntries maps each See alias to its import name, owner and line
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestSeeImportEntries checks a plain alias and a predeclared one (renamed with pkg).
func TestSeeImportEntries(t *testing.T) {
	doc := &ast.Document{Sees: []ast.See{{Alias: "bank", Line: 3}, {Alias: "error", Line: 4}}}
	want := []goIdentEntry{
		{Ident: "bank", Owner: `See alias "bank"`, At: ast.Span{Line: 3}},
		{Ident: "errorpkg", Owner: `See alias "error"`, At: ast.Span{Line: 4}},
	}
	if got := seeImportEntries(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("seeImportEntries = %+v, want %+v", got, want)
	}
	if got := seeImportEntries(&ast.Document{}); len(got) != 0 {
		t.Errorf("empty = %+v", got)
	}
}
