//ff:func feature=tangdown type=parser control=sequence
//ff:what TestItemAt — item.at places the item's text by line, column and length
package parser

import "testing"

// TestItemAt checks the textAt an item gives.
func TestItemAt(t *testing.T) {
	if got := (item{Text: "abc", Line: 4, Col: 3}).at(); got != (textAt{line: 4, col: 3, n: 3}) {
		t.Errorf("at() = %+v", got)
	}
}
