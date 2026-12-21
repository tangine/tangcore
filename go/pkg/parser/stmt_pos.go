//ff:func feature=tangdown type=parser control=sequence
//ff:what stmtPos — the Col, EndLine and EndCol of the statement an item holds (its whole text on its line)
package parser

// stmtPos returns the statement position fields of the statement it holds:
// the column where its text starts, and the line and exclusive column where
// it ends — a statement is the item's text on its one line. An item without
// a column gives zeros (unknown).
func stmtPos(it item) (col, endLine, endCol int) {
	if it.Col == 0 {
		return 0, 0, 0
	}
	return it.Col, it.Line, it.Col + len(it.Text)
}
