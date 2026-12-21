//ff:func feature=tangdown type=util control=sequence
//ff:what goImportPath — the Go import path of a TANGDOWN package's generated code: nearest go.mod's module path plus the directory below its root
package registry

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
)

// goImportPath returns the Go import path of the package generated from the
// TANGDOWN package in the absolute directory dir: each document's generated .go
// file sits beside it, so the import path is the module path declared by the
// nearest go.mod at or above dir (findGoModDir, moduleLine) joined with dir's
// path relative to that module root.
func goImportPath(dir string) (string, error) {
	root, err := findGoModDir(dir)
	if err != nil {
		return "", err
	}
	modFile := filepath.Join(root, "go.mod")
	b, err := os.ReadFile(modFile)
	if err != nil {
		return "", err
	}
	module, ok := moduleLine(b)
	if !ok {
		return "", fmt.Errorf("%s has no module line", modFile)
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == "." {
		return module, err
	}
	return path.Join(module, filepath.ToSlash(rel)), nil
}
