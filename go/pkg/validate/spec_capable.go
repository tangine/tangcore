//ff:func feature=tango type=validator control=sequence
//ff:what specCapable — whether a definition materializes to a Spec (termSpecGraph finds no violation)
package validate

import "github.com/toulminhq/tango/go/pkg/ast"

// specCapable reports whether d materializes to a Spec: string-list and file
// definitions always do; a const does only when it names a Spec constructor.
// The judgment is termSpecGraph's.
func specCapable(d ast.Definition) bool {
	return !violates(termSpecGraph(), d)
}
