//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkCaseExecs — rejects execution statements inside a case (a case only judges)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkCaseExecs reports every do/undo/run statement held by a case: a case
// only judges, and do statements belong in a provides body. The parsers already
// reject them; this catches an AST that arrives another way (a .geul stream or
// a hand-built document).
func checkCaseExecs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, e := range c.Execs {
			errs = append(errs, errAt(doc.Path, execAt(e), diag.CodeCaseExec, "case %q: a case only judges; %s statements are not allowed in a case (write do in a provides body)", c.Name, execWord(e.Kind)))
		}
	}
	return errs
}
