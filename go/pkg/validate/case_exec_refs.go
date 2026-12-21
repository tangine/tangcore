//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseExecRefs — identifiers a case builder's execution statements reference after all registrations
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
)

// caseExecRefs returns the identifiers the generated do/undo RunOn handlers
// (tangine, nil, error, tangdown for once/undo, the action's ref root) and run
// attachments (<case>Graph) of c reference — all emitted after every node
// variable is declared.
func caseExecRefs(c ast.Case) map[string]bool {
	refs := make(map[string]bool)
	for _, e := range c.Execs {
		if e.Kind == ast.RunExec {
			refs[goIdent(e.Case)+"Graph"] = true
			continue
		}
		refs["tangine"], refs["nil"], refs["error"] = true, true, true
		refs["tangdown"] = refs["tangdown"] || e.Once || e.Kind == ast.UndoExec
		if e.Func != nil {
			refs[refRoot(*e.Func)] = true
		}
	}
	return refs
}
