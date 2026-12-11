//ff:func feature=cli type=command control=sequence
//ff:what TestFuncsErrs — funcsErrs skips documents when a diagnostic is an error, and otherwise collects each document's gen.CheckFuncs error
package tangocli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
	"github.com/toulminhq/tango/go/pkg/tangeul/registry"
)

// TestFuncsErrs reads, in a throwaway module, a document calling a package
// without Funcs and a document calling nothing. With an error diagnostic
// nothing is checked; without one the first document gives its no-Funcs
// error and the second none.
func TestFuncsErrs(t *testing.T) {
	dir := t.TempDir()
	writeCheckFile(t, filepath.Join(dir, "go.mod"), "module example.com/clifx\n\ngo 1.22\n")
	writeCheckFile(t, filepath.Join(dir, "nofuncs", "nofuncs.go"), "package nofuncs\n")
	writeCheckFile(t, filepath.Join(dir, "policy.md"), "# clifx\n\n## tango:Subject\n- this document is `clifx` of `p`\n\n## tango:See\n- see `ext` from `example.com/clifx/nofuncs`\n\n"+
		"## tango:Cases\n- in case of `can pass`\n  1. `passes` is a general rule using `ext`.`Check`\n")
	writeCheckFile(t, filepath.Join(dir, "plain.md"), "# plain\n\n## tango:Subject\n- this document is `plain` of `p`\n\n## tango:Cases\n- in case of `ok`\n  1. `fine` is a general rule\n")
	calling, diags := registry.ReadDocument(filepath.Join(dir, "policy.md"))
	if calling == nil {
		t.Fatalf("policy.md: %v", diags)
	}
	plain, diags := registry.ReadDocument(filepath.Join(dir, "plain.md"))
	if plain == nil {
		t.Fatalf("plain.md: %v", diags)
	}
	docs := []*ast.Document{calling, plain}

	failed := diag.List{diag.Errorf(diag.CodeCycle, "x.md", 1, "boom")}
	if errs := funcsErrs(failed, docs); errs != nil {
		t.Errorf("with an error diagnostic: %v, want nil", errs)
	}
	warned := diag.List{diag.Warnf(diag.CodePackageDirName, "x.md", 0, "warn")}
	errs := funcsErrs(warned, docs)
	if len(errs) != 1 || errs[0].Code != diag.CodeFuncsMissing || !strings.Contains(errs[0].Error(), "has no Funcs") {
		t.Errorf("errs = %v, want the one no-Funcs error", errs)
	}
}
