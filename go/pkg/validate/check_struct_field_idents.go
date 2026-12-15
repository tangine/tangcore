//ff:func feature=tango type=validator control=iteration dimension=2 pattern=error-collection
//ff:what checkStructFieldIdents — rejects struct Definition fields that become the same Go field name
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// checkStructFieldIdents rejects two fields of one struct Definition whose
// generated exported Go field names are equal (a duplicate field compile
// error).
func checkStructFieldIdents(doc *ast.Document) []error {
	var errs []error
	for _, d := range doc.Defs {
		var entries []goIdentEntry
		for _, f := range d.Fields {
			if !isNameless(f.Name) {
				entries = append(entries, goIdentEntry{Ident: goIdentExported(f.Name), Owner: fmt.Sprintf("field %q", f.Name), At: orStmt(f.NameSpan, fieldAt(f))})
			}
		}
		errs = append(errs, reportIdentCollisions(doc.Path, fmt.Sprintf("definition %q: ", d.Name), entries)...)
	}
	return errs
}
