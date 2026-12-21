//ff:type feature=tangdown type=model
//ff:what CompileOptions — predicate Resolver and file-definition loaders for CompileDocument
package eval

import "github.com/tangine/tangcore/go/pkg/materialize"

// CompileOptions supplies host predicate resolution and file-definition loaders.
type CompileOptions struct {
	Resolver Resolver
	Loaders  materialize.DefinitionLoaderRegistry
}
