//ff:func feature=tango type=validator control=sequence
//ff:what violates — evaluate a validation rule graph on one fact: true when its "violation" rule prevails
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// violates evaluates g — a validation rule graph whose single general rule
// claims a violation and whose Except rules carve out the exceptions — with
// fact stored under ctx key "fact", and reports whether the violation claim
// prevails (verdict > 0). A rule graph of this package has no cycle and its
// rule functions do not panic, so Evaluate's error cannot occur.
func violates(g *toulmin.Graph, fact any) bool {
	ctx := toulmin.NewContext()
	ctx.Set("fact", fact)
	results, _ := g.Evaluate(ctx)
	return len(results) > 0 && results[0].Verdict > 0
}
