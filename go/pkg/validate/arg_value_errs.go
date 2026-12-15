//ff:func feature=tango type=validator control=selection pattern=recursive
//ff:what argValueErrs — the violations of one argument value (empty ctx key, stray second-level key, nesting depth)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// argValueErrs checks the value of the entry a written at entry path p, at
// depth inside a container of kind parent: a ctx reference needs a key; only a
// ctx reference takes a second-level key; an object or array must be allowed
// at its depth (argNestingAllowed), and then its own entries are checked. A
// violation points at the value (a.ValueSpan) when the parser located it.
func argValueErrs(s argSite, p string, parent ast.DoArgKind, depth int, a ast.DoArg) []error {
	switch {
	case a.Kind == ast.CtxArg && a.Value == "":
		return []error{errAt(s.Path, orStmt(a.ValueSpan, s.At), diag.CodeArgument, "%s: %s %q has an empty ctx key", s.Owner, s.What, p)}
	case a.Kind != ast.CtxArg && a.Sub != "":
		return []error{errAt(s.Path, orStmt(a.ValueSpan, s.At), diag.CodeArgument, "%s: %s %q has a second-level key but is not a ctx reference", s.Owner, s.What, p)}
	case a.Kind != ast.ObjectArg && a.Kind != ast.ArrayArg:
		return nil
	case !argNestingAllowed(depth, parent, a.Kind):
		return []error{errAt(s.Path, orStmt(a.ValueSpan, s.At), diag.CodeArgument, "%s: %s %q nests an %s too deeply (an argument value may be an object or an array, an array element may be an object, and everything inside those must be a ctx reference or a JSON scalar — string, number, true/false, null)", s.Owner, s.What, p, a.Kind)}
	}
	return argEntriesErrs(s, p, a.Kind, depth, a.Items)
}
