//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseTarget — an unqualified case in the package, a qualified one in the aliased TANGDOWN package, not found otherwise
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseTarget(t *testing.T) {
	o := &packageDoc{Path: "adm/o.md", AST: &ast.Document{Cases: []ast.Case{{Name: "y"}}}}
	other := &tangdownPackage{Dir: "adm", Docs: []*packageDoc{o}}
	b := &packageDoc{Path: "p/b.md", AST: &ast.Document{Cases: []ast.Case{{Name: "x"}}}}
	a := &packageDoc{Path: "p/a.md", AST: &ast.Document{}, Tangdown: map[string]*tangdownPackage{"adm": other}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{a, b}}
	if tp, d, ok := caseTarget(p, a, "", "x"); !ok || tp != p || d != b {
		t.Errorf("same package: %v %v %v", tp, d, ok)
	}
	if tp, d, ok := caseTarget(p, a, "adm", "y"); !ok || tp != other || d != o {
		t.Errorf("aliased: %v %v %v", tp, d, ok)
	}
	if _, _, ok := caseTarget(p, a, "nope", "y"); ok {
		t.Error("an alias naming no TANGDOWN package must not resolve")
	}
	if _, _, ok := caseTarget(p, a, "", "none"); ok {
		t.Error("an undeclared case must not resolve")
	}
}
