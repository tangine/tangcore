//ff:func feature=check type=util control=sequence
//ff:what WriteSurface — write rendered source bytes to stdout or to the selected path
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func WriteSurface(ctx tangine.Context, b tangine.Backing) error {
	text, err := tangine.Arg[[]byte](ctx, b, "text")
	if err != nil {
		return err
	}
	out, err := tangine.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	if out == "" {
		_, err = os.Stdout.Write(text)
		return err
	}
	return os.WriteFile(out, text, 0644)
}
