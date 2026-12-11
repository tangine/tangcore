//ff:type feature=cli type=model
//ff:what cliLoaderRegistry — the CLI's DefinitionLoaderRegistry: loader type name to built-in loader
package tangocli

import "github.com/toulminhq/tango/go/pkg/materialize"

// cliLoaderRegistry is the materialize.DefinitionLoaderRegistry the CLI hands
// to gen: a fixed map from a `reads` loader type name to its built-in loader.
type cliLoaderRegistry map[string]materialize.DefinitionLoader
