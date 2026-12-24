//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestWalkedDirs — walkedDirs keeps root, skips ignored directories and everything under them (no ! re-include), keeps unreadable ones, does not follow symbolic links, and gives nil for a missing root
package check

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tangine/tangast/go/pkg/ignore"
)

// TestWalkedDirs walks a tree a, a/b, foo, foo/x, locked and link, a
// symbolic link to a that never comes back: with no rules every directory
// comes back; "foo/" with "!foo/x/" still drops foo/x (its parent is ignored,
// as in git); "*" with "!*/" keeps the directories; an unreadable directory is
// returned (its package check reports it); a missing root gives nothing.
func TestWalkedDirs(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a/b", "foo/x", "locked"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(root, "locked"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filepath.Join(root, "locked"), 0o755) })
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	all := []string{".", "a", "a/b", "foo", "foo/x", "locked"}
	for _, tt := range []struct {
		text string
		want []string
	}{
		{"", all},
		{"foo/\n!foo/x/", []string{".", "a", "a/b", "locked"}},
		{"*\n!*/", all},
		{"/a/b", []string{".", "a", "foo", "foo/x", "locked"}},
		{"**", []string{"."}},
	} {
		var got []string
		for _, d := range walkedDirs(root, ignore.Parse(tt.text)) {
			rel, _ := filepath.Rel(root, d)
			got = append(got, filepath.ToSlash(rel))
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: walkedDirs = %v, want %v", tt.text, got, tt.want)
		}
	}
	if got := walkedDirs(filepath.Join(root, "none"), nil); got != nil {
		t.Errorf("missing root: walkedDirs = %v, want nil", got)
	}
}
