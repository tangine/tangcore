//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what buildInternals — renders every tangdown:Internal entry in document order
package gen

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// buildInternals renders every tangdown:Internal entry — an "on" event
// handler or an "every" tick runner — in document order, stopping at the
// first entry that carries the legacy run/check lists
// (checkLegacyRunsChecks), a do statement with a number argument int64
// cannot hold (checkDoSpecs), or an "every" interval gen cannot schedule.
func buildInternals(w *strings.Builder, gc *genContext) error {
	doc := gc.Doc
	for i, in := range doc.Internals {
		if err := checkLegacyRunsChecks("internal", in.Line, in.Runs, in.Checks); err != nil {
			return err
		}
		if err := checkDoSpecs("internal", in.Execs); err != nil {
			return err
		}
		if in.Kind != ast.EveryTick {
			renderInternalOn(w, doc.Subject, in, i)
			continue
		}
		if err := renderInternalEvery(w, doc.Subject, in, i); err != nil {
			return err
		}
	}
	return nil
}
