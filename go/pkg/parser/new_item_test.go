//ff:func feature=tangdown type=parser control=sequence
//ff:what TestNewItem — unordered, ordered, and struck entries become childless items
package parser

import "testing"

func TestNewItem(t *testing.T) {
	it := newItem(lineEntry{Text: "- a", Line: 2})
	if it.Text != "a" || it.Ordered || it.Line != 2 || it.Struck {
		t.Fatalf("unexpected unordered item %+v", it)
	}
	it = newItem(lineEntry{Text: "2. ~~b~~", Line: 5})
	if it.Text != "b" || !it.Ordered || it.Number != 2 || !it.Struck {
		t.Fatalf("unexpected ordered struck item %+v", it)
	}
}
