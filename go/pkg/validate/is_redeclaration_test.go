//ff:func feature=tangdown type=validator control=sequence
//ff:what TestIsRedeclaration — same named owner is a redeclaration; different owners or internal entries are not
package validate

import "testing"

func TestIsRedeclaration(t *testing.T) {
	if !isRedeclaration(goIdentEntry{Ident: "Pay", Owner: `endpoint "pay"`}, goIdentEntry{Ident: "Pay", Owner: `endpoint "pay"`}) {
		t.Error("same endpoint name: want redeclaration")
	}
	if isRedeclaration(goIdentEntry{Ident: "Pay", Owner: `endpoint "pay"`}, goIdentEntry{Ident: "Pay", Owner: `endpoint "Pay"`}) {
		t.Error("different names: not a redeclaration")
	}
	if isRedeclaration(goIdentEntry{Ident: "onA0", Owner: "internal entry #1"}, goIdentEntry{Ident: "onA0", Owner: "internal entry #1"}) {
		t.Error("internal entries: never a redeclaration")
	}
}
