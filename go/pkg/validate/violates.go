//ff:func feature=tangdown type=validator control=sequence
//ff:what Run a generated case on a fresh set of observations.
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

func violates(question func(tangine.Context, tangine.Backing) (float64, any), facts map[string]any) bool {
	ctx := tangine.NewContext()
	for k, v := range facts {
		ctx.Set(k, v)
	}
	score, _ := question(ctx, nil)
	return score > 0
}
