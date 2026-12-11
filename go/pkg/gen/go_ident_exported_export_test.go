//ff:func feature=tango type=codegen control=sequence
//ff:what TestGoIdentExportedExport — GoIdentExported is goIdentExported
package gen

import "testing"

func TestGoIdentExportedExport(t *testing.T) {
	if got := GoIdentExported("make coffee"); got != "MakeCoffee" {
		t.Fatalf("got %q", got)
	}
}
