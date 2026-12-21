//ff:func feature=tangdown type=util control=sequence
//ff:what TestDiagnosticError — error and warning render as "path:line: [warning: ]message"
package diag

import "testing"

func TestDiagnosticError(t *testing.T) {
	e := Errorf("TGP-001", "a.md", 3, "bad %s", "x")
	if got := e.Error(); got != "a.md:3: bad x" {
		t.Fatalf("error text = %q", got)
	}
	w := Warnf("TGL-001", "a.md", 4, "hm %d", 1)
	if got := w.Error(); got != "a.md:4: warning: hm 1" {
		t.Fatalf("warning text = %q", got)
	}
	if e.Code != "TGP-001" || e.Severity != Error || w.Severity != Warning || w.Pos.Line != 4 {
		t.Fatalf("fields: %+v %+v", e, w)
	}
}
