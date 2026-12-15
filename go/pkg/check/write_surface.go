//ff:func feature=check type=util control=sequence
//ff:what WriteSurface — write rendered source bytes to stdout or to the selected path
package check

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"os"
)

func WriteSurface(ctx toulmin.Context, b toulmin.Backing) error {
	text, err := toulmin.Arg[[]byte](ctx, b, "text")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	if out == "" {
		_, err = os.Stdout.Write(text)
		return err
	}
	return os.WriteFile(out, text, 0644)
}
