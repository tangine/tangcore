//ff:func feature=tango type=validator control=sequence
//ff:what undefinedTermGraph — TGV-013 as a toulmin graph: an undefined with term
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
)

func undefinedTermGraph(f termFact) bool {
	return violates(check.CheckingUndefinedterm, map[string]any{"defined": f.Defined})
}
