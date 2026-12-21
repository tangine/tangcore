//ff:func feature=tangdown type=util control=sequence
//ff:what TestDocumentFiles — documents of a directory in name order, an encoded .geul dropped, an unreadable .md or directory an error
package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDocumentFiles(t *testing.T) {
	dir := t.TempDir()
	if _, err := documentFiles(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("a missing directory must be an error")
	}
	writeTestFile(t, filepath.Join(dir, "b.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(dir, "b.geul"), "stream")
	writeTestFile(t, filepath.Join(dir, "c.geul"), "stream")
	writeTestFile(t, filepath.Join(dir, "a.md"), "# notes\n")
	writeTestFile(t, filepath.Join(dir, "sub", "d.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(dir, "e.txt"), "## tangdown:Subject\n")
	names, err := documentFiles(dir)
	if err != nil || !reflect.DeepEqual(names, []string{"b.md", "c.geul"}) {
		t.Fatalf("names = %v, err = %v", names, err)
	}
	locked := filepath.Join(dir, "z.md")
	writeTestFile(t, locked, "## tangdown:Subject\n")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := documentFiles(dir); err == nil {
		t.Fatal("an unreadable .md must be an error")
	}
}
