//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkSpecRefAliasRefs — verifies a Definitions `as`/`타입` Spec reference's package alias is declared in See (TGV-010)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkSpecRefAliasRefs verifies that the package alias of every value
// definition's Spec constructor (`x` means 650 as `credit`.`Threshold`, or
// `, 타입 …`) was declared in the document's tango:See section.
func checkSpecRefAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, d := range doc.Defs {
		if r := d.SpecRef; r != nil && r.Alias != "" && !aliasDeclared(aliases, r.Alias) {
			errs = append(errs, errAt(doc.Path, orStmt(r.Span, defAt(d)), diag.CodeUndeclaredAlias, "definition %q: spec reference names undeclared package alias %q", d.Name, r.Alias))
		}
	}
	return errs
}
