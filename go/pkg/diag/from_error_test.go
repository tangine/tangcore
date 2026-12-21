//ff:func feature=tangdown type=util control=sequence
//ff:what TestFromError — FromError recovers a List, a single Diagnostic (also wrapped), and rejects other errors
package diag

import (
	"errors"
	"fmt"
	"testing"
)

func TestFromError(t *testing.T) {
	l := List{Errorf("TGP-001", "p", 1, "a")}
	if got, ok := FromError(l); !ok || len(got) != 1 {
		t.Fatalf("list: %v %v", got, ok)
	}
	d := Errorf("TGP-002", "p", 2, "b")
	if got, ok := FromError(fmt.Errorf("wrap: %w", d)); !ok || got[0].Code != "TGP-002" {
		t.Fatalf("diagnostic: %v %v", got, ok)
	}
	if got, ok := FromError(errors.New("plain")); ok || got != nil {
		t.Fatalf("plain: %v %v", got, ok)
	}
	if _, ok := FromError(nil); ok {
		t.Fatal("nil must not carry diagnostics")
	}
}
