//ff:func feature=tango type=validator control=sequence
//ff:what Run a generated case on a fresh set of observations.
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func violates(question func(toulmin.Context, toulmin.Backing) (float64, any), facts map[string]any) bool {
	ctx := toulmin.NewContext()
	for k, v := range facts {
		ctx.Set(k, v)
	}
	score, _ := question(ctx, nil)
	return score > 0
}
