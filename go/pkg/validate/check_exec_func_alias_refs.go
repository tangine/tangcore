//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkExecFuncAliasRefs — verifies a do/undo exec's package alias is declared in See
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkExecFuncAliasRefs verifies that every do/undo exec's `<alias>.<name>`
// function reference alias — in a case, a provides body or an internal body —
// was declared in the document's tango:See section.
func checkExecFuncAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, c := range doc.Cases {
		for _, e := range c.Execs {
			if e.Func == nil || e.Func.Alias == "" {
				continue
			}
			if !aliasDeclared(aliases, e.Func.Alias) {
				errs = append(errs, errAt(doc.Path, orStmt(e.Func.Span, execAt(e)), diag.CodeCaseExec, "case %q: exec references undeclared package alias %q", c.Name, e.Func.Alias))
			}
		}
	}
	for _, o := range bodyExecs(doc) {
		if f := o.Exec.Func; f != nil && f.Alias != "" && !aliasDeclared(aliases, f.Alias) {
			errs = append(errs, errAt(doc.Path, orStmt(f.Span, execAt(o.Exec)), diag.CodeUndeclaredAlias, "%s: do references undeclared package alias %q", o.Owner, f.Alias))
		}
	}
	return errs
}
