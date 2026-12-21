//ff:func feature=tangdown type=parser control=sequence
//ff:what newItem — build an item (without children) from a list-item entry
package parser

// newItem splits e's list marker and strikethrough wrapper off its text and
// returns the childless item for it, with the byte column of its text (after
// the marker, its spaces and an opening ~~).
func newItem(e lineEntry) item {
	content, ordered, number, _ := parseItemLine(e.Text)
	text, struck := stripStrike(content)
	col := e.Col + len(e.Text) - len(content)
	if struck {
		col += 2
	}
	return item{Text: text, Ordered: ordered, Number: number, Line: e.Line, Col: col, Struck: struck}
}
