//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what generateOptions — each document's gen options: the loaders and its TANGO-package imports from the registry
package translatego

import (
	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/gen"
	"github.com/toulminhq/tango/go/pkg/tangeul/registry"
)

// generateOptions returns, per document of docs, the gen.GenerateOptions
// GeneratePackage takes: opts.Loaders, and as Imports the Go import paths of
// the document's See aliases that name TANGO packages, as
// registry.TangoImports resolves them (translatego resolves no path itself). The
// error is the first document's whose references cannot be resolved.
func generateOptions(docs []*ast.Document, opts Options) ([]gen.GenerateOptions, error) {
	out := make([]gen.GenerateOptions, len(docs))
	for i, d := range docs {
		imports, err := registry.TangoImports(d)
		if err != nil {
			return nil, err
		}
		out[i] = gen.GenerateOptions{Loaders: opts.Loaders, Imports: imports}
	}
	return out, nil
}
