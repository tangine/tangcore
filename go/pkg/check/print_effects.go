//ff:func feature=check type=util control=sequence
//ff:what PrintEffects — compute and display the static effect closure of a resolved target
package check

import (
	"fmt"
	"github.com/tangine/tangcore/go/pkg/effects"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func PrintEffects(ctx tangine.Context, b tangine.Backing) error {
	target, err := tangine.Arg[effectTargetData](ctx, b, "target")
	if err != nil {
		return err
	}
	entries, err := effects.Closure(target.document, target.endpoint)
	if err != nil {
		return err
	}
	_, err = fmt.Print(formatEffects(entries))
	return err
}
