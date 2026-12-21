//ff:type feature=tangdown type=model
//ff:what Options — what Translate needs from outside the documents: the file-definition loaders
package translatego

import "github.com/tangine/tangcore/go/pkg/materialize"

// Options tunes Translate. The zero value is valid.
type Options struct {
	// Loaders resolves file-backed definitions at generation time
	// (gen.GenerateOptions.Loaders); nil loads none.
	Loaders materialize.DefinitionLoaderRegistry
}
