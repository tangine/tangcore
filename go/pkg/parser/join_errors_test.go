//ff:func feature=tangdown type=parser control=sequence
//ff:what TestJoinErrors — nil, single, and sorted de-duplicated multi-error results
package parser

import "testing"

func TestJoinErrors(t *testing.T) {
	if joinErrors(nil) != nil {
		t.Fatal("expected nil")
	}
	one := errAt("f.md", 2, "TGP-000", "a")
	if joinErrors([]error{one, errAt("f.md", 2, "TGP-000", "a")}) != one {
		t.Fatal("expected the single de-duplicated error itself")
	}
	err := joinErrors([]error{errAt("f.md", 9, "TGP-000", "z"), errAt("f.md", 2, "TGP-000", "a"), errAt("f.md", 9, "TGP-000", "z")})
	if err == nil || err.Error() != "f.md:2: a\nf.md:9: z" {
		t.Fatalf("unexpected %v", err)
	}
}
