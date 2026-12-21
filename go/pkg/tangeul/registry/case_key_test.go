//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseKey — a case key is the document's absolute path, "#" and the case name
package registry

import (
	"path/filepath"
	"testing"
)

func TestCaseKey(t *testing.T) {
	p := &tangdownPackage{Dir: "app", Abs: filepath.Join("/x", "app")}
	d := &packageDoc{Path: filepath.Join("app", "a.md")}
	if got, want := caseKey(p, d, "paid"), filepath.Join("/x", "app", "a.md")+"#paid"; got != want {
		t.Fatalf("caseKey = %q, want %q", got, want)
	}
}
