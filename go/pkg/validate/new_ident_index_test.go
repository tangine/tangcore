//ff:func feature=tango type=util control=sequence
//ff:what TestNewIdentIndex — first declaration wins, structs have no with identifier, cases indexed
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNewIdentIndex(t *testing.T) {
	doc := &ast.Document{
		Defs:  []ast.Definition{{Name: "k", Kind: ast.ConstDef}, {Name: "k", Kind: ast.StringListDef}, {Name: "s", Kind: ast.StructDef}},
		Rules: []ast.InlineRule{{Name: "r", Line: 1}, {Name: "r", Line: 2}},
		Cases: []ast.Case{{Name: "c"}},
	}
	idx := newIdentIndex(doc, nil)
	if idx.defArg["k"] != "k" || idx.rules["r"].Line != 1 || !idx.cases["c"] {
		t.Fatalf("idx = %+v", idx)
	}
	if _, ok := idx.defArg["s"]; ok {
		t.Fatal("struct must not have a with identifier")
	}
}
