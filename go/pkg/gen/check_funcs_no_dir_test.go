//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckFuncsNoDir — a document without a path, or at a path whose directory does not exist, is not checked
package gen

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

// TestCheckFuncsNoDir calls CheckFuncs on a document whose aliased call
// would fail if checked, once without a path and once at a missing directory.
func TestCheckFuncsNoDir(t *testing.T) {
	doc := &ast.Document{
		Sees:     []ast.See{{Alias: "m", Package: "example.com/missing"}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "m", Name: "X"}}}}},
	}
	if err := CheckFuncs(doc); err != nil {
		t.Errorf("no path: %v, want nil", err)
	}
	doc.Path = filepath.Join(t.TempDir(), "none", "a.md")
	if err := CheckFuncs(doc); err != nil {
		t.Errorf("missing directory: %v, want nil", err)
	}
}
