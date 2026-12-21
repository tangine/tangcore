//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestIsDocumentFile — a .geul and a .md with a tangdown header are documents; a directory, other files and a plain .md are not
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsDocumentFile(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.geul"), "stream")
	writeTestFile(t, filepath.Join(dir, "b.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(dir, "c.md"), "# notes\n")
	writeTestFile(t, filepath.Join(dir, "d.txt"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(dir, "e.md", "x.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(dir, "z.md"), "## tangdown:Subject\n")
	if err := os.Chmod(filepath.Join(dir, "z.md"), 0o000); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"a.geul": true, "b.md": true}
	for _, e := range entries {
		ok, err := isDocumentFile(dir, e)
		if (err != nil) != (e.Name() == "z.md") || ok != want[e.Name()] {
			t.Errorf("%s: ok = %v, err = %v", e.Name(), ok, err)
		}
	}
}
