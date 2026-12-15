//ff:func feature=tango type=parser control=sequence
//ff:what stmtPosKo — the statement position of an item: its line, the column of its text, and the end of that text
package ko

import "github.com/toulminhq/tangocore/go/pkg/codec/scan"

// stmtPosKo returns the position fields of the statement it holds (Line, Col,
// EndLine, EndCol of an AST statement): the statement is its text — after
// indentation and list marker — on its one line, end exclusive.
func stmtPosKo(it scan.Item) (line, col, endLine, endCol int) {
	return it.No, it.Col, it.No, it.Col + len(it.Text)
}
