//ff:func feature=tangdown type=parser control=sequence
//ff:what item.at — the textAt of an item's text
package parser

// at returns where it's text sits: its line, column and length.
func (it item) at() textAt {
	return textAt{line: it.Line, col: it.Col, n: len(it.Text)}
}
