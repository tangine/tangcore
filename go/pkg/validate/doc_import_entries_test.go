//ff:func feature=tango type=validator control=sequence
//ff:what TestDocImportEntries — the fixed import names, then each See alias's import name at its line
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDocImportEntries(t *testing.T) {
	doc := &ast.Document{Sees: []ast.See{{Alias: "error", Package: "x/error", Line: 3}}}
	want := []goIdentEntry{
		{"tango", `import "tango"`, ast.Span{Line: 0}},
		{"toulmin", `import "toulmin"`, ast.Span{Line: 0}},
		{"errorpkg", `See alias "error"`, ast.Span{Line: 3}},
	}
	if got := docImportEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
