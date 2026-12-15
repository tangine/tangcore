//ff:func feature=tango type=codegen control=sequence
//ff:what refSelector — renders a Ref as a Go selector (alias-qualified names exported via hostSelector)
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// refSelector renders a Ref as a Go selector: an aliased reference becomes
// hostSelector's "alias.Name" with the first letter exported (arm.PlaceCup
// for the source arm.placeCup pair — a See alias is another Go package), a
// local reference passes through as "Name" unchanged. Ref identifiers are
// never camelCased — they must match an existing Go identifier (a
// See-imported function, or a hand-written or generated local one).
func refSelector(ref *ast.Ref) string {
	if ref == nil {
		return ""
	}
	if ref.Alias != "" {
		return hostSelector(ref.Alias, ref.Name)
	}
	return ref.Name
}
