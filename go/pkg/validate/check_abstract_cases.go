//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkAbstractCases — require a concrete case in the same package even when unused
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func checkAbstractCases(doc *ast.Document, pkgCases map[string]bool) []error {
	if len(doc.AbstractCases) == 0 {
		return nil
	}
	cases := knownCases(doc, pkgCases)
	var errs []error
	var locs []nameLoc
	for _, c := range doc.AbstractCases {
		at := orStmt(c.NameSpan, caseAt(c))
		locs = append(locs, nameLoc{Name: c.Name, At: at})
		if !cases[c.Name] {
			errs = append(errs, errAt(doc.Path, at, diag.CodeMissingCase, "abstract case %q requires an implementation in the same package", c.Name))
		}
	}
	return append(errs, checkDuplicates(doc.Path, "", "abstract case name", locs)...)
}
