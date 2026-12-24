//ff:func feature=check type=test control=iteration dimension=1
//ff:what walkIgnoredFiles — the files of the git parity tree that .tgignore excludes: inside a directory walkedDirs leaves out, or excluded themselves
package check

import (
	"path"
	"path/filepath"
	"testing"
)

// walkIgnoredFiles judges every file of gitTree under workTree the way the
// package walk does, with the .tgignore of workTree (ignoreRules): a file is
// ignored when its directory is not among walkedDirs (it or a parent is
// ignored, so the walk never enters it) or when the rules exclude the file
// itself.
func walkIgnoredFiles(t *testing.T, workTree string) map[string]bool {
	t.Helper()
	rules := ignoreRules(workTree)
	walked := map[string]bool{}
	for _, d := range walkedDirs(workTree, rules) {
		rel, err := filepath.Rel(workTree, d)
		if err != nil {
			t.Fatal(err)
		}
		walked[filepath.ToSlash(rel)] = true
	}
	ignored := map[string]bool{}
	for _, rel := range gitTree() {
		ignored[rel] = !walked[path.Dir(rel)] || rules.Match(rel, false)
	}
	return ignored
}
