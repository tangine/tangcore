//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkSupersedeCycle — rejects a circular supersede graph within a case
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// checkSupersedeCycle rejects a cyclic "`x` supersedes `y`" graph within
// a single case (node A superseding node B superseding ... node A).
func checkSupersedeCycle(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		edges := caseSupersedeEdges(c)
		lines := caseNodeLineIndex(c)
		label := fmt.Sprintf("case %q: supersedes", c.Name)
		errs = append(errs, detectNameCycles(doc.Path, label, caseNodeNames(c), edges, func(name string) ast.Span { return lines[name] })...)
	}
	return errs
}
