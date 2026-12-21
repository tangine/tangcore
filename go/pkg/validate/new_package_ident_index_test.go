//ff:func feature=tangdown type=validator control=sequence
//ff:what TestNewPackageIdentIndex — an empty index with usable maps
package validate

import "testing"

func TestNewPackageIdentIndex(t *testing.T) {
	x := newPackageIdentIndex()
	if x.decls == nil || x.imports == nil || x.reported == nil || len(x.decls)+len(x.imports)+len(x.reported) != 0 {
		t.Fatalf("index = %+v", x)
	}
}
