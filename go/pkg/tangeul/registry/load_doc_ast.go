//ff:func feature=tango type=util control=sequence
//ff:what loadDocAST — load a .geul file's AST via tangeul.Load
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
)

// loadDocAST reads the .geul file at path (extension check, tiling gate
// via tangeul.Load) and returns its AST. It is the production loader that
// Load injects into loadRegistry; tests inject a fake in its place.
func loadDocAST(path string) (*ast.Document, error) {
	d, err := tangeul.Load(path)
	if err != nil {
		return nil, err
	}
	return d.AST, nil
}
