//ff:type feature=tango type=model
//ff:what CompileOptions — predicate Resolver and file-definition loaders for CompileDocument
package eval

import "github.com/toulminhq/tango/go/pkg/materialize"

// CompileOptions supplies host predicate resolution and file-definition loaders.
type CompileOptions struct {
	Resolver Resolver
	Loaders  materialize.DefinitionLoaderRegistry
}
