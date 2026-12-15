//ff:func feature=cli type=command control=sequence
//ff:what checkLines — the located, sorted output lines of a check's diagnostics, and whether any is an error
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/diag"

// checkLines locates diags (locateDiags), sorts them by path, line and
// column (sortDiags) and formats them one per line (diagLines), the way
// `tango check md` prints them; failed reports whether any is an error.
func checkLines(diags diag.List) (lines []string, failed bool) {
	l := locateDiags(diags)
	sortDiags(l)
	return diagLines(l), len(l.Filter(diag.Error)) > 0
}
