//ff:func feature=check type=util control=iteration dimension=1
//ff:what ReportCustom — print sorted host diagnostics, the two counters and expose the check count
package check

import (
	"fmt"
	"os"

	"github.com/toulminhq/tangocore/go/pkg/custom"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ReportCustom(ctx toulmin.Context, b toulmin.Backing) error {
	diagnostics, err := toulmin.Arg[[]custom.Diagnostic](ctx, b, "diagnostics")
	if err != nil {
		return err
	}

	custom.Sort(diagnostics)
	for _, d := range diagnostics {
		if _, err := fmt.Fprintln(os.Stdout, d.String()); err != nil {
			return err
		}
	}
	checks, lints := customCounts(diagnostics)
	if _, err = fmt.Fprintf(os.Stdout, "check %d, lint %d\n", checks, lints); err != nil {
		return err
	}
	return b.Set(ctx, "checks", int64(checks))
}
