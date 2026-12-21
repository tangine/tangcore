//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Locate — fill the statement span (column, end) of each line-only diagnostic from the source
package diag

// Locate returns a copy of l in which every diagnostic that has a line but no
// column is given the span of its statement on that line of src: Pos.Col is
// the first byte after the indentation and any list marker (`- `, `N. `), End
// is the same line just past the last byte that is not a blank. A diagnostic
// whose line is 0, out of range or blank keeps its position.
func (l List) Locate(src []byte) List {
	lines := splitSourceLines(src)
	out := make(List, len(l))
	for i, d := range l {
		out[i] = d
		if d.Pos.Line < 1 || d.Pos.Col != 0 || d.Pos.Line > len(lines) {
			continue
		}
		start, end := statementSpan(lines[d.Pos.Line-1])
		if end == 0 {
			continue
		}
		out[i].Pos.Col = start
		out[i].End = Pos{Line: d.Pos.Line, Col: end}
	}
	return out
}
