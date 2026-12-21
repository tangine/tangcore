//ff:func feature=tangdown type=engine control=selection
//ff:what materializeDefinition — turn one string-list or file Definition into a list Spec (other kinds skipped)
package materialize

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// materializeDefinition returns the StringListSpec for a StringListDef (inline
// values) or a FileSpecDef (loaded through registry). The bool is false for any
// other Kind, which Lists leaves out of its result.
func materializeDefinition(doc *ast.Document, def ast.Definition, registry DefinitionLoaderRegistry) (tangine.StringListSpec, bool, error) {
	switch def.Kind {
	case ast.StringListDef:
		return tangine.NewStringListSpec(def.Name, def.Strings), true, nil
	case ast.FileSpecDef:
		spec, err := loadFileDefinition(doc, def, registry)
		return spec, err == nil, err
	default:
		return tangine.StringListSpec{}, false, nil
	}
}
