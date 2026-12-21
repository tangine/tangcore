//ff:func feature=tangdown type=util control=sequence
//ff:what TestPackageDirs — the directories under a root holding TANGDOWN documents, nested and unreadable ones included, others left out
package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPackageDirs(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "a.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(root, "docs", "README.md"), "# notes\n")
	writeTestFile(t, filepath.Join(root, "docs", "deep", "x.geul"), "")
	writeTestFile(t, filepath.Join(root, "gopkg", "x.go"), "package gopkg\n")
	writeTestFile(t, filepath.Join(root, "locked", "z.md"), "## tangdown:Subject\n")
	if err := os.Chmod(filepath.Join(root, "locked"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "locked"), 0o755) })

	got := PackageDirs(root)
	want := []string{root, filepath.Join(root, "docs", "deep"), filepath.Join(root, "locked")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PackageDirs = %v, want %v", got, want)
	}
	if got := PackageDirs(filepath.Join(root, "missing")); got != nil {
		t.Errorf("missing root = %v, want nil", got)
	}
}
