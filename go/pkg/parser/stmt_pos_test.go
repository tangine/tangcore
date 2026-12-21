//ff:func feature=tangdown type=parser control=sequence
//ff:what TestStmtPos — an unlocated item has no position; a located one spans its text
package parser

import "testing"

// TestStmtPos covers both branches of stmtPos.
func TestStmtPos(t *testing.T) {
	if c, l, e := stmtPos(item{Text: "abc", Line: 2}); c != 0 || l != 0 || e != 0 {
		t.Errorf("unlocated = %d %d %d", c, l, e)
	}
	if c, l, e := stmtPos(item{Text: "abc", Line: 2, Col: 4}); c != 4 || l != 2 || e != 7 {
		t.Errorf("located = %d %d %d", c, l, e)
	}
}
