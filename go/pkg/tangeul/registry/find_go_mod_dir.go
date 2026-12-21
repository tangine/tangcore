//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what findGoModDir — walks up from a directory to the nearest directory containing a go.mod
package registry

import (
	"fmt"
	"os"
	"path/filepath"
)

// findGoModDir walks up from the absolute directory dir until it finds a
// directory holding a go.mod, returning that directory (the module root). It
// stops at the filesystem root with an error when no enclosing module exists.
func findGoModDir(dir string) (string, error) {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above %q", dir)
		}
		dir = parent
	}
}
