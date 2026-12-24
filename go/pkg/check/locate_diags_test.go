//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestLocateDiags — locateDiags fills columns from each diagnostic's own source, reading a path once and keeping known or unlocatable positions
package check

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestLocateDiags gives two line-only diagnostics of one .md (the second
// takes the cached source), one with a column already, and one whose path
// cannot be read: the first two get their statement column, the others keep
// theirs.
func TestLocateDiags(t *testing.T) {
	md := filepath.Join(t.TempDir(), "a.md")
	writeCheckFile(t, md, "# a\n\n- item\n  1. `x` y\n")
	in := diag.List{
		diag.Errorf(diag.CodeCycle, md, 3, "one"),
		diag.Errorf(diag.CodeCycle, md, 4, "two"),
		{Code: diag.CodeCycle, Pos: diagnostic.Pos{File: md, Line: 4, Col: 9}},
		diag.Errorf(diag.CodeCycle, "<cross-document>", 2, "three"),
	}
	got := locateDiags(in)
	wantCols := []int{3, 6, 9, 0}
	for i, want := range wantCols {
		if got[i].Pos.Col != want {
			t.Errorf("diag %d col = %d, want %d", i, got[i].Pos.Col, want)
		}
	}
	if in[0].Pos.Col != 0 {
		t.Error("locateDiags must not change its input")
	}
}
