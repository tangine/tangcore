//ff:func feature=check type=util control=sequence
//ff:what ReportWarnings — print warnings on stderr and an optional success message on stdout
package check

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func ReportWarnings(ctx tangine.Context, b tangine.Backing) error {
	lines, err := tangine.Arg[[]string](ctx, b, "lines")
	if err != nil {
		return err
	}
	message, err := tangine.OptArg[string](ctx, b, "message")
	if err != nil {
		return err
	}

	printLintWarnings(os.Stderr, lines)
	if message != "" {
		_, err = fmt.Fprintln(os.Stdout, message)
	}
	return err
}
