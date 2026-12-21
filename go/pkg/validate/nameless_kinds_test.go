//ff:func feature=tangdown type=util control=sequence
//ff:what TestNamelessKind — identifier-bearing kinds vs reference kinds
package validate

import "testing"

func TestNamelessKind(t *testing.T) {
	if !namelessKind("node name") || namelessKind("with term") {
		t.Fatal("namelessKind misclassifies")
	}
}
