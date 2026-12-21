//ff:func feature=tangdown type=util control=sequence
//ff:what TestListError — a list renders one diagnostic per line; Err is nil only for an empty list
package diag

import "testing"

func TestListError(t *testing.T) {
	if (List{}).Err() != nil || List(nil).Err() != nil {
		t.Fatal("empty list must give a nil error")
	}
	l := List{Errorf("TGV-001", "p", 1, "a"), Warnf("TGL-001", "p", 2, "b")}
	if l.Err() == nil {
		t.Fatal("non-empty list must give an error")
	}
	if got := l.Error(); got != "p:1: a\np:2: warning: b" {
		t.Fatalf("text = %q", got)
	}
}
