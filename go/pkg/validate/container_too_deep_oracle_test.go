//ff:func feature=tangdown type=validator control=sequence
//ff:what containerTooDeep — rule: an object or array deeper than an argument's own value (depth > 2) is a violation
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

// containerTooDeep is the general rule of nestingGraph: an object or array
// value is allowed only as an argument's own value (depth 2).
func containerTooDeep(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	if v.(nestingFact).Depth > 2 {
		return 1, nil
	}
	return -1, nil
}
