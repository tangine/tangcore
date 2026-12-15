//ff:func feature=tango type=engine control=sequence
//ff:what DefinitionSpec — test DefinitionResolver returning a derivedSpec named after the definition
package eval

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func (definitionSpecResolver) DefinitionSpec(def ast.Definition) (toulmin.Spec, error) {
	return &derivedSpec{name: def.Name}, nil
}
