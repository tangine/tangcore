//ff:func feature=tango type=engine control=sequence
//ff:what hostResolver — a fakeResolver whose x.Has predicate holds when ctx "x" is "1" and x.Backing reports the Spec count
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// hostResolver returns a fakeResolver with two host predicates: `x`.`Has`
// holds when ctx key "x" is "1" (evidence: the value), and `x`.`Backing` holds
// when at least one Spec reached it (evidence: the Spec count).
func hostResolver() fakeResolver {
	return fakeResolver{predicates: map[string]func(toulmin.Context, toulmin.Backing) (float64, any){
		"x\x00Has": func(c toulmin.Context, _ toulmin.Backing) (float64, any) {
			v, _ := c.Get("x")
			if v != "1" {
				return -1, v
			}
			return 1, v
		},
		"x\x00Backing": func(_ toulmin.Context, s toulmin.Backing) (float64, any) {
			if len(s) == 0 {
				return -1, 0
			}
			return 1, len(s)
		},
	}}
}
