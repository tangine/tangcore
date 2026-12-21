//ff:type feature=tangdown type=model
//ff:what GenerateOptions — file-definition loaders and the resolved TANGDOWN-package imports used at generation time
package gen

import "github.com/tangine/tangcore/go/pkg/materialize"

// GenerateOptions supplies what generation needs from outside the document:
// Loaders resolves file definitions; Imports maps every See alias that names
// a TANGDOWN package to the Go import path of that package's generated code, as
// registry.TangdownImports resolves it (the registry alone decides a See path's
// kind and resolves TANGDOWN package paths). A See alias not in Imports is a Go
// package, imported by the Go import path its logical path resolves to
// (resolveSeePath: tangdown/…, tangstd/…, else under the document's module).
type GenerateOptions struct {
	Loaders materialize.DefinitionLoaderRegistry
	Imports map[string]string
}
