//ff:func feature=tangdown type=util control=sequence
//ff:what TestLoadDocument — a .geul through tangeul.Load, a .md through its codec, a broken .geul or a missing file an error
package registry

import "testing"

func TestLoadDocument(t *testing.T) {
	d, err := loadDocument("testdata/geulonly/g.geul")
	if err != nil || d.Package != "geulonly" || d.Path != "testdata/geulonly/g.geul" {
		t.Fatalf("geul: %+v, %v", d, err)
	}
	if _, err := loadDocument("testdata/geulbad/bad.geul"); err == nil {
		t.Fatal("a broken .geul must be an error")
	}
	d, err = loadDocument("testdata/shop/pay.md")
	if err != nil || d.Subject != "pay" {
		t.Fatalf("md: %+v, %v", d, err)
	}
	if _, err := loadDocument("testdata/none.md"); err == nil {
		t.Fatal("a missing .md must be an error")
	}
}
