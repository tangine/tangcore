//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what exampleDocPaths — the valid example documents whose gen output must build
package gen

import (
	"path/filepath"
	"strings"
	"testing"
)

// exampleDocPaths lists test/*.md (skipping the intentionally invalid bad-*
// files and README.md) plus the parser/testdata fixtures that are valid
// standalone documents (two of them without a tangdown:Cases section).
func exampleDocPaths(t *testing.T, repoRoot string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(repoRoot, "test", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range matches {
		base := filepath.Base(m)
		if strings.HasPrefix(base, "bad-") || base == "README.md" {
			continue
		}
		paths = append(paths, m)
	}
	for _, f := range []string{"transfer", "grounded", "supersede_level", "nocases", "nocases_required"} {
		paths = append(paths, filepath.Join(repoRoot, "pkg", "parser", "testdata", f+".md"))
	}
	return paths
}
