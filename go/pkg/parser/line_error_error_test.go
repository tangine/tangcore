//ff:func feature=tangdown type=parser control=sequence
//ff:what TestLineErrorError — renders path:line: message
package parser

import "testing"

func TestLineErrorError(t *testing.T) {
	e := &lineError{Path: "f.md", Line: 3, Msg: "bad"}
	if e.Error() != "f.md:3: bad" {
		t.Fatalf("unexpected %q", e.Error())
	}
}
