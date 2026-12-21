//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseNodeMods — with and grounded clauses parse in order; a broken clause of either is an error
package parser

import (
	"testing"
)

// TestParseNodeMods covers every branch of parseNodeMods: both clauses, no
// clause, a bad with clause and a bad grounded clause.
func TestParseNodeMods(t *testing.T) {
	with, args, grounds, rest, err := parseNodeMods(" with `a` and {k: 1} grounded on `g` tail ", "t.md", textAt{line: 1})
	if err != nil || len(with) != 1 || with[0] != "a" || len(args) != 1 || len(grounds) != 1 || grounds[0] != "g" || rest != "tail" {
		t.Errorf("both clauses = %q, %+v, %q, %q, %v", with, args, grounds, rest, err)
	}
	if with, args, grounds, rest, err := parseNodeMods(" tail", "t.md", textAt{line: 1}); err != nil || with != nil || args != nil || grounds != nil || rest != "tail" {
		t.Errorf("no clause = %q, %+v, %q, %q, %v", with, args, grounds, rest, err)
	}
	if _, _, _, _, err := parseNodeMods("with nothing", "t.md", textAt{line: 1}); err == nil {
		t.Error("bad with: err = nil")
	}
	if _, _, _, _, err := parseNodeMods("grounded by `g`", "t.md", textAt{line: 1}); err == nil {
		t.Error("bad grounded: err = nil")
	}
}
