//ff:func feature=tangdown type=validator control=sequence
//ff:what undefinedTermGraph — TGV-013 as a tangine graph: an undefined with term
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
)

func undefinedTermGraph(f termFact) bool {
	return violates(check.CheckingUndefinedterm, map[string]any{"defined": f.Defined})
}
