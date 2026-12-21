//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestIsTangdownPackageDir — a directory with documents is a TANGDOWN package, a missing path, a file or an empty directory is Go, an unreadable one is TANGDOWN with its error
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsTangdownPackageDir(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "tangdown", "a.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(root, "gopkg", "x.go"), "package gopkg\n")
	writeTestFile(t, filepath.Join(root, "file.md"), "## tangdown:Subject\n")
	writeTestFile(t, filepath.Join(root, "locked", "z.md"), "## tangdown:Subject\n")
	if err := os.Chmod(filepath.Join(root, "locked", "z.md"), 0o000); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		dir     string
		want    bool
		wantErr bool
	}{
		{"missing", false, false},
		{"file.md", false, false},
		{"gopkg", false, false},
		{"tangdown", true, false},
		{"locked", true, true},
	}
	for _, c := range cases {
		got, err := isTangdownPackageDir(filepath.Join(root, c.dir))
		if got != c.want || (err != nil) != c.wantErr {
			t.Errorf("%s: got %v, err %v", c.dir, got, err)
		}
	}
}
