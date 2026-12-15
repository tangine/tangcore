//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestApplyNodeSource — with/grounded mods after checking or the role; using / checking / neither source clauses and their error branches
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestApplyNodeSource(t *testing.T) {
	n := &ast.Node{}
	rest, err := applyNodeSource(n, "using `p`.`f` with `t` qualified 0.25 grounded on `g`, level fail", textAt{line: 1}, "t.md")
	if err != nil || n.Using == nil || n.Using.Alias != "p" || len(n.With) != 1 || n.Qualified == nil || *n.Qualified != 0.25 || len(n.Grounds) != 1 {
		t.Fatalf("using: got %+v err %v", n, err)
	}
	if rest != ", level fail" {
		t.Errorf("using rest = %q", rest)
	}
	n = &ast.Node{}
	rest, err = applyNodeSource(n, "checking `loan`.`can renew` qualified 0.5", textAt{line: 1}, "t.md")
	if err != nil || n.Checking == nil || n.Checking.Alias != "loan" || n.Checking.Name != "can renew" || rest != "qualified 0.5" {
		t.Fatalf("checking: got %+v rest %q err %v", n, rest, err)
	}
	n = &ast.Node{}
	rest, err = applyNodeSource(n, "checking `c` with `t` and {a: 1} grounded on `g` qualified 0.5", textAt{line: 1}, "t.md")
	if err != nil || n.Checking == nil || len(n.With) != 1 || len(n.Args) != 1 || len(n.Grounds) != 1 || rest != "qualified 0.5" {
		t.Fatalf("checking mods: got %+v rest %q err %v", n, rest, err)
	}
	for _, bad := range []string{"checking `c` with {", "grounded `g`"} {
		if _, err := applyNodeSource(&ast.Node{}, bad, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
	n = &ast.Node{}
	rest, err = applyNodeSource(n, "with `t` qualified 0.5", textAt{line: 1}, "t.md")
	if err != nil || rest != "qualified 0.5" || len(n.With) != 1 || n.Using != nil || n.Checking != nil {
		t.Fatalf("mods only: got %+v rest %q err %v", n, rest, err)
	}
	n = &ast.Node{}
	rest, err = applyNodeSource(n, "qualified 0.5", textAt{line: 1}, "t.md")
	if err != nil || rest != "qualified 0.5" || n.Using != nil || n.Checking != nil {
		t.Fatalf("neither: got %+v rest %q err %v", n, rest, err)
	}
	if _, err := applyNodeSource(&ast.Node{}, "using nope", textAt{line: 1}, "t.md"); err == nil {
		t.Error("using without a reference must fail")
	}
	if _, err := applyNodeSource(&ast.Node{}, "checking nope", textAt{line: 1}, "t.md"); err == nil {
		t.Error("checking without a case reference must fail")
	}
}
