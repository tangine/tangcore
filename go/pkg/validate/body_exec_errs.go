//ff:func feature=tango type=validator control=sequence
//ff:what bodyExecErrs — one body statement's checks: do only, unless/gate need a condition, unless takes no gate
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// bodyExecErrs reports, for one provides/internal body statement: a kind other
// than do (undo and run are not accepted in a body), a negated condition
// (unless) with a certainty gate, and — for an unconditional do (no condition
// case) — an unless or a certainty gate, both of which need a condition.
func bodyExecErrs(path string, o ownedExec) []error {
	e := o.Exec
	var errs []error
	if e.Kind != ast.DoExec {
		errs = append(errs, errAt(path, execAt(e), diag.CodeBodyLegacy, "%s: %s statements are not accepted in a body", o.Owner, execWord(e.Kind)))
	}
	if e.Node == "" && e.Unless {
		errs = append(errs, errAt(path, execAt(e), diag.CodeDoCondition, "%s: unconditional do is marked unless; unless needs a condition case", o.Owner))
	}
	if e.Node == "" && e.Certainty != nil {
		errs = append(errs, errAt(path, execAt(e), diag.CodeDoCondition, "%s: unconditional do carries a certainty gate; a certainty gate needs a condition case", o.Owner))
	}
	if e.Node != "" && e.Unless && e.Certainty != nil {
		errs = append(errs, errAt(path, execAt(e), diag.CodeDoCondition, "%s: do unless `%s` carries a certainty gate, which unless does not take", o.Owner, e.Node))
	}
	return errs
}
