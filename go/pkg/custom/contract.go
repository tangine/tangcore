//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what Evaluate a host contract using facts from its Go declaration.
package custom

import "github.com/tangine/tangine/go/pkg/tangine"

func contract(question func(tangine.Context, tangine.Backing) (float64, any), facts map[string]any) bool {
	ctx := tangine.NewContext()
	for k, value := range facts {
		ctx.Set(k, value)
	}
	score, _ := question(ctx, nil)
	return score > 0
}
