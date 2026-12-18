//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what registerCaseAttacks — writes one Attacks or Supports statement per edge (with the explicit force when set)
package gen

import (
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// registerCaseAttacks writes one Attacks or Supports statement per directed
// edge, in document order. An explicit force (`attacks ... with force F` /
// `F의 세기로 공격한다`) becomes attacker.Attacks(target, F), even for F = 1; the
// omitted form keeps the engine default (force 1).
func registerCaseAttacks(w *strings.Builder, c ast.Case, nodes map[string]nodeInfo) {
	for _, a := range c.Attacks {
		method := "Attacks"
		if a.Support {
			method = "Supports"
		}
		attacker := nodes[a.Attacker].Var
		target := nodes[a.Target].Var
		if a.Force != nil {
			fmt.Fprintf(w, "\t%s.%s(%s, %s)\n", attacker, method, target, formatFloat(*a.Force))
		} else {
			fmt.Fprintf(w, "\t%s.%s(%s)\n", attacker, method, target)
		}
		if a.Growth != nil || a.Decay != nil || a.Recovery != nil {
			var d, r float64
			limit := ""
			if a.Ceiling != nil {
				limit = "," + formatFloat(*a.Ceiling)
			}
			if a.Floor != nil {
				limit = "," + formatFloat(*a.Floor)
			}
			if a.Decay != nil {
				d = *a.Decay
			}
			if a.Recovery != nil {
				r = *a.Recovery
			}
			if a.Growth != nil {
				fmt.Fprintf(w, "\t%s.Strengthen(%s,%g,%g%s)\n", attacker, target, *a.Growth, r, limit)
				continue
			}
			fmt.Fprintf(w, "\t%s.Weaken(%s,%g,%g%s)\n", attacker, target, d, r, limit)
		}
	}
	fmt.Fprintln(w)
}
