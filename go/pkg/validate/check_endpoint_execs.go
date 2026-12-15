//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkEndpointExecs — provides/internal body statement checks (no run/check; do only; condition rules of unless and gates)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkEndpointExecs verifies the statements of every provides and internal
// body: run/check statements (the legacy Runs/Checks fields, which only a
// .geul stream or a hand-built AST can still carry) are not accepted — a case
// is judged by naming it in a do statement's condition — and every execution
// statement must pass bodyExecErrs.
func checkEndpointExecs(doc *ast.Document) []error {
	var errs []error
	for _, ep := range doc.Provides {
		if len(ep.Runs) > 0 || len(ep.Checks) > 0 {
			errs = append(errs, errAt(doc.Path, endpointAt(ep), diag.CodeBodyLegacy, "provides %q: run/check statements are not accepted in a body; name the case in a do statement's condition", ep.Name))
		}
	}
	for _, in := range doc.Internals {
		if len(in.Runs) > 0 || len(in.Checks) > 0 {
			errs = append(errs, errAt(doc.Path, internalAt(in), diag.CodeBodyLegacy, "%s: run/check statements are not accepted in a body; name the case in a do statement's condition", internalOwner(in)))
		}
	}
	for _, o := range bodyExecs(doc) {
		errs = append(errs, bodyExecErrs(doc.Path, o)...)
	}
	return errs
}
