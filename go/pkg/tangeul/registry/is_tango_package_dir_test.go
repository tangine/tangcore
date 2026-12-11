//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestIsTangoPackageDir — a directory with documents is a TANGO package, a missing path, a file or an empty directory is Go, an unreadable one is TANGO with its error
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsTangoPackageDir(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "tango", "a.md"), "## tango:Subject\n")
	writeTestFile(t, filepath.Join(root, "gopkg", "x.go"), "package gopkg\n")
	writeTestFile(t, filepath.Join(root, "file.md"), "## tango:Subject\n")
	writeTestFile(t, filepath.Join(root, "locked", "z.md"), "## tango:Subject\n")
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
		{"tango", true, false},
		{"locked", true, true},
	}
	for _, c := range cases {
		got, err := isTangoPackageDir(filepath.Join(root, c.dir))
		if got != c.want || (err != nil) != c.wantErr {
			t.Errorf("%s: got %v, err %v", c.dir, got, err)
		}
	}
}
