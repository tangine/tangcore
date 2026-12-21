//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestPackageNameExport — PackageName is packageName
package gen

import "testing"

func TestPackageNameExport(t *testing.T) {
	if got := PackageName("order-saga"); got != "order_saga" {
		t.Fatalf("got %q", got)
	}
}
