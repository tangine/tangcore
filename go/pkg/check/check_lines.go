//ff:func feature=check type=command control=sequence
//ff:what checkLines — the located, sorted output lines of a check's diagnostics, and whether any is an error
package check

import (
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkLines locates diags (locateDiags), sorts them by path, line and
// column (sortDiags) and formats them one per line (diagLines), the way
// `tangdown check md` prints them; failed reports whether any is an error.
func checkLines(diags diag.List) (lines []string, failed bool) {
	l := locateDiags(diags)
	sortDiags(l)
	return diagLines(l), len(l.Filter(diagnostic.LevelCheck)) > 0
}
