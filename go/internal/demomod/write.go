//ff:func feature=tangdown type=util control=sequence
//ff:what Write — lays out a throwaway module's go.mod and go.sum that build generated code against this checkout
package demomod

import (
	"os"
	"path/filepath"
)

// Write makes dir a Go module named module whose generated sources can import
// the tangine runtime, the tangstd standard functions and the tangdown runtime.
// The tangdown module is replaced by the local checkout at repoRoot, tangine and
// tangstd are required at the versions the checkout pins, and the checkout's
// go.sum is copied so the build can run with GOPROXY=off from a warm module
// cache.
func Write(dir, module, repoRoot string) error {
	gomod, err := GoMod(module, repoRoot)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		return err
	}
	sum, err := os.ReadFile(filepath.Join(repoRoot, "go.sum"))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o644)
}
