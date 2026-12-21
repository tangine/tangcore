//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestGoIdentExport — GoIdent is goIdent
package gen

import "testing"

func TestGoIdentExport(t *testing.T) {
	if got := GoIdent("order received"); got != goIdent("order received") || got != "orderReceived" {
		t.Fatalf("got %q", got)
	}
}
