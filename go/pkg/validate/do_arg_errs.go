//ff:func feature=tango type=validator control=sequence
//ff:what doArgErrs — the argument/output violations of one execution edge
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// doArgErrs reports, for one execution statement of owner (`case "x"`,
// `provides "x"` or `internal line N`, used as the message prefix): arguments or
// outputs on an undo/run edge, the argument violations of argEntriesErrs (empty
// or repeated names, empty ctx keys, a second-level key on a non-ctx value,
// nesting too deep, each with the path of the offending entry), and the output
// violations of doOutputErrs.
func doArgErrs(path, owner string, e ast.Exec) []error {
	var errs []error
	if e.Kind != ast.DoExec && (len(e.Args) > 0 || len(e.Outputs) > 0) {
		errs = append(errs, errAt(path, execAt(e), diag.CodeArgument, "%s: %s edge carries arguments/output; only a do edge takes them", owner, e.Kind))
	}
	s := argSite{Path: path, At: execAt(e), Owner: owner, What: "do argument"}
	errs = append(errs, argEntriesErrs(s, "", ast.ObjectArg, 1, e.Args)...)
	errs = append(errs, doOutputErrs(path, owner, execAt(e), e.Outputs)...)
	return append(errs, doOutputOverlapErrs(path, owner, execAt(e), e.Outputs)...)
}
