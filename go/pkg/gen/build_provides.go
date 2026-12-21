//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what buildProvides — renders every tangdown:Provides entry in document order
package gen

import (
	"fmt"
	"strings"
)

// buildProvides renders every tangdown:Provides entry as an exported do func
// (renderEndpoint), in document order, stopping at the first endpoint that
// carries the legacy run/check lists (checkLegacyRunsChecks) or a do statement
// with a number argument int64 cannot hold (checkDoSpecs).
func buildProvides(w *strings.Builder, gc *genContext) error {
	for _, ep := range gc.Doc.Provides {
		owner := fmt.Sprintf("provides %q", ep.Name)
		if err := checkLegacyRunsChecks(owner, ep.Line, ep.Runs, ep.Checks); err != nil {
			return err
		}
		if err := checkDoSpecs(owner, ep.Execs); err != nil {
			return err
		}
		renderEndpoint(w, gc.Doc.Subject, ep)
	}
	return nil
}
