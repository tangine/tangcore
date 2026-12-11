//ff:func feature=custom type=test control=sequence
//ff:what scanEntries — 폴더 항목을 모두 갈라 .go 파일과 하위 폴더 수를 모은다
package custom

import (
	"os"
	"testing"
)

func TestScanEntries(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.go": "package a\n", "b.go": "package a\n", "s/c.go": "package s\n"})
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := scanEntries(target{layout: true}, dir, "a", entries)
	if len(s.goFiles) != 2 || s.children != 1 || len(s.packages) != 1 || len(s.diags) != 0 {
		t.Errorf("scan = %+v", s)
	}
	if s := scanEntries(target{layout: true}, dir, "a", nil); len(s.goFiles) != 0 || s.children != 0 {
		t.Errorf("empty scan = %+v", s)
	}
}
