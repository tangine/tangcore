//ff:func feature=tango type=validator control=selection
//ff:what argNameErr — the name violation of one argument entry (empty name, key repeated within its object)
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// argNameErr checks the name of one entry a of a container of kind written at
// the entry path at (p is the entry's own path): an array element has no name
// to check; an object field needs a non-empty name not already in seen (the
// names met so far in the same object). An accepted name is added to seen.
// A violation points at the entry's name (a.NameSpan) when the parser
// located it, else at the statement.
func argNameErr(s argSite, at, p string, kind ast.DoArgKind, a ast.DoArg, seen map[string]bool) error {
	name, where := a.Name, orStmt(a.NameSpan, s.At)
	if kind != ast.ObjectArg {
		return nil
	}
	facts := map[string]any{"name": name, "object": kind == ast.ObjectArg, "seen": seen[name]}
	if violates(check.CheckingUnnamedargument, facts) {
		if at == "" {
			return errAt(s.Path, where, diag.CodeArgument, "%s: %s has an empty name", s.Owner, s.What)
		}
		return errAt(s.Path, where, diag.CodeArgument, "%s: %s %q has a field with an empty name", s.Owner, s.What, at)
	}
	if violates(check.CheckingReusedargument, facts) {
		return errAt(s.Path, where, diag.CodeArgument, "%s: duplicate %s name %q", s.Owner, s.What, p)
	}
	seen[name] = true
	return nil
}
