//ff:func feature=tango type=util control=selection
//ff:what refNamedItems — the alias and name of an optional Ref as namedItems
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// refNamedItems returns the name (and, when present, the alias) of r as
// namedItems of the given kind; nil r yields nothing.
func refNamedItems(kind string, r *ast.Ref, stmt ast.Span) []namedItem {
	switch {
	case r == nil:
		return nil
	case r.Alias != "":
		return []namedItem{{kind + " alias", r.Alias, orStmt(r.Span, stmt)}, {kind, r.Name, orStmt(r.Span, stmt)}}
	default:
		return []namedItem{{kind, r.Name, orStmt(r.Span, stmt)}}
	}
}
