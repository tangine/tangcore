//ff:func feature=cli type=command control=sequence
//ff:what TestDiagLines — diagLines formats each diagnostic and drops a line equal to the one before
package tangocli

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestDiagLines formats an empty list (nil) and a list whose second line
// repeats the first (dropped) and whose third differs (kept).
func TestDiagLines(t *testing.T) {
	if got := diagLines(nil); got != nil {
		t.Errorf("empty = %v, want nil", got)
	}
	d := diag.Errorf(diag.CodePackageLoad, "a.md", 1, "cycle")
	other := diag.Errorf(diag.CodePackageLoad, "a.md", 2, "cycle")
	got := diagLines(diag.List{d, d, other})
	want := []string{"a.md:1:0: TGV-032 error: cycle", "a.md:2:0: TGV-032 error: cycle"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
}
