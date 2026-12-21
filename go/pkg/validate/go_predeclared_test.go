//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestGoPredeclared — goPredeclared is exactly the Go universe scope's names
package validate

import (
	"go/types"
	"sort"
	"testing"
)

// TestGoPredeclared pins goPredeclared to go/types' universe scope (the list
// gen's goImportName consults), so a new Go release adding a builtin fails
// here instead of letting validate and gen name a See import differently.
func TestGoPredeclared(t *testing.T) {
	got := append([]string(nil), goPredeclared()...)
	sort.Strings(got)
	want := types.Universe.Names()
	if len(got) != len(want) {
		t.Fatalf("goPredeclared = %v, universe %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("goPredeclared[%d] = %q, universe %q", i, got[i], want[i])
		}
	}
}
