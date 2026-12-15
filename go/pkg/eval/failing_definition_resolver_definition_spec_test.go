//ff:func feature=tango type=engine control=sequence
//ff:what DefinitionSpec — failingDefinitionResolver returns its error, or a nil Spec when err is nil
package eval

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func (f failingDefinitionResolver) DefinitionSpec(ast.Definition) (toulmin.Spec, error) {
	return nil, f.err
}
