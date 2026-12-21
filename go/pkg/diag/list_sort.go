//ff:func feature=tangdown type=util control=sequence
//ff:what List.Sort — stably order diagnostics by line, then column
package diag

import "sort"

// Sort orders l in place by line, then column, keeping the report order of
// diagnostics at the same position.
func (l List) Sort() {
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].Pos.Line != l[j].Pos.Line {
			return l[i].Pos.Line < l[j].Pos.Line
		}
		return l[i].Pos.Col < l[j].Pos.Col
	})
}
