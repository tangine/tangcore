//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkNamelessNames — rejects names gen would turn into no Go identifier at all
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkNamelessNames rejects every non-empty case, node, expression-rule,
// Definition, field or endpoint name of which gen keeps no rune (only ASCII
// letters/digits and Hangul syllables survive), so it would become the blank
// identifier "_" in generated Go.
func checkNamelessNames(doc *ast.Document) []error {
	var errs []error
	for _, it := range collectNamedItems(doc) {
		if it.Name == "" || !namelessKind(it.Kind) || !isNameless(it.Name) {
			continue
		}
		errs = append(errs, errAt(doc.Path, it.At, diag.CodeNamelessIdentifier, "%s %q has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving %q", it.Kind, it.Name, goIdent(it.Name)))
	}
	return errs
}
