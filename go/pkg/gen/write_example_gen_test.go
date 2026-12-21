//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeExampleGen — generate one example into its own package dir, redirecting host imports to stubs
package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeExampleGen generates Go for the example at path, redirects its host
// imports to stub packages (recording the symbols used in stubs), and writes
// the result as <dir>/ex/<file base>/gen.go — one package per document.
func writeExampleGen(t *testing.T, dir, path string, stubs exampleStubs) {
	t.Helper()
	doc := loadExampleDoc(t, path)
	out, err := Generate(doc)
	if err != nil {
		t.Fatalf("gen %s: %v", path, err)
	}
	pkgDir := filepath.Join(dir, "ex", strings.ReplaceAll(strings.TrimSuffix(filepath.Base(path), ".md"), "-", "_"))
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := rewriteStubImports(out, stubs)
	if err := os.WriteFile(filepath.Join(pkgDir, "gen.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}
