//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDuplicateNameDiags — a name of one kind (case, definition, rule, endpoint) declared by two documents is TGV-030; a repeat inside one document or another kind is not
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDuplicateNameDiags(t *testing.T) {
	p := &tangdownPackage{Docs: []*packageDoc{
		{Path: "app/a.md", AST: &ast.Document{Cases: []ast.Case{{Name: "x", Line: 3}, {Name: "x", Line: 4}}}},
		{Path: "app/b.md", AST: &ast.Document{
			Defs:  []ast.Definition{{Name: "x", Line: 2}},
			Cases: []ast.Case{{Name: "x", Line: 7}},
		}},
		{Path: "app/c.md", AST: &ast.Document{Provides: []ast.Endpoint{{Name: "pay", Line: 5}}}},
		{Path: "app/d.md", AST: &ast.Document{Provides: []ast.Endpoint{{Name: "pay", Line: 8}}}},
	}}
	out := duplicateNameDiags(p)
	if len(out) != 2 || out[0].Code != diag.CodePackageDuplicate || out[0].Path != "app/b.md" || out[0].Pos.Line != 7 ||
		out[1].Code != diag.CodePackageDuplicate || out[1].Path != "app/d.md" || out[1].Pos.Line != 8 ||
		out[1].Message != `endpoint "pay" is also declared by app/c.md of the same package` {
		t.Fatalf("diags = %v", out)
	}
}
