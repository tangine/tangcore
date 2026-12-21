//ff:func feature=tangdown type=engine control=sequence
//ff:what hostResolver — a fakeResolver whose x.Has predicate holds when ctx "x" is "1" and x.Backing reports the Spec count
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// hostResolver returns a fakeResolver with two host predicates: `x`.`Has`
// holds when ctx key "x" is "1" (evidence: the value), and `x`.`Backing` holds
// when at least one Spec reached it (evidence: the Spec count).
func hostResolver() fakeResolver {
	return fakeResolver{predicates: map[string]func(tangine.Context, tangine.Backing) (float64, any){
		"x\x00Has": func(c tangine.Context, _ tangine.Backing) (float64, any) {
			v, _ := c.Get("x")
			if v != "1" {
				return -1, v
			}
			return 1, v
		},
		"x\x00Backing": func(_ tangine.Context, s tangine.Backing) (float64, any) {
			if len(s) == 0 {
				return -1, 0
			}
			return 1, len(s)
		},
	}}
}
