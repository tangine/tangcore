//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what walkIgnoredFiles — the files of the git parity tree this package ignores: inside a directory Dirs leaves out, or ignored themselves
package tgignore

import (
	"path"
	"path/filepath"
	"testing"
)

// walkIgnoredFiles judges every file of gitTree under workTree the way the
// package walk does: a file is ignored when its directory is not among
// Dirs(workTree, rules) (it or a parent is ignored, so the walk never
// enters it) or when rules ignore the file itself.
func walkIgnoredFiles(t *testing.T, workTree string, patterns []string) map[string]bool {
	t.Helper()
	rules := Compile(patterns)
	walked := map[string]bool{}
	for _, d := range Dirs(workTree, rules) {
		rel, err := filepath.Rel(workTree, d)
		if err != nil {
			t.Fatal(err)
		}
		walked[filepath.ToSlash(rel)] = true
	}
	ignored := map[string]bool{}
	for _, rel := range gitTree() {
		ignored[rel] = !walked[path.Dir(rel)] || rules.Ignored(rel, false)
	}
	return ignored
}
