//ff:func feature=tangdown type=util control=sequence
//ff:what TestRuleDecl — the first rule declaration with the name across the package's documents, nil when none
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRuleDecl(t *testing.T) {
	a := &packageDoc{Path: "a.md", AST: &ast.Document{Rules: []ast.InlineRule{{Name: "r", Line: 1}}}}
	b := &packageDoc{Path: "b.md", AST: &ast.Document{Rules: []ast.InlineRule{{Name: "s", Line: 2}, {Name: "r", Line: 3}}}}
	p := &tangdownPackage{Docs: []*packageDoc{a, b}}
	if got := ruleDecl(p, "s"); got == nil || got.Line != 2 {
		t.Fatalf("ruleDecl(s) = %v", got)
	}
	if got := ruleDecl(p, "r"); got == nil || got.Line != 1 {
		t.Fatalf("ruleDecl(r) = %v, want the first document's", got)
	}
	if got := ruleDecl(p, "none"); got != nil {
		t.Fatalf("ruleDecl(none) = %v", got)
	}
}
