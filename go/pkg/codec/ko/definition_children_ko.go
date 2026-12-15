//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what definitionChildrenKo — check a definition's nesting: struct needs fields without children, others none
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// definitionChildrenKo checks the nested items of a parsed definition: a struct
// (다음을 뜻한다) needs at least one field (field_decl+) and each field takes no
// nested items; every other definition kind takes no nested items at all.
func definitionChildrenKo(def ast.Definition, it scan.Item, path string) []error {
	if def.Kind != ast.StructDef {
		return []error{noChildrenKo(it, path)}
	}
	errs := []error{needChildrenKo(it, "expected a value or nested '`필드` 를 가진다, 타입 T' items before '뜻한다'", path)}
	for _, ch := range it.Children {
		if !ch.Struck {
			errs = append(errs, noChildrenKo(ch, path))
		}
	}
	return errs
}
