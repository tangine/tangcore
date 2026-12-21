//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what writeStubPackages — write one stub package per recorded host import path under <dir>/stubs
package gen

import (
	"os"
	"path"
	"path/filepath"
	"testing"
)

// writeStubPackages writes stubSource for every import path in stubs to
// <dir>/stubs/<import path>/stub.go, the package named after the path's last
// element.
func writeStubPackages(t *testing.T, dir string, stubs exampleStubs) {
	t.Helper()
	for p, syms := range stubs {
		pkgDir := filepath.Join(dir, "stubs", filepath.FromSlash(p))
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkgDir, "stub.go"), []byte(stubSource(path.Base(p), syms)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
