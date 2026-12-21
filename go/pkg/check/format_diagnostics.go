//ff:func feature=check type=util control=sequence
//ff:what FormatDiagnostics — locate and order the findings while preserving their severity
package check

import (
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func FormatDiagnostics(ctx tangine.Context, b tangine.Backing) error {
	diagnostics, err := tangine.Arg[diag.List](ctx, b, "diagnostics")
	if err != nil {
		return err
	}

	lines, failed := checkLines(diagnostics)
	if err = b.Set(ctx, "lines", lines); err != nil {
		return err
	}
	return b.Set(ctx, "failed", failed)
}
