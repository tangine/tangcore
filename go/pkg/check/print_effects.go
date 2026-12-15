//ff:func feature=check type=util control=sequence
//ff:what PrintEffects — compute and display the static effect closure of a resolved target
package check

import (
	"fmt"
	"github.com/toulminhq/tangocore/go/pkg/effects"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func PrintEffects(ctx toulmin.Context, b toulmin.Backing) error {
	target, err := toulmin.Arg[effectTargetData](ctx, b, "target")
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
