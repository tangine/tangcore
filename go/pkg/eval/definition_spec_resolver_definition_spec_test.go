//ff:func feature=tangdown type=engine control=sequence
//ff:what DefinitionSpec — test DefinitionResolver returning a derivedSpec named after the definition
package eval

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func (definitionSpecResolver) DefinitionSpec(def ast.Definition) (tangine.Spec, error) {
	return &derivedSpec{name: def.Name}, nil
}
