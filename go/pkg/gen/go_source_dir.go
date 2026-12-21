//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Locate the Go module for a sibling tangdown/ and go/ source tree
package gen

import (
	"os"
	"path/filepath"
)

// Only TANGDOWN source paths opt into the split layout. A nearer module wins.
func goSourceDir(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	for here := abs; here != filepath.Dir(here); here = filepath.Dir(here) {
		if _, err := os.Stat(filepath.Join(here, "go.mod")); err == nil {
			return dir
		}
		if filepath.Base(here) != "tangdown" {
			continue
		}
		goDir := filepath.Join(filepath.Dir(here), "go")
		if st, err := os.Stat(filepath.Join(goDir, "go.mod")); err == nil && st.Mode().IsRegular() {
			return goDir
		}
	}
	return dir
}
