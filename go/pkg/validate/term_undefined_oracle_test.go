//ff:func feature=tango type=validator control=sequence
//ff:what termUndefined — rule: a with term that tango:Definitions does not define is a violation
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// termUndefined is the general rule of undefinedTermGraph: a with term must
// be defined in tango:Definitions.
func termUndefined(ctx toulmin.Context, _ toulmin.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	if !v.(termFact).Defined {
		return 1, nil
	}
	return -1, nil
}
