//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckGoIdents — gathers subject, nameless, package, case-local and struct-field identifier errors
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckGoIdents(t *testing.T) {
	doc := &ast.Document{
		Package: "type", Subject: "type",
		Rules: []ast.InlineRule{{Name: "中"}, {Name: "x"}, {Name: "X"}},
		Defs:  []ast.Definition{{Name: "s", Kind: ast.StructDef, Fields: []ast.Field{{Name: "a"}, {Name: "A"}}}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "g"}}}},
	}
	if errs := checkGoIdents(doc, nil); len(errs) != 4 {
		t.Fatalf("want 4 errors (subject, nameless, node, field), got %v", errs)
	}
	if errs := checkGoIdents(&ast.Document{Package: "p", Subject: "ok"}, nil); len(errs) != 0 {
		t.Fatalf("clean: %v", errs)
	}
}
