//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what packageCodes — test-only: the sorted, deduplicated diagnostic codes of a package check of files written under a fresh directory
package registry

import (
	"path/filepath"
	"sort"
	"testing"
)

// packageCodes writes files (relative path → content) under a fresh temporary
// directory and returns the codes DiagnosePackage reports for the package
// directory "pkg" there, sorted and deduplicated.
func packageCodes(t *testing.T, files map[string]string) []string {
	root := t.TempDir()
	for rel, src := range files {
		writeTestFile(t, filepath.Join(root, rel), src)
	}
	seen := map[string]bool{}
	var out []string
	for _, d := range DiagnosePackage(filepath.Join(root, "pkg")) {
		if !seen[d.Code] {
			seen[d.Code] = true
			out = append(out, d.Code)
		}
	}
	sort.Strings(out)
	return out
}
