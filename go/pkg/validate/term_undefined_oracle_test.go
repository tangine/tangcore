//ff:func feature=tangdown type=validator control=sequence
//ff:what termUndefined — rule: a with term that tangdown:Definitions does not define is a violation
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

// termUndefined is the general rule of undefinedTermGraph: a with term must
// be defined in tangdown:Definitions.
func termUndefined(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	if !v.(termFact).Defined {
		return 1, nil
	}
	return -1, nil
}
