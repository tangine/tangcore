//ff:func feature=tangdown type=parser control=sequence
//ff:what leafItem — build a childless Item from one list-item line at the given indent
package scan

import (
	"strings"
	"unicode"
)

// leafItem builds a childless Item from one list-item line: it strips the list
// marker, unwraps any `~~...~~` strikethrough, and keeps the whole-line span
// and the byte column where the text starts.
// The caller (buildItemTree) attaches Children.
func leafItem(ln Line, indent int) Item {
	trimmed := strings.TrimSpace(ln.Text)
	content, ordered, number, _ := parseMarker(trimmed)
	text, struck := strike(content)
	col := len(ln.Text) - len(strings.TrimLeftFunc(ln.Text, unicode.IsSpace)) + len(trimmed) - len(content) + 1
	if struck {
		col += 2
	}
	return Item{
		Span:    ln.Span,
		Text:    text,
		No:      ln.No,
		Col:     col,
		Indent:  indent,
		Ordered: ordered,
		Index:   number,
		Struck:  struck,
	}
}
