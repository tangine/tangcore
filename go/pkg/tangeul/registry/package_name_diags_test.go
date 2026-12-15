//ff:func feature=tango type=validator control=sequence
//ff:what TestPackageNameDiags — a second package name is TGV-029, a name other than the directory's is TGL-005, no documents nothing
package registry

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestPackageNameDiags(t *testing.T) {
	if out := packageNameDiags(&tangoPackage{Abs: "/x/app"}); out != nil {
		t.Fatalf("no documents: %v", out)
	}
	p := &tangoPackage{Abs: "/x/app", Docs: []*packageDoc{
		{Path: "app/a.md", AST: &ast.Document{Package: "app"}},
		{Path: "app/b.md", AST: &ast.Document{Package: "other"}},
	}}
	out := packageNameDiags(p)
	if len(out) != 2 || out[0].Code != diag.CodePackageMismatch || out[1].Code != diag.CodePackageDirName || out[1].Path != "app/b.md" {
		t.Fatalf("diags = %v", out)
	}
}
