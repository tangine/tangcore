//ff:func feature=tangdown type=engine control=sequence
//ff:what DefinitionSpec — failingDefinitionResolver returns its error, or a nil Spec when err is nil
package eval

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func (f failingDefinitionResolver) DefinitionSpec(ast.Definition) (tangine.Spec, error) {
	return nil, f.err
}
