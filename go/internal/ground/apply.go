//ff:func feature=cli type=engine control=sequence
//ff:what Apply executes the typed host operation bound by a check workflow.
package ground

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func Apply(ctx toulmin.Context, b toulmin.Backing) error {
	action, err := toulmin.Arg[func() error](ctx, b, "action")
	if err != nil {
		return err
	}
	return action()
}
