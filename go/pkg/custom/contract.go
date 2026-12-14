//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what Evaluate a host contract using facts from its Go declaration.
package custom

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func contract(question func(toulmin.Context, toulmin.Backing) (float64, any), facts map[string]any) bool {
	ctx := toulmin.NewContext()
	for k, value := range facts {
		ctx.Set(k, value)
	}
	score, _ := question(ctx, nil)
	return score > 0
}
