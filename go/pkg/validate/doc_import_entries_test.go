//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDocImportEntries — the fixed import names, then each See alias's import name at its line
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocImportEntries(t *testing.T) {
	doc := &ast.Document{Sees: []ast.See{{Alias: "error", Package: "x/error", Line: 3}}}
	want := []goIdentEntry{
		{"tangdown", `import "tangdown"`, ast.Span{Line: 0}},
		{"tangine", `import "tangine"`, ast.Span{Line: 0}},
		{"errorpkg", `See alias "error"`, ast.Span{Line: 3}},
	}
	if got := docImportEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
