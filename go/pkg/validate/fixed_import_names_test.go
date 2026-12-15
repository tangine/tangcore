//ff:func feature=tango type=validator control=sequence
//ff:what TestFixedImportNames — fixedImportNames adds time for every triggers
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestFixedImportNames checks the always-present names and the time gate.
func TestFixedImportNames(t *testing.T) {
	if got, want := fixedImportNames(&ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent}}}), []string{"tango", "toulmin"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plain = %v, want %v", got, want)
	}
	doc := &ast.Document{
		Internals: []ast.Internal{{Kind: ast.EveryTick}, {Kind: ast.OnEvent}},
		Rules:     []ast.InlineRule{{Name: "r"}},
	}
	want := []string{"tango", "time", "toulmin"}
	if got := fixedImportNames(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("gated = %v, want %v", got, want)
	}
}
