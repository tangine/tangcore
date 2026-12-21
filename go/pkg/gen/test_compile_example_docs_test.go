//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestCompileExampleDocs — gen output for every valid example document go build's against stub host packages
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/internal/demomod"
)

// TestCompileExampleDocs generates Go for every valid example document
// (test/*.md except bad-* and README.md, plus the parser/testdata fixtures
// transfer, grounded, supersede_level and the case-less nocases
// and nocases_required), each into its own
// package of one throwaway module, and go build's the whole module once. The
// See-imported host packages are placeholders in the examples, so their
// imports are redirected to stub packages generated from the symbols the
// output actually uses (exampleStubs). It skips under -short.
func TestCompileExampleDocs(t *testing.T) {
	if testing.Short() {
		t.Skip("go build of the example documents skipped in -short mode")
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	stubs := exampleStubs{}
	for _, p := range exampleDocPaths(t, repoRoot) {
		writeExampleGen(t, dir, p, stubs)
	}
	writeStubPackages(t, dir, stubs)
	if err := demomod.Write(dir, exampleModule, repoRoot); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build of generated examples failed: %v\n%s", err, out)
	}
}
