//ff:func feature=tangdown type=util control=sequence
//ff:what TestErrorText — error and warning render as "path:line: [warning: ]message"
package diag

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestErrorText(t *testing.T) {
	e := Errorf("TGP-001", "a.md", 3, "bad %s", "x")
	if got := errorText(e); got != "a.md:3: bad x" {
		t.Fatalf("error text = %q", got)
	}
	w := Warnf("TGL-001", "a.md", 4, "hm %d", 1)
	if got := errorText(w); got != "a.md:4: warning: hm 1" {
		t.Fatalf("warning text = %q", got)
	}
	if e.Code != "TGP-001" || e.Level != diagnostic.LevelCheck || w.Level != diagnostic.LevelLint || w.Line != 4 {
		t.Fatalf("fields: %+v %+v", e, w)
	}
}
