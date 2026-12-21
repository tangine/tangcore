//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDuplicateDocDiags — a document name declared again in the same package is TGV-031 at the later document
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDuplicateDocDiags(t *testing.T) {
	p := &tangdownPackage{Docs: []*packageDoc{
		{Path: "app/a.md", AST: &ast.Document{Subject: "order"}},
		{Path: "app/b.md", AST: &ast.Document{Subject: "pay"}},
		{Path: "app/c.md", AST: &ast.Document{Subject: "order"}},
	}}
	out := duplicateDocDiags(p)
	if len(out) != 1 || out[0].Code != diag.CodeDocumentDuplicate || out[0].Path != "app/c.md" {
		t.Fatalf("diags = %v", out)
	}
}
