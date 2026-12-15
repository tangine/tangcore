//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what doOutputErrs — the violations of one do statement's output entries (empty names/keys, repeated names/paths)
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// doOutputErrs reports, for the output entries outs of one do statement of
// owner, the do statement at stmt (each violation points at the output's
// name or ctx reference when the parser located it): an empty output name, an empty ctx key, an output name written
// twice, and a ctx path (key and second-level key) written twice.
func doOutputErrs(path, owner string, stmt ast.Span, outs []ast.DoOutput) []error {
	var errs []error
	names := make(map[string]bool)
	paths := make(map[string]bool)
	for _, o := range outs {
		ctx := fmt.Sprintf("ctx[%q]", o.Key)
		if o.Sub != "" {
			ctx += fmt.Sprintf("[%q]", o.Sub)
		}
		switch {
		case o.Name == "":
			errs = append(errs, errAt(path, orStmt(o.NameSpan, stmt), diag.CodeOutput, "%s: do output has an empty name", owner))
		case o.Key == "":
			errs = append(errs, errAt(path, orStmt(o.KeySpan, stmt), diag.CodeOutput, "%s: do output %q has an empty ctx key", owner, o.Name))
		case names[o.Name]:
			errs = append(errs, errAt(path, orStmt(o.NameSpan, stmt), diag.CodeOutput, "%s: duplicate do output name %q", owner, o.Name))
		case paths[ctx]:
			errs = append(errs, errAt(path, orStmt(o.KeySpan, stmt), diag.CodeOutput, "%s: do outputs write %s twice", owner, ctx))
		}
		names[o.Name] = true
		paths[ctx] = true
	}
	return errs
}
