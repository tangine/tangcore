//ff:func feature=check type=util control=sequence
//ff:what ReportWarnings — print warnings on stderr and an optional success message on stdout
package check

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ReportWarnings(ctx toulmin.Context, b toulmin.Backing) error {
	lines, err := toulmin.Arg[[]string](ctx, b, "lines")
	if err != nil {
		return err
	}
	message, err := toulmin.OptArg[string](ctx, b, "message")
	if err != nil {
		return err
	}

	printLintWarnings(os.Stderr, lines)
	if message != "" {
		_, err = fmt.Fprintln(os.Stdout, message)
	}
	return err
}
