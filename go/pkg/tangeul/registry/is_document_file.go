//ff:func feature=tangdown type=util control=sequence
//ff:what isDocumentFile — whether a directory entry is a TANGDOWN document: a .geul, or a .md with a `## tangdown:` section header
package registry

import (
	"os"
	"path/filepath"
)

// isDocumentFile reports whether the entry e of directory dir is a TANGDOWN
// document (if-else, one level): a subdirectory is not; a .geul file is; a .md
// file is when its text has a `## tangdown:` section header (tangdownHeaderLocale),
// so a README.md beside the documents is not; any other file is not. The
// error is the .md file's read error.
func isDocumentFile(dir string, e os.DirEntry) (bool, error) {
	ext := filepath.Ext(e.Name())
	if e.IsDir() || (ext != ".geul" && ext != ".md") {
		return false, nil
	}
	if ext == ".geul" {
		return true, nil
	}
	src, err := os.ReadFile(filepath.Join(dir, e.Name()))
	if err != nil {
		return false, err
	}
	return tangdownHeaderLocale(src) != "", nil
}
