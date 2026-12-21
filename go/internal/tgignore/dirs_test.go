//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestDirs — Dirs keeps root, skips ignored directories and everything under them (no ! re-include), keeps unreadable ones, and gives nil for a missing root
package tgignore

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestDirs walks a tree a, a/b, foo, foo/x, locked: with no rules every
// directory comes back; "foo/" with "!foo/x/" still drops foo/x (its parent
// is ignored, as in git); "*" with "!*/" keeps the directories; an unreadable
// directory is returned (its package check reports it); a missing root gives
// nothing.
func TestDirs(t *testing.T) {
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
	all := []string{".", "a", "a/b", "foo", "foo/x", "locked"}
	for _, tt := range []struct {
		lines []string
		want  []string
	}{
		{nil, all},
		{[]string{"foo/", "!foo/x/"}, []string{".", "a", "a/b", "locked"}},
		{[]string{"*", "!*/"}, all},
		{[]string{"/a/b"}, []string{".", "a", "foo", "foo/x", "locked"}},
		{[]string{"**"}, []string{"."}},
	} {
		var got []string
		for _, d := range Dirs(root, Compile(tt.lines)) {
			rel, _ := filepath.Rel(root, d)
			got = append(got, filepath.ToSlash(rel))
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: Dirs = %v, want %v", tt.lines, got, tt.want)
		}
	}
	if got := Dirs(filepath.Join(root, "none"), nil); got != nil {
		t.Errorf("missing root: Dirs = %v, want nil", got)
	}
}
