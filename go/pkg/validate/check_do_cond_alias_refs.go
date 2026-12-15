//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkDoCondAliasRefs — verifies a body do condition's `alias`.`case` package alias is declared in See (TGV-010)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkDoCondAliasRefs verifies that the package alias of every
// alias-qualified do condition (`alias`.`case`) in a provides or internal
// body was declared in the document's tango:See section.
func checkDoCondAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, o := range bodyExecs(doc) {
		if o.Exec.NodeAlias != "" && !aliasDeclared(aliases, o.Exec.NodeAlias) {
			errs = append(errs, errAt(doc.Path, orStmt(o.Exec.CondSpan, execAt(o.Exec)), diag.CodeUndeclaredAlias, "%s: do condition case %q names undeclared package alias %q", o.Owner, o.Exec.Node, o.Exec.NodeAlias))
		}
	}
	return errs
}
