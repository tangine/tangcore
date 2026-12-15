//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDefinitionChildrenKo — scalar takes no children; struct needs fields, each a leaf
package ko

import (
	"slices"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestDefinitionChildrenKo(t *testing.T) {
	leaf := scan.Item{Text: "`f` 를 가진다, 타입 Text", No: 2}
	nested := scan.Item{Text: "`g` 를 가진다, 타입 Text", No: 3, Children: []scan.Item{{Text: "x", No: 4}}}
	cases := []struct {
		name string
		def  ast.Definition
		it   scan.Item
		bad  int
	}{
		{"scalar leaf", ast.Definition{Kind: ast.ConstDef}, scan.Item{No: 1}, 0},
		{"scalar with child", ast.Definition{Kind: ast.ConstDef}, scan.Item{No: 1, Children: []scan.Item{leaf}}, 1},
		{"struct ok", ast.Definition{Kind: ast.StructDef}, scan.Item{No: 1, Children: []scan.Item{leaf, {Text: "x", No: 5, Struck: true, Children: []scan.Item{leaf}}}}, 0},
		{"struct empty", ast.Definition{Kind: ast.StructDef}, scan.Item{No: 1}, 1},
		{"struct nested field", ast.Definition{Kind: ast.StructDef}, scan.Item{No: 1, Children: []scan.Item{nested}}, 1},
	}
	for _, c := range cases {
		n := len(slices.DeleteFunc(definitionChildrenKo(c.def, c.it, "t.md"), func(e error) bool { return e == nil }))
		if n != c.bad {
			t.Errorf("%s: %d errors, want %d", c.name, n, c.bad)
		}
	}
}
