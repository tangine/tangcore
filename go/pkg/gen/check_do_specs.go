//ff:func feature=tango type=codegen control=iteration dimension=2
//ff:what checkDoSpecs — gen-time number check: every number in a do statement's arguments (nested ones too) must have a Go value (int64 / finite float64)
package gen

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// checkDoSpecs returns an error for the first do argument in execs whose value
// holds a number with no Go value — an integer outside int64 or a float that
// is not finite (oversizedNumber — the argument itself or any element/field of
// its object/array value). gen hands an integer to the host as int64(n) and any
// other number as float64(f) (numberGoExpr), so a value the parser accepted but
// Go cannot hold is stopped here instead of failing to compile. owner names the body in the message (e.g. `provides
// "x"`, `internal`); the message names the top-level argument.
func checkDoSpecs(owner string, execs []ast.Exec) error {
	for _, e := range execs {
		for _, a := range e.Args {
			if n, bad := oversizedNumber(a); bad {
				return fmt.Errorf("gen: %s line %d: do %s argument %q: %s",
					owner, e.Line, refSelector(e.Func), a.Name, n)
			}
		}
	}
	return nil
}
