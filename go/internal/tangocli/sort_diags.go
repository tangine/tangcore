//ff:func feature=cli type=command control=sequence
//ff:what sortDiags — stably orders diagnostics by path, then line, then column
package tangocli

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// sortDiags orders l in place by path, then line, then column, keeping the
// report order of diagnostics at the same position (diag.List.Sort with the
// path first).
func sortDiags(l diag.List) {
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].Path != l[j].Path {
			return l[i].Path < l[j].Path
		}
		if l[i].Pos.Line != l[j].Pos.Line {
			return l[i].Pos.Line < l[j].Pos.Line
		}
		return l[i].Pos.Col < l[j].Pos.Col
	})
}
