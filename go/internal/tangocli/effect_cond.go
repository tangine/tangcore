//ff:func feature=cli type=command control=selection
//ff:what effectCond — the condition column of an effects row (always | when `C` [gate] | unless `C`)
package tangocli

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/effects"
)

// effectCond renders an effect entry's condition: "always" for an
// unconditional do, "unless C" for a negated one, else "when C" followed by
// its certainty gate ("if at least N% certain"), if any.
func effectCond(e effects.Entry) string {
	switch {
	case e.Case == "":
		return "always"
	case e.Unless:
		return "unless " + e.Case
	case e.Certainty != nil:
		return fmt.Sprintf("when %s if %s %d%% certain", e.Case, e.Certainty.Op, e.Certainty.Percent)
	default:
		return "when " + e.Case
	}
}
