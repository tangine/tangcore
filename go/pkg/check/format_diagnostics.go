//ff:func feature=check type=util control=sequence
//ff:what FormatDiagnostics — locate and order the findings while preserving their severity
package check

import (
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func FormatDiagnostics(ctx toulmin.Context, b toulmin.Backing) error {
	diagnostics, err := toulmin.Arg[diag.List](ctx, b, "diagnostics")
	if err != nil {
		return err
	}

	lines, failed := checkLines(diagnostics)
	if err = b.Set(ctx, "lines", lines); err != nil {
		return err
	}
	return b.Set(ctx, "failed", failed)
}
