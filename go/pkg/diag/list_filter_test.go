//ff:func feature=tangdown type=util control=sequence
//ff:what TestListFilter — Filter keeps only one level, in order
package diag

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestListFilter(t *testing.T) {
	l := List{Errorf("TGV-001", "p", 1, "a"), Warnf("TGL-001", "p", 2, "b"), Errorf("TGV-002", "p", 3, "c")}
	errs := l.Filter(diagnostic.LevelCheck)
	if len(errs) != 2 || errs[0].Code != "TGV-001" || errs[1].Code != "TGV-002" {
		t.Fatalf("errors = %v", errs)
	}
	if w := l.Filter(diagnostic.LevelLint); len(w) != 1 || w[0].Code != "TGL-001" {
		t.Fatalf("warnings = %v", w)
	}
	if (List{}).Filter(diagnostic.LevelCheck) != nil {
		t.Fatal("filter of empty list must be nil")
	}
}
